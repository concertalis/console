package descriptor_test

import (
	"bytes"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/concertalis/console"
	"github.com/concertalis/console/descriptor"
	"github.com/concertalis/contracts"
)

var update = flag.Bool("update", false, "rewrite the golden files")

func sampleCommand() console.Command {
	return console.Command{
		Name:    "app",
		Summary: "the reference application",
		Flags:   []console.Flag{{Name: "verbose", Usage: "log every step"}},
		Subcommands: []console.Command{
			{
				Name:    "db",
				Summary: "database commands",
				Subcommands: []console.Command{
					{
						Name:    "migrate",
						Summary: "apply migrations",
						Flags: []console.Flag{
							{Name: "to", Usage: "target version", Required: true},
							{Name: "drop", Usage: "drop before migrating", Destructive: true},
						},
					},
				},
			},
			{
				Name:    "new",
				Summary: "scaffold a project",
				Flags:   []console.Flag{{Name: "interactive", Usage: "ask questions", InteractiveOnly: true}},
			},
		},
	}
}

func sampleRequest() descriptor.Request {
	return descriptor.Request{
		Revision: "9f2c1a",
		Declarations: []descriptor.Declaration{{
			Command: sampleCommand(),
			Package: "example.com/app",
			Span: contracts.SourceSpan{
				File:        "internal/app/commands.go",
				StartLine:   10,
				StartColumn: 1,
				EndLine:     42,
				EndColumn:   2,
			},
			ModuleVersion: "v0.3.0",
		}},
	}
}

func marshalIndent(t *testing.T, graph descriptor.Graph) []byte {
	t.Helper()
	var buffer bytes.Buffer
	if err := json.MarshalWrite(&buffer, graph, jsontext.WithIndent("  ")); err != nil {
		t.Fatalf("marshal graph: %v", err)
	}
	buffer.WriteByte('\n')
	return buffer.Bytes()
}

func TestSchemaVersion(t *testing.T) {
	t.Parallel()

	got := descriptor.SchemaVersion()
	want := contracts.SchemaVersion{Major: 1}
	if got != want {
		t.Fatalf("SchemaVersion() = %s, want %s", got, want)
	}
	if got.String() != "1.0.0" {
		t.Fatalf("SchemaVersion().String() = %q, want 1.0.0", got.String())
	}
}

func TestExportMatchesGolden(t *testing.T) {
	t.Parallel()

	graph, err := descriptor.Export(sampleRequest())
	if err != nil {
		t.Fatalf("Export: %v", err)
	}
	got := marshalIndent(t, graph)

	path := filepath.Join("testdata", "command-handlers.golden.json")
	if *update {
		if mkdirErr := os.MkdirAll(filepath.Dir(path), 0o755); mkdirErr != nil {
			t.Fatalf("create testdata: %v", mkdirErr)
		}
		if writeErr := os.WriteFile(path, got, 0o644); writeErr != nil {
			t.Fatalf("write golden: %v", writeErr)
		}
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read golden: %v", err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("graph does not match %s\n--- got ---\n%s\n--- want ---\n%s", path, got, want)
	}
}

func TestJSONIsByteStable(t *testing.T) {
	t.Parallel()

	firstGraph, err := descriptor.Export(sampleRequest())
	if err != nil {
		t.Fatalf("Export: %v", err)
	}
	secondGraph, err := descriptor.Export(sampleRequest())
	if err != nil {
		t.Fatalf("Export again: %v", err)
	}
	first, err := json.Marshal(firstGraph)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	second, err := json.Marshal(secondGraph)
	if err != nil {
		t.Fatalf("marshal again: %v", err)
	}
	if !bytes.Equal(first, second) {
		t.Fatal("graph JSON is not byte-stable across two runs")
	}
	if !bytes.Equal(marshalIndent(t, firstGraph), marshalIndent(t, firstGraph)) {
		t.Fatal("indented graph JSON is not byte-stable")
	}
}

func TestExportErrorsReturnZeroGraph(t *testing.T) {
	t.Parallel()

	base := sampleRequest().Declarations[0]
	withoutPackage := base
	withoutPackage.Package = ""
	withoutSpan := base
	withoutSpan.Span = contracts.SourceSpan{}
	badSpan := base
	badSpan.Span = contracts.SourceSpan{File: "internal/app/commands.go"}
	badCommand := base
	badCommand.Command = console.Command{Name: "App"}
	duplicate := base

	//nolint:govet // fieldalignment: keep the table fields readable in order
	tests := []struct {
		name    string
		request descriptor.Request
		want    error
	}{
		{"empty input", descriptor.Request{}, descriptor.ErrNoDeclarations},
		{"missing package", descriptor.Request{Declarations: []descriptor.Declaration{withoutPackage}}, descriptor.ErrMissingPackage},
		{"missing span", descriptor.Request{Declarations: []descriptor.Declaration{withoutSpan}}, descriptor.ErrMissingSpan},
		{"invalid span", descriptor.Request{Declarations: []descriptor.Declaration{badSpan}}, descriptor.ErrInvalid},
		{"invalid command", descriptor.Request{Declarations: []descriptor.Declaration{badCommand}}, descriptor.ErrInvalid},
		{"duplicate declaration", descriptor.Request{Declarations: []descriptor.Declaration{base, duplicate}}, descriptor.ErrInvalid},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			graph, err := descriptor.Export(tc.request)
			if !errors.Is(err, tc.want) {
				t.Fatalf("Export error = %v, want %v", err, tc.want)
			}
			if len(graph.Nodes) != 0 || len(graph.Edges) != 0 || !graph.SchemaVersion.IsZero() || graph.Revision != "" {
				t.Fatalf("Export returned a non-zero graph on error: %+v", graph)
			}
		})
	}
}

