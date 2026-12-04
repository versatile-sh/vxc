---
section: Changed
---

## en

- A typed run stops analysing once a package fails to type-check, because the typecheck finding replaces every other finding of the run. The packages after it are still type-checked, so the finding keeps its selection and wording, and the analysis is never written to the cache. When the peer `go list` then does not confirm the failure, the run starts again with the full analysis, so the output stays the same. An analyzer that crashes in a healthy package of such a run no longer sets the exit status. Refs a separate change.

## pt-br

- Uma execução tipada para de analisar assim que um pacote falha na checagem de tipos, porque o achado `typecheck` substitui todos os outros achados da execução. Os pacotes seguintes ainda têm os tipos checados, então o achado mantém seleção e texto, e a análise nunca é gravada no cache. Quando o `go list` par não confirma a falha, a execução recomeça com a análise completa, e a saída continua a mesma. Um analisador que quebra em um pacote saudável de uma execução assim não define mais o código de saída. Refs a separate change.
