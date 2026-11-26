---
section: Fixed
---

## en

- `output.formats` renders checkstyle, code-climate, json, junit-xml, sarif, tab and teamcity byte-identical to golangci-lint 2.15.0, with the `path` option (stdout or a file), the printer order and the stats summary. vxlint no longer prints its own progress lines (`typed:`, `files=`, delegation notices) when a `.golangci.yml` is read. Finding paths are relative to the config file's folder, as golangci-lint prints them. The html format is not rendered in v1 (listed in `lint/DIVERGENCES.md`). Partly addresses a separate change.

## pt-br

- `output.formats` gera checkstyle, code-climate, json, junit-xml, sarif, tab e teamcity byte a byte iguais ao golangci-lint 2.15.0, com a opção `path` (stdout ou arquivo), a ordem dos formatadores e o resumo de estatísticas. O vxlint não imprime mais as linhas de progresso (`typed:`, `files=`, avisos de delegação) ao ler um `.golangci.yml`. Os caminhos dos achados são relativos à pasta do arquivo de configuração, como o golangci-lint os imprime. O formato html não é gerado na v1 (listado em `lint/DIVERGENCES.md`). Corrige parcialmente a separate change.