func TestExportNodeAndEdgeShape(t *testing.T) {
	t.Parallel()

	graph, err := descriptor.Export(sampleRequest())
	if err != nil {
		t.Fatalf("Export: %v", err)
	}
	validateIntelligenceSemantics(t, graph)

	wantHandlers := map[string]string{
		"handler:example.com/app:app":            "app",
		"handler:example.com/app:app db":         "app db",
		"handler:example.com/app:app db migrate": "app db migrate",
		"handler:example.com/app:app new":        "app new",
	}
	wantDTOs := map[string]string{
		"dto:example.com/app:app --verbose":         "--verbose",
		"dto:example.com/app:app db migrate --to":   "--to",
		"dto:example.com/app:app db migrate --drop": "--drop",
		"dto:example.com/app:app new --interactive": "--interactive",
	}
	wantEdges := map[string]string{
		"handler:example.com/app:app -> dto:example.com/app:app --verbose":                    "internal/app/commands.go:10: app accepts --verbose",
		"handler:example.com/app:app db migrate -> dto:example.com/app:app db migrate --to":   "internal/app/commands.go:10: app db migrate accepts --to",
		"handler:example.com/app:app db migrate -> dto:example.com/app:app db migrate --drop": "internal/app/commands.go:10: app db migrate accepts --drop",
		"handler:example.com/app:app new -> dto:example.com/app:app new --interactive":        "internal/app/commands.go:10: app new accepts --interactive",
	}

	for _, node := range graph.Nodes {
		if node.SchemaVersion != descriptor.SchemaVersion() {
			t.Errorf("node %s schema_version = %s, want %s", node.ID, node.SchemaVersion, descriptor.SchemaVersion())
		}
		if node.Revision != "9f2c1a" {
			t.Errorf("node %s revision = %q, want 9f2c1a", node.ID, node.Revision)
		}
		if node.ModuleVersion != "v0.3.0" {
			t.Errorf("node %s module_version = %q, want v0.3.0", node.ID, node.ModuleVersion)
		}
		if node.SourceSpan != (contracts.SourceSpan{File: "internal/app/commands.go", StartLine: 10, StartColumn: 1, EndLine: 42, EndColumn: 2}) {
			t.Errorf("node %s source_span = %+v", node.ID, node.SourceSpan)
		}
		prefix, subject, ok := strings.Cut(node.ID, ":")
		if !ok || subject == "" {
			t.Errorf("node id %q does not split into kind prefix and subject", node.ID)
			continue
		}
		switch node.Kind {
		case descriptor.NodeHandler:
			if prefix != "handler" {
				t.Errorf("handler node %q prefix = %q, want handler", node.ID, prefix)
			}
			if wantHandlers[node.ID] != node.Name {
				t.Errorf("handler node %q name = %q, want %q", node.ID, node.Name, wantHandlers[node.ID])
			}
		case descriptor.NodeDTO:
			if prefix != "dto" {
				t.Errorf("dto node %q prefix = %q, want dto", node.ID, prefix)
			}
			if wantDTOs[node.ID] != node.Name {
				t.Errorf("dto node %q name = %q, want %q", node.ID, node.Name, wantDTOs[node.ID])
			}
		default:
			t.Errorf("node %q has unexpected kind %q", node.ID, node.Kind)
		}
	}
	if len(graph.Nodes) != len(wantHandlers)+len(wantDTOs) {
		t.Errorf("node count = %d, want %d", len(graph.Nodes), len(wantHandlers)+len(wantDTOs))
	}

	for _, edge := range graph.Edges {
		if edge.Kind != descriptor.EdgeAccepts {
			t.Errorf("edge %s %s %s has kind %q, want accepts", edge.From, edge.Kind, edge.To, edge.Kind)
		}
		if edge.Confidence != descriptor.Declared {
			t.Errorf("edge %s %s %s confidence = %q, want declared", edge.From, edge.Kind, edge.To, edge.Confidence)
		}
		key := edge.From + " -> " + edge.To
		if wantEdges[key] != edge.Evidence {
			t.Errorf("edge %s evidence = %q, want %q", key, edge.Evidence, wantEdges[key])
		}
	}
	if len(graph.Edges) != len(wantEdges) {
		t.Errorf("edge count = %d, want %d", len(graph.Edges), len(wantEdges))
	}
}

