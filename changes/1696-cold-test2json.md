---
section: Changed
---

## en

- `vxtest` no longer builds the `test2json` tool while the first test binaries are still being compiled: on an empty build cache the tool build compiled the standard library a second time in parallel with the batched `go list`, which cost about 2.7 s on a cold run. The build now starts when the first test binary is ready. Output and events are unchanged. Fixes #1696.

## pt-br

- O `vxtest` não compila mais a ferramenta `test2json` enquanto os primeiros binários de teste ainda estão sendo compilados: com o cache de build vazio, a compilação da ferramenta compilava a biblioteca padrão uma segunda vez em paralelo com o `go list` em lote, o que custava cerca de 2,7 s em uma execução a frio. A compilação agora começa quando o primeiro binário de teste fica pronto. A saída e os eventos não mudam. Fixes #1696.
