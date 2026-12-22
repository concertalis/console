# A typed command tree for Go command-line tools

Console is a Go library for people building command-line tools that an agent may
call, where a missing value must never turn into a prompt. It declares a command
tree once, checks an invocation against it without touching a terminal, and
returns an exit code plus every problem it found.

> **Status: v0.2.0.** The public contract in
> [ADR 0001](adr/0001-public-contract.md) is implemented: the command tree,
> pure checking and parsing, typed commands with `Run`, stable exit-code
> mapping, versioned text and JSON output, completion scripts, the
> `conformance` helpers and the `descriptor` intelligence export. The additions
> are additive; `Flag` gains `Boolean` and `ZeroDefault`, and `internal/probe`
> still compiles the v0.1.0 surface.

## What it does

- **A command tree, declared once.** Name, summary, flags and subcommands, so the
  same declaration drives execution, help, completion and the JSON view.
- **Flags with intent.** Required, destructive, or interactive-only.
- **Checking is pure.** `Check` reads no terminal and no environment. It returns an
  exit code and every problem it found.
- **Machine mode means machine mode.** A flag that exists only to gather
  interactive input is refused in machine mode instead of prompting.
- **Destructive work needs authorization.** A destructive flag without an
  explicit authorization is an error, not a warning. Any supplied value of a
  destructive non-boolean option needs authorization, including `false`, `f`
  or `0`; only a boolean flag marked `Boolean` treats an explicit false value
  as harmless. An active default needs authorization even when the option is
  omitted, while a typed option's zero default (`ZeroDefault`) is inactive
  regardless of formatted text.
- **Typed commands and output.** `TypedCommand`, `Option[T]`, `Arg[T]` and
  `Run` parse, run and render one `Result`; text and JSON envelopes carry
  `schema_version`, and shell completion scripts are generated for bash, zsh
  and fish.
- **Intelligence descriptors.** `console/descriptor` exports a `handler` node
  per command path and a `dto` node per flag, joined by `accepts` edges.

## How one request becomes one exit code

`Check` can find several problems in one invocation, and the code it returns is
the highest severity among them, so a destructive flag without authorization
reports as `ExitUnauthorized` rather than as the `ExitUsage` its missing
neighbour would also deserve.

```mermaid
flowchart TD
    Validate["Command.Validate at startup"] -->|"InvalidCommand"| Usage["ExitUsage (2)"]
    Request["Request: Path, Values, Mode, Authorized"] --> Check["Check(root, request)"]
    Check --> Bad["UnknownCommand, UnknownFlag, MissingFlag"]
    Bad --> Usage
    Check -->|"InteractiveOnlyFlag in Machine mode"| Usage
    Check -->|"Unauthorized: Destructive without authorization"| Unauthorized["ExitUnauthorized (3)"]
    Check -->|"no problems"| OK["ExitOK (0)"]
    Usage --> Return["Check returns the highest severity"]
    Unauthorized --> Return
    OK --> Return
```

## Module

```text
github.com/concertalis/console
```

Requires Go 1.27 or later. `go.mod` requires
`github.com/concertalis/contracts` v0.1.0; the root package and `conformance`
use only the standard library, and `descriptor` is the only subpackage that
imports `contracts`.

## What v0.2.0 does not do

- No CLI binary or application framework, and no global command registry.
- No terminal prompts or TTY interaction; `Check` and `Parse` are pure.
- No configuration-file or environment loading.
- No shell completion execution: scripts are generated for bash, zsh and fish.

## Development

```bash
xdrun --list
xdrun ci
```

The library has no CLI of its own, so there is no binary to build or package.

## License

BSD-3-Clause. See [LICENSE](https://github.com/concertalis/console/blob/master/LICENSE).

---

Part of the Concertalis ecosystem. A Phillarmonic Software project.
