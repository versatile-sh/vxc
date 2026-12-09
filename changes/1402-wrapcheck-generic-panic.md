---
section: Fixed
---

## en

- vxlint's wrapcheck no longer panics with "type parameter bound more than once" on an unwrapped error from a generic function of another module that returns inside a range-over-func loop: it prints the signature as golangci-lint 2.15.0 does, type parameters and (#rv1 error) included. The same names now show for a callee declared after a //line directive, for a callee in a cgo package, for a range over a type parameter whose core type is a func, as the compiler decides it (a constraint that intersects the func term away gives a plain error), and for a callee whose file GOFLAGS -overlay replaces: the type check and the result-name scan both read the replacement, so lines, swapped functions and functions that exist only in the overlay all match, a quoted GOFLAGS is split as the go command splits it, a relative overlay path resolves against the working directory, and the files of the linted packages themselves are read from disk, as golangci-lint reads them.
- wrapcheck reads each file of a dependency once to find those callees, instead of once per callee, and keeps only their positions: no syntax tree stays alive after the scan: on a dependency with 2,000 called functions in one file a run went from 8.8 s to 0.24 s.
- An analyzer panic is printed on stderr even when the wide typecheck also reports errors.

## pt-br

- O wrapcheck do vxlint não entra mais em pânico com "type parameter bound more than once" num erro sem embrulho vindo de uma função genérica de outro módulo que retorna dentro de um laço range-over-func: ele mostra a assinatura como o golangci-lint 2.15.0 mostra, com os parâmetros de tipo e (#rv1 error). Os mesmos nomes agora aparecem para uma função declarada depois de uma diretiva //line, para uma função de um pacote cgo, para um range sobre um parâmetro de tipo cujo tipo núcleo é uma func, como o compilador decide (uma restrição cuja interseção elimina o termo func dá um error simples), e para uma função cujo arquivo o -overlay do GOFLAGS substitui: a checagem de tipos e a busca de nomes de resultado leem a substituição, então linhas, funções trocadas e funções que só existem no overlay batem, um GOFLAGS com aspas é dividido como o comando go divide, um caminho de overlay relativo é resolvido a partir do diretório de trabalho, e os arquivos dos próprios pacotes analisados são lidos do disco, como o golangci-lint lê.
- O wrapcheck lê cada arquivo de uma dependência uma vez para achar essas funções, e não uma vez por função chamada, e guarda só as posições delas: nenhuma árvore sintática fica viva depois da busca: numa dependência com 2.000 funções chamadas num só arquivo, uma execução caiu de 8,8 s para 0,24 s.
- O pânico de um analisador aparece no stderr mesmo quando a checagem de tipos ampla também reporta erros.
