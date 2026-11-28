---
section: Fixed
---

## en

- `//nolint:forbidigo` suppresses a finding of the hosted `forbidigo` rule when it is the linter that runs, as it does in golangci-lint (headscale). Refs a separate change.
- Standard-library packages are typed at the toolchain Go version, as golangci-lint does, so the govet `inline` check reports "cannot inline ... into a file using go1.13" for a `go 1.13` module as golangci-lint does, where it used to type the standard library at go1.13 (esbuild, terraform). Refs a separate change.

## pt-br

- `//nolint:forbidigo` suprime um achado da regra hospedada `forbidigo` quando ela é o linter em execução, como no golangci-lint (headscale). Refs a separate change.
- Pacotes da biblioteca padrão são tipados na versão do Go da toolchain, como o golangci-lint faz, então a verificação `inline` do govet reporta "cannot inline ... into a file using go1.13" em um módulo `go 1.13` como o golangci-lint, em vez de tipar a biblioteca padrão em go1.13 (esbuild, terraform). Refs a separate change.
