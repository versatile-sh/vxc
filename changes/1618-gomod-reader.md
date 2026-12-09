---
section: Changed
---

## en

- `vxtest` and the package loader read go.mod and go.work with vxc's own parser, `kit/gomod`, instead of `golang.org/x/mod`: the result is the same for every valid file, an invalid file fails with the go command's message, and the parser has no package-level state, so it adds no work at start-up. `vxtest` still links `golang.org/x/mod` through the hosted linters of the typed engine. Refs #1618.

## pt-br

- O `vxtest` e o carregador de pacotes leem o go.mod e o go.work com o parser próprio do vxc, `kit/gomod`, em vez do `golang.org/x/mod`: o resultado é o mesmo para todo arquivo válido, um arquivo inválido falha com a mensagem do comando go, e o parser não tem estado no nível do pacote, então não acrescenta trabalho na inicialização. O `vxtest` ainda liga o `golang.org/x/mod` pelos linters hospedados do motor tipado. Refs #1618.
