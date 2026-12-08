---
section: Changed
---

## en

- `vxlint` warns on standard error when the golangci-lint it delegates to is not 2.15.0 (a pre-release such as `2.15.0-rc.1` or a bare `2.15` included), the version its findings match (`vxlint: golangci-lint 2.14.1 is on the PATH, not 2.15.0, ...`), also when that golangci-lint fails; it still runs it.
- The GitHub Action installs golangci-lint 2.15.0 beside vxc when the workspace holds a `.golangci.*` config, checked against the SHA-256 the action pins for each platform and the checksums file of its release, so a `.golangci.yml` with linters `vxc lint` delegates no longer fails with exit 2 in CI. The new `golangci-lint-version` input picks another release (checked against its checksums file alone); empty installs none.

## pt-br

- O `vxlint` avisa na saída de erro quando o golangci-lint para o qual delega não é o 2.15.0 (incluindo uma pré-release como `2.15.0-rc.1` ou um `2.15` sem patch), a versão com que os achados batem (`vxlint: golangci-lint 2.14.1 is on the PATH, not 2.15.0, ...`), também quando esse golangci-lint falha; ele continua rodando.
- A GitHub Action instala o golangci-lint 2.15.0 junto com o vxc quando o workspace tem uma config `.golangci.*`, conferido contra o SHA-256 que a action fixa para cada plataforma e contra o arquivo de checksums da release, então um `.golangci.yml` com linters que o `vxc lint` delega não falha mais com exit 2 no CI. A nova entrada `golangci-lint-version` escolhe outra versão (conferida só contra o arquivo de checksums); vazia não instala nenhuma.
