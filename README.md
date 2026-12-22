# Console

**Documentation:** <https://concertalis.github.io/console/> — guides, the public contract ADR and the API reference.

Typed commands, options, arguments, exit codes and structured machine output.

> **Status: v0.2.0.** The public contract in
> [ADR 0001](docs/adr/0001-public-contract.md) is implemented: the command tree,
> pure `Check` and `Parse`, typed commands with `Run`, stable exit-code mapping,
> versioned text and JSON output, completion scripts, the `conformance` helpers
> and the `descriptor` intelligence export.
>
> v0.2.0 is additive: `Flag` gains `Boolean` and `ZeroDefault` for the
> authorization rules below, and `internal/probe` still compiles the v0.1.0
> surface.

## Module

```text
github.com/concertalis/console
```

Requires Go 1.27 or later. The root package and `conformance` use only the
standard library. `descriptor` adds `github.com/concertalis/contracts` v0.1.0,
the module's only ecosystem dependency.

## Usage

Declare a typed command, parse argv and run it with structured output:

```go
root := console.TypedCommand{
	Name: "app",
	Handler: func(_ context.Context, _ console.Values) (any, error) {
		return "migrated", nil
	},
}
var stdout bytes.Buffer
result := console.Run(context.Background(), root, nil, console.RunOptions{
	Mode:   console.Machine,
	Format: console.FormatJSON,
	Stdout: &stdout,
})
fmt.Println(result.ExitCode)
fmt.Print(stdout.String())
// 0 ok
// {"schema_version":1,"ok":true,"exit_code":0,"command":["app"],"data":"migrated"}
```

The v0.1.0 raw tree is still available when a typed tree is not needed:

```go
root := console.Command{
	Name: "app",
	Subcommands: []console.Command{{
		Name:  "migrate",
		Flags: []console.Flag{{Name: "to", Required: true}},
	}},
}
code, problems := console.Check(root, console.Request{
	Path: []string{"migrate"},
	Mode: console.Machine,
})
fmt.Println(code)
for _, problem := range problems {
	fmt.Println(problem.Kind, problem.Subject)
}
// 2 usage
// missing flag to
```

Runnable versions live in `example_test.go`, and `go test ./...` executes them.

## Authorization

A destructive flag needs explicit authorization (`--authorize`, or
`RunOptions.Authorized` / the `authorized` argument to `Parse`):

- Any supplied value of a destructive non-boolean option needs authorization,
  including `false`, `f` or `0`; only a flag marked boolean treats an explicit
  false value as harmless.
- `Option[bool]` with no custom `Parse` sets `Flag.Boolean`, so an explicit
  false value does not need authorization; a non-boolean option always does.
- An active default needs authorization even when the option is omitted. A typed
  option's zero default is inactive regardless of formatted text
  (`Flag.ZeroDefault`); a non-empty default on a non-boolean flag and a true
  default on a boolean flag are active.

Authorization is required in every mode, and `Check` never prompts or reads the
environment.

## What v0.2.0 does not do

- No CLI binary or application framework: the library declares, parses, checks,
  runs and renders one command tree.
- No terminal prompts or TTY interaction; `Check` and `Parse` are pure.
- No configuration-file or environment loading.
- No shell completion execution: completion scripts are generated for bash, zsh
  and fish.
- No global command registry.

## Place in the ecosystem

| | |
|---|---|
| Layer | foundation |
| Umbrella milestone | M1 |
| Ecosystem dependencies | `contracts` |
| Optional adapters | none |
| Used by | `concertalis` |

Every Concertalis component works without the framework distribution, an LLM,
MCP, a network connection or telemetry.

## License

BSD-3-Clause. See [LICENSE](LICENSE).

---

Part of the Concertalis ecosystem. A Phillarmonic Software project.
