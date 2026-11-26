---
section: Fixed
---

## en

- A `.golangci.yml` v1 file read directly applies `issues.exclude-dirs-use-default` as golangci-lint 1.64.8 does: unless it is `false`, a finding under a `vendor`, `third_party`, `testdata`, `examples`, `Godeps` or `builtin` directory is dropped (a file named `vendor.go` or a directory named `vendorx` is not), and the file in a `linters.exclusions` section, which that version reads, applies its `paths` and `rules` (`issues.exclude-case-sensitive` included). `vxlint migrate` writes the directory pattern to `exclude-regexp`.
- `vxlint migrate` and the read-through name the golangci-lint 2.15.0 keys it accepts without applying them, instead of dropping them silently: `issues.fix`, `run.modules-download-mode`, `output.formats.<format>.path`, `output.formats.junit-xml.extended`, the v1 `output.formats` list, v1 `issues.include` and `linters.exclusions.warn-unused` are reported as unsupported, and `run.concurrency`, `run.allow-parallel-runners`, `run.allow-serial-runners` and `run.enable-build-vcs` as having no effect on findings. A value those booleans cannot read is refused with exit 3 and golangci-lint's `cannot parse '<key>' as bool` message.

## pt-br

- Um `.golangci.yml` v1 lido diretamente aplica `issues.exclude-dirs-use-default` como o golangci-lint 1.64.8: a menos que seja `false`, um achado sob um diretório `vendor`, `third_party`, `testdata`, `examples`, `Godeps` ou `builtin` é descartado (um arquivo `vendor.go` ou um diretório `vendorx` não é), e a seção `linters.exclusions`, que essa versão lê, aplica seus `paths` e `rules` (`issues.exclude-case-sensitive` incluído). `vxlint migrate` escreve o padrão de diretórios em `exclude-regexp`.
- `vxlint migrate` e a leitura direta nomeiam as chaves do golangci-lint 2.15.0 que aceitam sem aplicar, em vez de descartá-las em silêncio: `issues.fix`, `run.modules-download-mode`, `output.formats.<format>.path`, `output.formats.junit-xml.extended`, a lista `output.formats` da v1, `issues.include` da v1 e `linters.exclusions.warn-unused` são informadas como não suportadas, e `run.concurrency`, `run.allow-parallel-runners`, `run.allow-serial-runners` e `run.enable-build-vcs` como sem efeito sobre os achados. Um valor que esses booleanos não conseguem ler é recusado com saída 3 e a mensagem `cannot parse '<chave>' as bool` do golangci-lint.
