# Contributing to vxc

Thanks for helping. This guide covers the toolchain, the checks a change passes, the commit style and how a pull request
is merged. By taking part you agree to the [Code of Conduct](CODE_OF_CONDUCT.md).

## Toolchain

[mise](https://mise.jdx.dev) installs the pinned toolchain from `mise.toml` (Go, golangci-lint, revive, the formatters
the conformance tests compare against). The repository is a Go workspace (`go.work`) of the modules `kit`, `lint`,
`fmt`, `parser`, `test`, `cmd/vxc` and `tools/staticcheck`; `bench` has its own `bench/go.work`.

```sh
mise install
lefthook install
```

`lefthook install` enables the git hooks in `lefthook.yml`: formatting and fast lint before a commit, the full check
before a push.

## Build, test and lint

| Task | Command |
| --- | --- |
| Build the tools into `.bin/` | `mise run tools` |
| Build every module | `mise run build:all` |
| Format | `mise run fmt` (check only: `mise run fmt:check`) |
| Lint | `mise run lint` |
| Vet | `mise run vet` |
| Tests | `mise run test` |
| Everything a pull request needs | `mise run check` |

Run one package while you work, for example `cd lint && go test ./rules/...`. A test that needs an external tool or a
corpus lives behind a build tag and fails, never skips, when its input is missing.

## Code style

- No inline comments. Every exported symbol has a doc comment of at most two lines, kept current.
- No wall-clock reads outside `app/`, `cmd/` and tests: take a `kit/port.Clock`.
- No `context.Background` outside `app/` and `cmd/`.
- Dependencies point inward: see the layout table in [ARCHITECTURE.md](ARCHITECTURE.md).
- Output that must match a peer tool (golangci-lint, gofmt, gofumpt) is compared byte for byte; a deliberate difference
  is listed in the tool's `DIVERGENCES.md`.

## Commits

Use [Conventional Commits](https://www.conventionalcommits.org): `type(scope): summary`, imperative, at most 72
characters, with `type` one of `feat`, `fix`, `perf`, `refactor`, `test`, `docs`, `chore`, `ci`, `build`. One concern
per commit, and every commit builds. A body is welcome when the why is not obvious.

## Pull requests

Open the pull request against `main`. It is merged with a merge commit once CI is green and a maintainer approved it.

Checklist:

- [ ] `mise run check` passes locally.
- [ ] A fix ships the test that fails without it.
- [ ] A change that claims a speedup carries before and after numbers measured as
      [docs/benchmarks/methodology.md](docs/benchmarks/methodology.md) describes.
- [ ] User-visible changes add a fragment under `changes/` (below); docs follow behaviour.
- [ ] No secrets, personal paths or host names in the diff.

## Changelog fragments

A pull request adds one fragment, `changes/<topic>.md`, instead of editing [CHANGELOG.md](CHANGELOG.md):

```markdown
---
section: Added
---

## en

- What changed for a user, in one or two sentences.

## pt-br

- O mesmo texto em português.
```

`section` is `Added`, `Changed`, `Removed` or `Fixed`. `mise run changes:check` validates the fragments.

## Licences

vxc is MIT licensed and links only permissively licensed code (MIT, BSD, Apache-2.0, ISC). `mise run licence` fails
when a linked module carries another licence. Code copied from another project keeps its licence file and is named in
[NOTICE](NOTICE).

## Security

Do not open a public issue for a vulnerability; follow [SECURITY.md](SECURITY.md).
