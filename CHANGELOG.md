# Changelog

All notable changes to Console are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and this project adheres
to [Semantic Versioning](https://semver.org/).

## [Unreleased]

### Added

- Typed command definitions (`TypedCommand`, `Option[T]`, `Arg[T]`), argv parsing
  into `Request`, context-aware `Run`, and stable error-class exit code mapping
  (`ExitCodeFor`, `CommandError`, `ErrorClass`). The ADR 0001 surface stays
  unchanged and `internal/probe` still compiles it.
- Versioned text and JSON renderers (`RenderText`, `RenderJSON`, `Envelope`
  with `schema_version`), writer-injected diagnostics, refusal of destructive
  commands without authorization in machine mode, and shell completion
  generation for bash, zsh and fish (`Complete`, `WriteCompletion`).
- Runnable examples for the primary entry points and reusable conformance
  helpers in `conformance/` for tree validation and versioned JSON envelopes.
  The module stays on the standard library with no framework distribution
  dependency.

### Fixed

- `Check` now requires authorization for destructive flags whose declared value
  is active by default, even when the invocation does not mention them. An
  explicitly supplied boolean false is no longer treated as an active
  destructive action.

## [0.1.0] - 2026-12-03

### Added

- The public contract fixed by [ADR 0001](docs/adr/0001-public-contract.md) and
  compiled by `internal/probe`, so the declared API cannot drift from the
  specification without a failing test.
- The published documentation site and the ecosystem specification reference.

### Notes

- v0.1.0 is a contract release. The importable package holds its documentation
  only; the implementation lands in a later minor version, which may add
  identifiers but cannot remove or change the ones fixed here.

### Added

- Repository skeleton: README, LICENSE (BSD-3-Clause), AGENTS.md, SCAFFOLDING.md.
