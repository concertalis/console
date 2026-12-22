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

v0.1.0 exports none at runtime. The composition milestone exports each declared
command path as an intelligence `handler` node, not as an invented `command`
node, because the twenty-six-kind vocabulary has no `command` kind. Because it
also has no `flag` kind, each command flag becomes a `DTO` node, the closest
existing kind for an input shape, and an `accepts` edge joins the handler to each
flag it accepts. The `descriptor` package fixed in the amendments below
implements that mapping. Nothing is exported until a file exists to export.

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

## Amendments

### 2026-12-22: public API added since v0.1.0

The v0.1.0 sketch in section 5 remains the base contract and `internal/probe`
still compiles it. The M1 implementation added the surface below without changing
a v0.1.0 identifier or signature.

#### Typed commands, parsing, execution and cancellation

`TypedCommand` declares a command with positional arguments (`Arg[T]`), typed
named options (`Option[T]`), subcommands and a `Handler`. `OptionDef` and
`ArgDef` let one tree hold options and arguments of different types. `Option[T]`
exposes `Flag()` for its ADR 0001 projection and `Value(Values)` to read the
parsed value; `Arg[T]` exposes `Value(Values)`; `Values.Provided` reports whether
the invocation supplied a name. `TypedCommand.Command` projects the typed tree
onto the v0.1.0 `Command` tree so validation, checking, completion and output
share one declaration. `TypedCommand.Validate` and `TypedCommand.Lookup` mirror
the tree operations.

`Parse(root, argv, mode, authorized)` parses raw argv against a `Command` tree
and returns a `Request`; `TypedCommand.Parse(argv, mode, authorized)` parses
argv, applies defaults, converts typed values and returns an `Invocation`
carrying the `Request`, the typed `Values` and the resolved handler. Both accept
`--name=value`, `--name value`, bare boolean flags and the reserved authorization
option below.

`Run(ctx, root, argv, opts)` parses, checks, runs the handler and renders one
`Result`. `RunOptions` carries the mode, caller authorization, output format and
caller-supplied writers. The handler receives `ctx`; cancelling or expiring the
context stops the wait for a handler even when the handler itself ignores the
context, and a pre-cancelled context stops execution before any handler runs.
Cancellation maps to `ExitFailure` through `ExitCodeFor`.

Three additive `ProblemKind` values support positional arguments:
`MissingArgument`, `InvalidArgument` and `UnexpectedArgument`. They are appended
after `Unauthorized`, so the earlier numeric values do not move.

#### Exit code helpers

`ExitCodeFor` maps an error to the stable exit code: nil to `ExitOK`, usage
problems and usage-class errors to `ExitUsage`, unauthorized problems and
unauthorized-class errors to `ExitUnauthorized`, context cancellation to
`ExitFailure`, and any other error to `ExitFailure`. `ErrorClass`
(`ClassFailure`, `ClassUsage`, `ClassUnauthorized`, `ClassCancelled`),
`CommandError`, `Problem.ExitCode` and `Problems.ExitCode` expose the same
mapping to callers that wrap their own failures.

#### Authorization and the reserved option

`AuthorizeFlag` is the reserved option name `authorize`. `TypedCommand.Validate`
refuses an option with that name. `Parse` and `TypedCommand.Parse` consume
`--authorize` (including `--authorize=false`) and set `Request.Authorized`; it is
stripped before checking and never reaches `Request.Values` or any problem.
`RunOptions.Authorized` and the `authorized` argument grant the same
authorization without argv.

A destructive flag needs explicit authorization in every mode. `Check` requires
it for a flag the invocation supplies with an active value, and also for a
declared destructive flag whose default is active even when the invocation omits
it.

