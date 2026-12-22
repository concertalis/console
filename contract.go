package console

import (
	"errors"
	"sort"
	"strconv"
	"strings"
)

// Mode says how the process was invoked.
type Mode uint8

// The two modes.
const (
	Interactive Mode = iota + 1
	Machine
)

// ParseMode reads the lower-case name String renders.
func ParseMode(s string) (Mode, error) {
	switch s {
	case "interactive":
		return Interactive, nil
	case "machine":
		return Machine, nil
	default:
		return 0, errors.New("console: mode: want interactive or machine")
	}
}

// String renders the lower-case name.
func (m Mode) String() string {
	switch m {
	case Interactive:
		return "interactive"
	case Machine:
		return "machine"
	default:
		return "invalid"
	}
}

// Flag declares one option of a command.
//
// Boolean marks a flag whose values are booleans, so an explicit false value
// and a false default are not destructive actions. ZeroDefault marks a typed
// option whose default is the zero value of its type. A raw Flag leaves both
// false and follows the v0.1.0 rules: any supplied value and any non-empty
// default are active.
type Flag struct {
	Name            string
	Usage           string
	Default         string
	Required        bool
	Destructive     bool
	InteractiveOnly bool
	Boolean         bool
	ZeroDefault     bool
}

// Command declares one command and its subcommands.
type Command struct {
	Name        string
	Summary     string
	Flags       []Flag
	Subcommands []Command
}

// Validate checks the command tree recursively.
func (c Command) Validate() error {
	if !validName(c.Name) {
		return errors.New("console: command.name: want lower-case segments")
	}
	flags := make(map[string]struct{}, len(c.Flags))
	for _, flag := range c.Flags {
		if !validName(flag.Name) {
			return errors.New("console: command.flags: want lower-case names, got " + strconv.Quote(flag.Name))
		}
		if _, ok := flags[flag.Name]; ok {
			return errors.New("console: command.flags: duplicate " + flag.Name)
		}
		flags[flag.Name] = struct{}{}
		if flag.Destructive && flag.InteractiveOnly {
			return errors.New("console: command.flags: " + flag.Name + " cannot be both destructive and interactive-only")
		}
	}
	names := make(map[string]struct{}, len(c.Subcommands))
	for _, sub := range c.Subcommands {
		if err := sub.Validate(); err != nil {
			return err
		}
		if _, ok := names[sub.Name]; ok {
			return errors.New("console: command.subcommands: duplicate " + sub.Name)
		}
		names[sub.Name] = struct{}{}
	}
	return nil
}

// Lookup walks the subcommand path and returns the command it names.
func (c Command) Lookup(path ...string) (Command, bool) {
	current := c
	for _, name := range path {
		next, ok := current.subcommand(name)
		if !ok {
			return Command{}, false
		}
		current = next
	}
	return current, true
}

func (c Command) subcommand(name string) (Command, bool) {
	for _, sub := range c.Subcommands {
		if sub.Name == name {
			return sub, true
		}
	}
	return Command{}, false
}

func (c Command) flag(name string) (Flag, bool) {
	for _, flag := range c.Flags {
		if flag.Name == name {
			return flag, true
		}
	}
	return Flag{}, false
}

func validName(name string) bool {
	if name == "" || len(name) > 128 {
		return false
	}
	for i := 0; i < len(name); i++ {
		switch c := name[i]; {
		case c >= 'a' && c <= 'z', c >= '0' && c <= '9':
		case c == '-' || c == '_':
			if i == 0 || i == len(name)-1 {
				return false
			}
		default:
			return false
		}
	}
	return true
}

// Request is one parsed invocation.
//
// Path, values, mode and authorization read in the order a caller builds them;
// the type is small and not hot.
//
//nolint:govet // fieldalignment: contract field order from ADR 0001.
type Request struct {
	Path       []string
	Values     map[string]string
	Mode       Mode
	Authorized bool
}

// ProblemKind names a class of invocation problem.
type ProblemKind uint8

// The problem kinds.
//
// MissingArgument, InvalidArgument and UnexpectedArgument extend the original
// ADR 0001 kinds for typed positional arguments.
const (
	InvalidCommand ProblemKind = iota + 1
	UnknownCommand
	UnknownFlag
	MissingFlag
	InteractiveOnlyFlag
	Unauthorized
	MissingArgument
	InvalidArgument
	UnexpectedArgument
)

// String renders the human name.
func (k ProblemKind) String() string {
	switch k {
	case InvalidCommand:
		return "invalid command"
	case UnknownCommand:
		return "unknown command"
	case UnknownFlag:
		return "unknown flag"
	case MissingFlag:
		return "missing flag"
	case InteractiveOnlyFlag:
		return "interactive-only flag"
	case Unauthorized:
		return "unauthorized"
	case MissingArgument:
		return "missing argument"
	case InvalidArgument:
		return "invalid argument"
	case UnexpectedArgument:
		return "unexpected argument"
	default:
		return "unknown problem"
	}
}

