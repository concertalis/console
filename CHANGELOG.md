# Changelog

All notable changes to Console are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and this project adheres
to [Semantic Versioning](https://semver.org/).

## [Unreleased]

## [0.2.0] - 2026-12-22

### Added

- Typed command definitions (`TypedCommand`, `Option[T]`, `Arg[T]`), argv parsing
  into `Request`, context-aware `Run`, and stable error-class exit code mapping
  (`ExitCodeFor`, `CommandError`, `ErrorClass`). The additions are additive:
  `Flag` gains `Boolean` and `ZeroDefault` for the authorization rules, and
  `internal/probe` still compiles the v0.1.0 surface.
- Versioned text and JSON renderers (`RenderText`, `RenderJSON`, `Envelope`
  with `schema_version`), writer-injected diagnostics, refusal of destructive
  commands without authorization, and shell completion generation for bash, zsh
  and fish (`Complete`, `WriteCompletion`).
- Authorization rules for destructive flags: `Check` requires authorization for
  any supplied value of a non-boolean destructive option, including `false`, `f`
  or `0`; an explicit false on a flag marked `Boolean` (as `Option[bool]` without
  a custom `Parse` does) is harmless; and a default that is active needs
  authorization even when the option is omitted. A typed option's zero default
  is inactive regardless of formatted text via `ZeroDefault`, while a raw
  non-boolean flag needs authorization for any supplied value and any non-empty
  default.
- Runnable examples for the primary entry points and reusable conformance
  helpers in `conformance/` for tree validation and versioned JSON envelopes.
  The root and conformance packages stay on the standard library with no
  framework distribution dependency.
- Intelligence graph descriptors in `descriptor/`: each declared command path
  exports a `handler` node, each flag exports a `dto` node, and an `accepts` edge
  joins them. The document is byte-stable and carries schema version, source
  span, module version, revision and `declared` evidence. The optional
  subpackage depends only on `contracts`.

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
