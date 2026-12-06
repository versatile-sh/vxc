---
section: Fixed
---

## en

- vxlint's wrapcheck no longer panics with "type parameter bound more than once" on an unwrapped error from a generic function of another module that returns inside a range-over-func loop: it prints the signature as golangci-lint 2.15.0 does, type parameters and (#rv1 error) included. The same names now show for a callee declared after a //line directive, for a callee in a cgo package and for a range over a type parameter whose type set is a func.
- wrapcheck reads each file of a dependency once to find those callees, instead of once per callee: on a dependency with 2,000 called functions in one file a run went from 6.1 s to 0.2 s.

## pt-br

- O wrapcheck do vxlint não entra mais em pânico com "type parameter bound more than once" num erro sem embrulho vindo de uma função genérica de outro módulo que retorna dentro de um laço range-over-func: ele mostra a assinatura como o golangci-lint 2.15.0 mostra, com os parâmetros de tipo e (#rv1 error). Os mesmos nomes agora aparecem para uma função declarada depois de uma diretiva //line, para uma função de um pacote cgo e para um range sobre um parâmetro de tipo cujo conjunto de tipos é uma func.
- O wrapcheck lê cada arquivo de uma dependência uma vez para achar essas funções, e não uma vez por função chamada: numa dependência com 2.000 funções chamadas num só arquivo, uma execução caiu de 6,1 s para 0,2 s.