// Problem is one invocation failure.
//
// Kind, subject and detail read as one sentence; the type is small and not hot.
//
//nolint:govet // fieldalignment: contract field order from ADR 0001.
type Problem struct {
	Kind    ProblemKind
	Subject string
	Detail  string
}

// Error renders kind, subject and detail.
func (p Problem) Error() string {
	return p.Kind.String() + ": " + p.Subject + ": " + p.Detail
}

// Problems is the full result of a check.
type Problems []Problem

// Error renders one problem per line.
func (p Problems) Error() string {
	if len(p) == 0 {
		return ""
	}
	lines := make([]string, 0, len(p)+1)
	lines = append(lines, strconv.Itoa(len(p))+" console problems:")
	for _, problem := range p {
		lines = append(lines, "  "+problem.Error())
	}
	return strings.Join(lines, "\n")
}

// Check resolves the invocation against the tree and returns the exit code it
// deserves. It never prompts and never reads the environment.
func Check(root Command, request Request) (ExitCode, Problems) {
	var problems Problems
	command, ok := root.Lookup(request.Path...)
	if !ok {
		subject := strings.Join(request.Path, " ")
		if subject == "" {
			subject = root.Name
		}
		return ExitUsage, Problems{{
			Kind:    UnknownCommand,
			Subject: subject,
			Detail:  "no such command",
		}}
	}

	names := make([]string, 0, len(request.Values))
	for name := range request.Values {
		names = append(names, name)
	}
	sort.Strings(names)

	for _, name := range names {
		flag, known := command.flag(name)
		if !known {
			problems = append(problems, Problem{Kind: UnknownFlag, Subject: name, Detail: "not declared by " + command.Name})
			continue
		}
		if request.Mode == Machine && flag.InteractiveOnly {
			problems = append(problems, Problem{
				Kind:    InteractiveOnlyFlag,
				Subject: name,
				Detail:  "machine mode cannot prompt for " + command.Name,
			})
		}
		if flag.Destructive && !request.Authorized && flagValueActive(flag, request.Values[name]) {
			problems = append(problems, Problem{
				Kind:    Unauthorized,
				Subject: name,
				Detail:  "destructive flags need an explicit authorization",
			})
		}
	}
	for _, flag := range command.Flags {
		if _, provided := request.Values[flag.Name]; !provided {
			if flag.Destructive && !request.Authorized && flagDefaultActive(flag) {
				problems = append(problems, Problem{
					Kind:    Unauthorized,
					Subject: flag.Name,
					Detail:  "destructive flags need an explicit authorization",
				})
			}
			if flag.Required {
				problems = append(problems, Problem{Kind: MissingFlag, Subject: flag.Name, Detail: "required by " + command.Name})
			}
		}
	}

	if len(problems) == 0 {
		return ExitOK, nil
	}
	sortProblems(problems)
	return problems.ExitCode(), problems
}

// flagValueActive reports whether an explicitly supplied value activates a
// flag. A bare flag carries the empty string and is active. Only a flag that
// declares itself boolean treats a false value as harmless; any other supplied
// value is active, whatever its text.
func flagValueActive(flag Flag, raw string) bool {
	if !flag.Boolean {
		return true
	}
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return true
	}
	active, err := strconv.ParseBool(trimmed)
	if err != nil {
		return true
	}
	return active
}

// flagDefaultActive reports whether a declared default activates a flag. A
// typed option whose default is the zero value of its type is inactive. A
// boolean flag parses its default as a boolean, with an empty default off. Any
// other flag is active when its default is non-empty.
func flagDefaultActive(flag Flag) bool {
	if flag.ZeroDefault {
		return false
	}
	trimmed := strings.TrimSpace(flag.Default)
	if trimmed == "" {
		return false
	}
	if flag.Boolean {
		active, err := strconv.ParseBool(trimmed)
		if err != nil {
			return true
		}
		return active
	}
	return true
}

func sortProblems(problems Problems) {
	sort.SliceStable(problems, func(i, j int) bool {
		if problems[i].Kind != problems[j].Kind {
			return problems[i].Kind < problems[j].Kind
		}
		if problems[i].Subject != problems[j].Subject {
			return problems[i].Subject < problems[j].Subject
		}
		return problems[i].Detail < problems[j].Detail
	})
}

func mergeProblems(first, second Problems) Problems {
	if len(first) == 0 && len(second) == 0 {
		return nil
	}
	merged := make(Problems, 0, len(first)+len(second))
	seen := make(map[Problem]struct{}, len(first)+len(second))
	for _, problem := range append(append(Problems{}, first...), second...) {
		if _, ok := seen[problem]; ok {
			continue
		}
		seen[problem] = struct{}{}
		merged = append(merged, problem)
	}
	sortProblems(merged)
	return merged
}
