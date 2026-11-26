---
section: Fixed
---

## en

- The native varnamelen no longer names a different variable on each run of the same tree. When two parameters, results or variables of one declaration share a position, the finding is now always the one golangci-lint reports (the later name of the declaration, `t` rather than `s`), instead of whichever map iteration gave first.

## pt-br

- O varnamelen nativo deixou de nomear uma variável diferente a cada execução na mesma árvore. Quando dois parâmetros, resultados ou variáveis de uma mesma declaração compartilham a posição, o achado agora é sempre o que o golangci-lint reporta (o nome posterior da declaração, `t` e não `s`), em vez do que a iteração do mapa devolvesse primeiro.
