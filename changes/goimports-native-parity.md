---
section: Fixed
---

## en

- vxfmt's native goimports matched goimports less than claimed in two cases found by fuzzing: it printed once where goimports reformats its own output a second time (a block comment before a declaration stayed on the declaration's line), and it dropped a block comment that ends right at the `)` of an import block. Both now match goimports 0.53.0, and both inputs are part of the fuzz corpus.

## pt-br

- O goimports nativo do vxfmt divergia do goimports em dois casos achados por fuzzing: imprimia uma vez onde o goimports reformata a própria saída uma segunda vez (um comentário de bloco antes de uma declaração ficava na linha dela), e apagava um comentário de bloco que termina bem no `)` de um bloco de import. Os dois agora batem com o goimports 0.53.0, e as duas entradas fazem parte do corpus de fuzz.