Only a real boolean gets the "false is harmless" rule. `Flag` carries two
additive fields for this: `Boolean` says the flag's values are booleans, and
`ZeroDefault` says a typed option's default is the zero value of its type.
`Option[T]` sets `Boolean` only when `T` is `bool` and `Parse` is nil, because a
custom parser can give `false` any meaning; it sets `ZeroDefault` from `T`'s zero
value rather than its formatted text, so a zero `time.Duration` default (`"0s"`)
is inactive. A raw `Flag` that leaves `Boolean` false follows the v0.1.0 rule:
any supplied value, including `f`, `0` or `false`, is active, and an omitted
flag is active when its `Default` is non-empty. A flag that declares itself
boolean follows `strconv.ParseBool`: `false`, `0`, `f` and `FALSE` are inactive
and are allowed without authorization, while a bare flag, `true` or an
unparseable value is active. For an omitted typed option, the zero value of its
type is inactive and a non-zero default is active.

#### Rendered output

`SchemaVersion` (1) names the output envelope version. `Format` (`FormatText`,
`FormatJSON`), `ParseFormat` and `Format.String` select the format. `Envelope`,
`OutputProblem` and `NewEnvelope` build the versioned JSON document.
`RenderJSON`, `RenderText`, `RenderDiagnostics` and `Render` write to
caller-supplied `io.Writer`s; diagnostics go to the stderr writer the caller
passes. These functions never write to process stdout or stderr and never call
`os.Exit`.

#### Completion

`Shell` (`ShellBash`, `ShellZsh`, `ShellFish`), `ParseShell` and `Shell.String`
name a shell. `Complete` generates a deterministic completion script for a
command tree and `WriteCompletion` writes it to a caller-supplied writer.

#### Conformance package

`github.com/concertalis/console/conformance` provides reusable checks for an
application built on console: `Invocation`, `Run`, `DecodeEnvelope`,
`VerifyTree`, `VerifyJSONInvocation`, `RequireExit`, `RequireTree` and
`RequireJSONInvocation`. `Run` captures streams into buffers rather than using
process streams, so the helpers work in tests and CI without process state.

#### Descriptor package

`github.com/concertalis/console/descriptor` exports a declared command tree to
the intelligence graph and adds `contracts v0.1.0` as a dependency of that
subpackage. The root package still uses only the standard library. The package
surface is `SchemaVersion`, `NodeKind` (`NodeHandler` = `"handler"`, `NodeDTO` =
`"DTO"`), `EdgeKind` (`EdgeAccepts` = `"accepts"`), `Confidence` (`Declared` =
`"declared"`), `Node`, `Edge`, `Graph`, `Declaration`, `Request`, `Export` and
the errors `ErrNoDeclarations`, `ErrMissingPackage`, `ErrMissingSpan` and
`ErrInvalid`.

The mapping settles section 8 and overrides the task wording that spoke of
`command` nodes:

- Each declared command path, including the root and every subcommand path,
  becomes one `handler` node. Its name is the command path, such as
  `app db migrate`.
- The vocabulary has no `flag` or `option` kind. Each flag becomes one `DTO`
  node, the closest existing kind for an input shape, named `--<flag>`, and the
  handler points to it with an `accepts` edge.
- Node IDs are kind-prefixed strings per container ADR 0003 section 4 and
  intelligence ADR 0001, not `contracts.QualifiedID`:
  `handler:<package>:<command path>` and
  `dto:<package>:<command path> --<flag>`. The package qualifies the subject so
  two packages can declare commands with the same path.
- Every declaration carries its package, a non-zero valid source span and its
  module version. Every node carries that schema version, source span, module
  version and the request revision. Every `accepts` edge carries `declared`
  confidence and `file:line` evidence naming the command path and flag.
- Nodes sort by ID and edges by `from`, `kind`, then `to`, and no map is encoded,
  so marshalling the same request twice gives identical bytes. A missing
  package, missing or invalid span, invalid command tree and duplicate node ID
  are errors, and `Export` returns a zero graph on error.

`contracts` is published, so section 7's note that there is no `require` line
applies to v0.1.0 only; the module now requires `contracts v0.1.0` with no
`replace` directive.
