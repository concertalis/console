// Package descriptor exports the console handler nodes the intelligence graph
// ingests.
//
// Every declared command, including each subcommand path, becomes a handler
// node. The intelligence vocabulary has no flag node kind, so each flag of a
// command becomes a DTO node, the closest existing kind for an input shape, and
// the handler accepts it through an accepts edge. The node and edge kind
// literals are copied from intelligence ADR 0001 rather than imported, because
// console depends only on contracts; the cross-check test in this package keeps
// the copy honest.
//
// Export is pure and never reads the environment or process streams. Nodes and
// edges are sorted so the wire form is byte-stable.
package descriptor

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/concertalis/console"
	"github.com/concertalis/contracts"
)

// SchemaVersion is the schema version this package writes. A major-only version
// marshals as the number 1.
func SchemaVersion() contracts.SchemaVersion {
	return contracts.SchemaVersion{Major: 1}
}

// NodeKind is an intelligence node kind.
type NodeKind string

// The node kinds console emits.
const (
	NodeHandler NodeKind = "handler"
	NodeDTO     NodeKind = "DTO"
)

// EdgeKind is an intelligence edge kind.
type EdgeKind string

// The edge kinds console emits.
const EdgeAccepts EdgeKind = "accepts"

// Confidence says how a relationship was established. Console emits only
// declared: a command tree declared the command and its flags.
type Confidence string

// Declared is the confidence of every exported edge.
const Declared Confidence = "declared"

// Node is one graph node.
//
//nolint:govet // fieldalignment: the wire order is the contract
type Node struct {
	ID            string                  `json:"id"`
	Kind          NodeKind                `json:"kind"`
	Name          string                  `json:"name"`
	SchemaVersion contracts.SchemaVersion `json:"schema_version"`
	SourceSpan    contracts.SourceSpan    `json:"source_span"`
	ModuleVersion string                  `json:"module_version"`
	Revision      contracts.Revision      `json:"revision"`
}

// Edge is one directed graph edge, always attested by its evidence.
type Edge struct {
	From       string     `json:"from"`
	Kind       EdgeKind   `json:"kind"`
	To         string     `json:"to"`
	Confidence Confidence `json:"confidence"`
	Evidence   string     `json:"evidence"`
}

// Graph is the exported descriptor document.
//
//nolint:govet // fieldalignment: the wire order is the contract
type Graph struct {
	SchemaVersion contracts.SchemaVersion `json:"schema_version"`
	Revision      contracts.Revision      `json:"revision"`
	Nodes         []Node                  `json:"nodes"`
	Edges         []Edge                  `json:"edges"`
}

// Declaration is one command tree together with the package that declares it
// and the source site of the declaration.
//
//nolint:govet // fieldalignment: the field order mirrors the container declaration
type Declaration struct {
	Command       console.Command
	Package       string
	Span          contracts.SourceSpan
	ModuleVersion string
}

// Request is one export run.
type Request struct {
	Revision     contracts.Revision
	Declarations []Declaration
}

var (
	// ErrNoDeclarations reports an empty request.
	ErrNoDeclarations = errors.New("console/descriptor: no declarations")
	// ErrMissingPackage reports a declaration without its package.
	ErrMissingPackage = errors.New("console/descriptor: declaration has no package")
	// ErrMissingSpan reports a declaration without its source span.
	ErrMissingSpan = errors.New("console/descriptor: declaration has no source span")
	// ErrInvalid wraps every malformed declaration, command tree or duplicate
	// node identifier.
	ErrInvalid = errors.New("console/descriptor: invalid descriptor")
)

