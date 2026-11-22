# Changelog

All notable changes are listed here. The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and versions follow [Semantic Versioning](https://semver.org).

## [Unreleased]

## [0.1.0] - 2026-11-21

### Added

- Tier S engine: the `go list ./...` file set with nested modules skipped and build constraints honoured, one parse per file, four worker schedules with identical sorted output.
- The `doccomment` rule, ported from go-lint v0.3.1 with its fixtures; identical findings to `vlint -doccomment` on prometheus.
- `gvl lint`, `gvl probe phases|schedules|parse|daemon` and `gvl bench`, a suite runner that reads wall, CPU and peak memory of each command from `wait4`.
- Benchmark suites for Go and TypeScript linters, the methodology and the results.
- The tree-sitter-go parse probe in Rust.
- Tests: want-annotated golden fixtures, walker and build-constraint cases, schedule determinism under `-race`, a fuzz target, the measurement runner, and a differential test against `vlint` behind the `parity` tag.

[Unreleased]: https://github.com/versatile-sh/go-versatile-lint/compare/v0.1.0...HEAD
[0.1.0]: https://github.com/versatile-sh/go-versatile-lint/releases/tag/v0.1.0
