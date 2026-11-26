---
section: Added
---

## en

- vxlint hosts `exhaustive` at golangci-lint 2.15.0's pin (v0.15.0) with every `linters.settings.exhaustive` key through `typed-options`, the four old key names 2.15.0 still reads included, golangci-lint's message text, and its wrong-typed values failing the run with golangci-lint's exit code and text. Its package-level flags are set under a lock and its repeated flags are reset between configurations, so two configurations never mix, and its facts cross packages through the cache. A `.golangci.yml` read directly or migrated runs it instead of reporting it missing. This is a bridge: `exhaustive` is to be rewritten as vxc code later.

## pt-br

- O vxlint hospeda o `exhaustive` na versão fixada pelo golangci-lint 2.15.0 (v0.15.0), com todas as chaves de `linters.settings.exhaustive` por `typed-options`, incluídos os quatro nomes antigos que o 2.15.0 ainda lê, com o texto de mensagem do golangci-lint, e com valores de tipo errado fazendo a execução falhar com o código de saída e o texto do golangci-lint. Seus flags de pacote são definidos sob um lock e seus flags repetidos são zerados entre configurações, então duas configurações nunca se misturam, e seus fatos cruzam pacotes pelo cache. Um `.golangci.yml` lido diretamente ou migrado o roda em vez de reportá-lo como ausente. Isto é uma ponte: o `exhaustive` será reescrito como código do vxc mais adiante.
