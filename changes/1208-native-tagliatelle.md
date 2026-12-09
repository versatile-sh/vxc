---
section: Added
---

## en

- `tagliatelle` runs on vxc's own port (`lint/typed/native/tagliatelle`, from github.com/ldez/tagliatelle v0.8.0, Apache-2.0; see NOTICE) with golangci-lint 2.15.0's settings: `rules`, `extended-rules`, `use-field-name`, `ignored-fields` and `overrides` (`pkg`, `ignore` and the same keys) are read through `typed-options`, and an unknown key is rejected, and a setting of the wrong type keeps the linter on golangci-lint, which words that error. The findings, messages and positions match golangci-lint 2.15.0 on the conformance scenarios and on the prometheus, hugo and k6 corpora; the one finding golangci-lint keeps when two share a line is random in golangci-lint itself (see `lint/DIVERGENCES.md`).

## pt-br

- `tagliatelle` roda no port próprio do vxc (`lint/typed/native/tagliatelle`, de github.com/ldez/tagliatelle v0.8.0, Apache-2.0; veja NOTICE) com as configurações do golangci-lint 2.15.0: `rules`, `extended-rules`, `use-field-name`, `ignored-fields` e `overrides` (`pkg`, `ignore` e as mesmas chaves) são lidos por `typed-options`, e uma chave desconhecida é recusada, e uma configuração de tipo errado mantém o linter no golangci-lint, que redige esse erro. Os achados, mensagens e posições coincidem com o golangci-lint 2.15.0 nos cenários de conformidade e nos corpora prometheus, hugo e k6; o achado que o golangci-lint mantém quando dois dividem a linha é aleatório no próprio golangci-lint (veja `lint/DIVERGENCES.md`).
