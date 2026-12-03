# Console

**Documentation:** <https://concertalis.github.io/console/> — guides, the public contract ADR and the API reference.

Typed commands, options, arguments, exit codes and structured machine output.

> **Status: v0.1.0, contract only.** v0.1.0 publishes the public contract in
> [ADR 0001](docs/adr/0001-public-contract.md); no implementation ships yet, so
> the importable package carries only its package documentation. The proposed
> surface comes from the Concertalis ecosystem specification (§11 Console),
> which is maintained privately.

## Module

```text
github.com/concertalis/console
```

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