func TestExportSeparatesPackages(t *testing.T) {
	t.Parallel()

	first := sampleRequest().Declarations[0]
	second := first
	second.Package = "example.com/other"
	graph, err := descriptor.Export(descriptor.Request{
		Revision:     "9f2c1a",
		Declarations: []descriptor.Declaration{first, second},
	})
	if err != nil {
		t.Fatalf("Export: %v", err)
	}
	validateIntelligenceSemantics(t, graph)
	seen := make(map[string]struct{}, len(graph.Nodes))
	for _, node := range graph.Nodes {
		if _, duplicate := seen[node.ID]; duplicate {
			t.Errorf("duplicate node id %q", node.ID)
		}
		seen[node.ID] = struct{}{}
		if !strings.Contains(node.ID, "example.com/app:") && !strings.Contains(node.ID, "example.com/other:") {
			t.Errorf("node %q does not name its package", node.ID)
		}
	}
}

func validateIntelligenceSemantics(t *testing.T, graph descriptor.Graph) {
	t.Helper()

	nodeKinds := map[descriptor.NodeKind]bool{descriptor.NodeHandler: true, descriptor.NodeDTO: true}
	edgeKinds := map[descriptor.EdgeKind]bool{descriptor.EdgeAccepts: true}
	confidences := map[descriptor.Confidence]bool{descriptor.Declared: true}

	nodes := make(map[string]struct{}, len(graph.Nodes))
	for _, node := range graph.Nodes {
		if strings.TrimSpace(node.ID) == "" {
			t.Error("node has no id")
			continue
		}
		if !nodeKinds[node.Kind] {
			t.Errorf("node %q has unknown kind %q", node.ID, node.Kind)
		}
		if _, ok := nodes[node.ID]; ok {
			t.Errorf("duplicate node %q", node.ID)
		}
		nodes[node.ID] = struct{}{}
	}

	seenEdges := make(map[string]struct{}, len(graph.Edges))
	for _, edge := range graph.Edges {
		if _, ok := nodes[edge.From]; !ok {
			t.Errorf("edge references missing node %q", edge.From)
		}
		if _, ok := nodes[edge.To]; !ok {
			t.Errorf("edge references missing node %q", edge.To)
		}
		if !edgeKinds[edge.Kind] {
			t.Errorf("edge %s -> %s has unknown kind %q", edge.From, edge.To, edge.Kind)
		}
		if !confidences[edge.Confidence] {
			t.Errorf("edge %s -> %s has unknown confidence %q", edge.From, edge.To, edge.Confidence)
		}
		if strings.TrimSpace(edge.Evidence) == "" {
			t.Errorf("edge %s -> %s has no evidence", edge.From, edge.To)
		}
		key := edge.From + " -> " + edge.To + " " + string(edge.Kind)
		if _, ok := seenEdges[key]; ok {
			t.Errorf("duplicate edge %s", key)
		}
		seenEdges[key] = struct{}{}
	}
}

func TestNodeKindsMatchIntelligenceADR(t *testing.T) {
	t.Parallel()

	if descriptor.NodeHandler != "handler" {
		t.Fatalf("NodeHandler = %q, want handler", descriptor.NodeHandler)
	}
	if descriptor.NodeDTO != "DTO" {
		t.Fatalf("NodeDTO = %q, want DTO", descriptor.NodeDTO)
	}
	if descriptor.EdgeAccepts != "accepts" {
		t.Fatalf("EdgeAccepts = %q, want accepts", descriptor.EdgeAccepts)
	}
	if descriptor.Declared != "declared" {
		t.Fatalf("Declared = %q, want declared", descriptor.Declared)
	}
	handlerPrefix := strings.ReplaceAll(strings.ToLower(string(descriptor.NodeHandler)), " ", "-")
	if handlerPrefix != "handler" {
		t.Fatalf("handler kind prefix = %q, want handler", handlerPrefix)
	}
	dtoPrefix := strings.ReplaceAll(strings.ToLower(string(descriptor.NodeDTO)), " ", "-")
	if dtoPrefix != "dto" {
		t.Fatalf("dto kind prefix = %q, want dto", dtoPrefix)
	}

	path := filepath.Join("..", "..", "intelligence", "docs", "adr", "0001-public-contract.md")
	adr, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		t.Skipf("%s is not checked out; the cross-repo kind check needs the sibling", path)
	}
	if err != nil {
		t.Fatalf("read intelligence ADR: %v", err)
	}
	for _, want := range []string{
		"NodeHandler",
		"EdgeAccepts",
		"NodeDTO",
		"`NodeDTO` is `dto:`",
		"twenty-six node kinds",
		"twenty edge kinds",
	} {
		if !bytes.Contains(adr, []byte(want)) {
			t.Errorf("intelligence ADR does not state %q", want)
		}
	}
}
