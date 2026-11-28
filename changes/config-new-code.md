---
section: Fixed
---

## en

- `//nolint:forbidigo` suppresses the `forbidigo` rule as well as `forbid-call`: the alias list of a hosted linter now includes its own name (compose, gitea). Refs a separate change.
- Standard-library packages are typed at the toolchain Go version, as golangci-lint does, so the govet `inline` check reports "cannot inline ... into a file using go1.13" for a `go 1.13` module as golangci-lint does, where it used to type the standard library at go1.13 (esbuild, terraform). Refs a separate change.

## pt-br

- `//nolint:forbidigo` suprime a regra `forbidigo` além de `forbid-call`: a lista de aliases de um linter hospedado agora inclui o próprio nome (compose, gitea). Refs a separate change.
- Pacotes da biblioteca padrão são tipados na versão do Go da toolchain, como o golangci-lint faz, então a verificação `inline` do govet reporta "cannot inline ... into a file using go1.13" em um módulo `go 1.13` como o golangci-lint, em vez de tipar a biblioteca padrão em go1.13 (esbuild, terraform). Refs a separate change.
