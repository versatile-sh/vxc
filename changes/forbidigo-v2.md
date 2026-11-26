---
section: Fixed
---

## en

- A version 2 `.golangci.yml` read directly whose `linters.settings.forbidigo.forbid` has a bare string entry (`- '^print.*$'`) is a config error, `.golangci.yml:<line>: 'linters.settings.forbidigo.forbid[0]' expected a map, got 'string'`, exit 3, as golangci-lint 2.15.0 refuses it; a version 1 file keeps accepting bare strings.

## pt-br

- Um `.golangci.yml` versão 2 lido diretamente cujo `linters.settings.forbidigo.forbid` tem uma entrada de string solta (`- '^print.*$'`) é um erro de configuração, `.golangci.yml:<line>: 'linters.settings.forbidigo.forbid[0]' expected a map, got 'string'`, saída 3, como o golangci-lint 2.15.0 recusa; um arquivo versão 1 continua aceitando strings soltas.
