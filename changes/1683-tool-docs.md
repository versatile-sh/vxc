---
section: Changed
---

## en

- The vxlint and vxfmt docs match the current flags, config keys, defaults and exit codes: the README and the config pages drop the `-pattern` flag and the `-r` vxfmt flag, list golines among the vxfmt formatters, state exit statuses 3, 4, 5 and 7 for every run, document `vxfmt migrate -vxc` and the golangci-lint config vxfmt reads without a `.vxfmt.yml`, say that a syntax error inside a function body is reported with or without `-full-parse`, and show the `cached=` count in every sample summary line (#1683).
- The vxtest docs state twelve `go vet` analyzers on Go 1.27, `--vet auto` reading the `lint:` section of `vxc.yml`, exit status 2 for config errors, the `-threads` and `-cpus` defaults, the `ignored` class and the `warning`, `cost`, `exec` and `granular` fields of the selection JSON (#1683).

## pt-br

- A documentação do vxlint e do vxfmt confere com as flags, chaves de configuração, padrões e códigos de saída atuais: o README e as páginas de configuração tiram a flag `-pattern` e a flag `-r` do vxfmt, listam o golines entre os formatadores do vxfmt, informam os códigos de saída 3, 4, 5 e 7 para toda execução, documentam `vxfmt migrate -vxc` e a configuração do golangci-lint que o vxfmt lê sem um `.vxfmt.yml`, dizem que um erro de sintaxe dentro de um corpo de função é reportado com ou sem `-full-parse` e mostram a contagem `cached=` em toda linha de resumo de exemplo (#1683).
- A documentação do vxtest informa doze analisadores do `go vet` no Go 1.27, `--vet auto` lendo a seção `lint:` do `vxc.yml`, código de saída 2 para erros de configuração, os padrões de `-threads` e `-cpus`, a classe `ignored` e os campos `warning`, `cost`, `exec` e `granular` do JSON de seleção (#1683).