// Export projects the declared command trees onto the intelligence graph.
//
// The request must be non-empty, every declaration needs a package, a non-zero
// valid source span and a valid command tree, and no two declarations may
// produce the same node identifier. On any error Export returns the zero Graph.
//
// A command path is the root name followed by its subcommand names joined by
// spaces, such as "app db migrate". A handler node ID is
// "handler:<package>:<command path>", and a flag DTO node ID is
// "dto:<package>:<command path> --<flag>". Every node carries the declaration's
// span, module version and the request revision.
func Export(req Request) (Graph, error) {
	if len(req.Declarations) == 0 {
		return Graph{}, ErrNoDeclarations
	}

	for i, declaration := range req.Declarations {
		if strings.TrimSpace(declaration.Package) == "" {
			return Graph{}, fmt.Errorf("%w (declaration %d)", ErrMissingPackage, i)
		}
		if declaration.Span.IsZero() {
			return Graph{}, fmt.Errorf("%w (declaration %d)", ErrMissingSpan, i)
		}
		if err := declaration.Span.Validate(); err != nil {
			return Graph{}, fmt.Errorf("%w: declaration %d: invalid source span: %w", ErrInvalid, i, err)
		}
		if err := declaration.Command.Validate(); err != nil {
			return Graph{}, fmt.Errorf("%w: declaration %d: %w", ErrInvalid, i, err)
		}
	}

	version := SchemaVersion()
	handlerPrefix := kindPrefix(NodeHandler)
	dtoPrefix := kindPrefix(NodeDTO)

	nodes := make(map[string]Node)
	edges := make(map[string]Edge)
	var duplicateID string

	for _, declaration := range req.Declarations {
		packageName := declaration.Package
		span := declaration.Span
		moduleVersion := declaration.ModuleVersion
		revision := req.Revision

		var walk func(command console.Command, path []string) bool
		walk = func(command console.Command, path []string) bool {
			commandPath := strings.Join(path, " ")
			handlerID := handlerPrefix + ":" + packageName + ":" + commandPath
			if _, exists := nodes[handlerID]; exists {
				duplicateID = handlerID
				return false
			}
			nodes[handlerID] = Node{
				ID:            handlerID,
				Kind:          NodeHandler,
				Name:          commandPath,
				SchemaVersion: version,
				SourceSpan:    span,
				ModuleVersion: moduleVersion,
				Revision:      revision,
			}
			for _, flag := range command.Flags {
				dtoID := dtoPrefix + ":" + packageName + ":" + commandPath + " --" + flag.Name
				if _, exists := nodes[dtoID]; exists {
					duplicateID = dtoID
					return false
				}
				nodes[dtoID] = Node{
					ID:            dtoID,
					Kind:          NodeDTO,
					Name:          "--" + flag.Name,
					SchemaVersion: version,
					SourceSpan:    span,
					ModuleVersion: moduleVersion,
					Revision:      revision,
				}
				evidence := fmt.Sprintf("%s:%d: %s accepts --%s", span.File, span.StartLine, commandPath, flag.Name)
				edge := Edge{
					From:       handlerID,
					Kind:       EdgeAccepts,
					To:         dtoID,
					Confidence: Declared,
					Evidence:   evidence,
				}
				edgeKey := edge.From + "\x00" + string(edge.Kind) + "\x00" + edge.To
				edges[edgeKey] = edge
			}
			for _, subcommand := range command.Subcommands {
				childPath := append(append([]string(nil), path...), subcommand.Name)
				if !walk(subcommand, childPath) {
					return false
				}
			}
			return true
		}

		if ok := walk(declaration.Command, []string{declaration.Command.Name}); !ok {
			return Graph{}, fmt.Errorf("%w: duplicate id %q", ErrInvalid, duplicateID)
		}
	}

	graph := Graph{
		SchemaVersion: version,
		Revision:      req.Revision,
		Nodes:         make([]Node, 0, len(nodes)),
		Edges:         make([]Edge, 0, len(edges)),
	}
	for _, node := range nodes {
		graph.Nodes = append(graph.Nodes, node)
	}
	for _, edge := range edges {
		graph.Edges = append(graph.Edges, edge)
	}
	slices.SortFunc(graph.Nodes, func(a, b Node) int {
		return strings.Compare(a.ID, b.ID)
	})
	slices.SortFunc(graph.Edges, func(a, b Edge) int {
		if c := strings.Compare(a.From, b.From); c != 0 {
			return c
		}
		if c := strings.Compare(string(a.Kind), string(b.Kind)); c != 0 {
			return c
		}
		return strings.Compare(a.To, b.To)
	})
	return graph, nil
}

// kindPrefix derives the ID prefix from the kind literal: lowercased, with
// spaces replaced by hyphens.
func kindPrefix(kind NodeKind) string {
	return strings.ReplaceAll(strings.ToLower(string(kind)), " ", "-")
}
