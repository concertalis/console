# A typed command tree for Go command-line tools

Console is a Go library for people building command-line tools that an agent may
call, where a missing value must never turn into a prompt. It declares a command
tree once, checks an invocation against it without touching a terminal, and
returns an exit code plus every problem it found.

> **Status: v0.1.0, contract only.** The v0.1.0 surface is fixed by the
> [public contract ADR](adr/0001-public-contract.md) and compiled in
> `internal/probe`; no implementation ships with the release yet.

## What it does

- **A command tree, declared once.** Name, summary, flags and subcommands, so the
  same declaration drives execution, help, completion and the JSON view.
- **Flags with intent.** Required, destructive, or interactive-only.
- **Checking is pure.** `Check` reads no terminal and no environment. It returns an
  exit code and every problem it found.
- **Machine mode means machine mode.** A flag that exists only to gather
  interactive input is refused in machine mode instead of prompting.
- **Destructive work needs authorization.** A destructive flag without an
  explicit authorization is an error, not a warning.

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

Ecosystem dependency: `contracts`. Not published yet, so v0.1.0 has no `require`
line and the probe keeps its shapes locally.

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
