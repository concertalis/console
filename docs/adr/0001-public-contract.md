# ADR 0001: The console public contract

- **Status:** Accepted
- **Date:** 2026-12-02
- **Deciders:** Phillarmonic Software
- **Scope:** the v0.1.0 public API of `github.com/concertalis/console`
- **Sources:** ecosystem specification §11 (Console), §13, ADR 0003

## Context

Specification §11 gives the console one row: "Typed commands, options, args, exit
codes, stdout/stderr", with acceptance requirements "context cancellation,
noninteractive mode, JSON output, shell completion; no prompts in machine mode;
destructive operations require explicit authorization". Section 13 adds the
discovery rules: canonical command names, discoverable aliases, and output a
machine can consume.

The hard part is not a flag parser. It is that a CLI in this ecosystem is used by
an agent as often as by a person, and an agent must never block on a prompt. That
requirement is easy to state and easy to lose: it only takes one code path that
reads a terminal when a value is missing.

So v0.1.0 declares the command tree and checks an invocation against it, purely.
The check reads no terminal and no environment, which makes the machine-mode
guarantee structural rather than a promise: there is no place in this package that
could prompt.

## Decision

### 1. A tree, declared once

```go
Command{Name: "db", Subcommands: []Command{
	{Name: "migrate", Flags: []Flag{
		{Name: "to", Required: true},
		{Name: "drop", Destructive: true},
	}},
}}
```

One declaration feeds execution, help, completion and the JSON description. A
duplicate flag or subcommand name is an error at validation time, because a
duplicate makes both the help text and the completion list ambiguous.

### 2. Flags carry intent

`Required` means the invocation is invalid without it. `Destructive` means it
needs an explicit authorization. `InteractiveOnly` means the flag exists to gather
interactive input and is refused in machine mode.

`Destructive` with `InteractiveOnly` is rejected: a destructive action that also
needs a human to answer a question is exactly the shape that blocks an agent.

### 3. Two modes, one check

`Check` takes the mode as data. In `Machine` mode an interactive-only flag is a
`InteractiveOnlyFlag` problem; the checker does not prompt and does not silently
ignore the flag. In `Interactive` mode the caller may prompt before calling
`Check`; that prompting is the caller's layer, outside this package.

### 4. Exit codes

| Code | Meaning |
|---|---|
| `ExitOK` (0) | the invocation is valid |
| `ExitFailure` (1) | the command ran and failed |
| `ExitUsage` (2) | the invocation or the flag is wrong |
| `ExitUnauthorized` (3) | a destructive flag without authorization |

`Check` returns either `ExitOK` or the highest-severity code its problems deserve,
so a caller can exit with the returned value and nothing else. `ExitFailure` is
reserved for execution and never returned here.

### 5. API sketch for v0.1.0

```go
package console

type Mode uint8

const (
	Interactive Mode = iota + 1
	Machine
)

func ParseMode(s string) (Mode, error)
func (m Mode) String() string

type ExitCode uint8

const (
	ExitOK           ExitCode = 0
	ExitFailure      ExitCode = 1
	ExitUsage        ExitCode = 2
	ExitUnauthorized ExitCode = 3
)

func (c ExitCode) String() string

type Flag struct {
	Name            string
	Usage           string
	Default         string
	Required        bool
	Destructive     bool
	InteractiveOnly bool
}

type Command struct {
	Name        string
	Summary     string
	Flags       []Flag
	Subcommands []Command
}

func (c Command) Validate() error
func (c Command) Lookup(path ...string) (Command, bool)

type Request struct {
	Path       []string
	Values     map[string]string
	Mode       Mode
	Authorized bool
}

type ProblemKind uint8

const (
	InvalidCommand ProblemKind = iota + 1
	UnknownCommand
	UnknownFlag
	MissingFlag
	InteractiveOnlyFlag
	Unauthorized
)

func (k ProblemKind) String() string

type Problem struct {
	Kind    ProblemKind
	Subject string
	Detail  string
}

func (p Problem) Error() string

type Problems []Problem

func (p Problems) Error() string

func Check(root Command, request Request) (ExitCode, Problems)
```

### 6. Error model

`Problem` implements `error` and `Problems` is the batch, ordered by kind then
subject so the output is stable. `InvalidCommand` is the tree-level counterpart of
the other five: it is what `Command.Validate` reports, and a caller validates once
at startup rather than on every invocation.

The package never writes to stdout or stderr and never calls `os.Exit`. It returns
an exit code; the executable decides what that means.

### 7. Allowed ecosystem dependencies

`contracts`, matching the specification §2 row:

| Component | Allowed direct ecosystem dependencies |
|---|---|
| `console` | `contracts` |

Not published yet, so v0.1.0 has no `require` line and no nested module.

### 8. Descriptor node kinds exported to the intelligence graph

v0.1.0 exports none at runtime. A command tree is the natural source of the
`route`-adjacent vocabulary §12.1 calls a `handler`, and the composition milestone
will export `command`-shaped nodes as `handler` nodes with `accepts` edges for
their flags. Nothing is exported until a file exists to export.

### 9. Milestone and compatibility

v0.1.0 is the tree and the check, in M1. Execution, cancellation, JSON output,
completion generation and the context that a handler receives are later
milestones and add functions rather than change these signatures.

## Non-goals

- **A flag parser.** Parsing `argv` into a `Request` is a small, separate function
  that a later milestone adds; the check is what needs the contract.
- **Terminal I/O.** This package has no writer, no reader and no prompt.
- **`os.Exit`.** The executable owns the process.
- **A plugin registry of commands.** Commands are values a caller assembles.

## Consequences

An agent invoking the CLI cannot be blocked by this package, because there is no
code path that could wait for input. The cost is that prompting, when a human does
use the tool, is a layer above `Check` that a caller must write; that layer is
where the decision belongs anyway.

## Validation

```console
$ test -s docs/adr/0001-public-contract.md
$ go vet ./...
$ go test -race ./...
$ xdrun ci
```

The probe compiles the sketch; its tests cover both modes, the four exit codes,
each validation rule, each problem kind, authorization and determinism. The
specification has no Go example for this component, so there is no example to
amend.
