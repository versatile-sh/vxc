---
section: Changed
---

## en

- A typed run that reports a `typecheck` finding compiles less. The finding comes from the failing packages with the lowest import height, so `go list -export` now runs only on the packages at or below the height of a failure the run already knows (a type error or a failed cgo preprocessing found by the typed engine, a load error of the plain listing), and on every package as before when it knows none, when the listing has an import cycle, a load error without a position or one that depends on which packages are listed, or when no package fails at or below that height. The findings, standard error and the exit status do not change.

## pt-br

- Uma execução tipada que reporta um achado `typecheck` compila menos. O achado vem dos pacotes com falha de menor altura de importação, então o `go list -export` agora roda só nos pacotes até a altura de uma falha que a execução já conhece (um erro de tipo ou um pré-processamento cgo que falhou no motor tipado, um erro de carga da listagem simples), e em todos os pacotes, como antes, quando ela não conhece nenhuma, quando a listagem tem um ciclo de importação, um erro de carga sem posição ou um que depende de quais pacotes são listados, ou quando nenhum pacote falha até essa altura. Os achados, a saída de erro e o código de saída não mudam.
