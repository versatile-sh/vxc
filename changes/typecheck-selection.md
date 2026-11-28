---
section: Fixed
---

## en

- When several packages fail to load, `typecheck` now reports the failing packages with the shortest import chain down to a leaf, standard library included, and every package tied with them, instead of one package picked by file size; the same broken import in two files of one package is reported once, at the first file, as golangci-lint 2.15.0 does. Refs a separate change.

## pt-br

- Quando vários pacotes falham ao carregar, o `typecheck` agora reporta os pacotes com falha com a menor cadeia de imports até uma folha, biblioteca padrão incluída, e todos os empatados com eles, em vez de um pacote escolhido pelo tamanho dos arquivos; o mesmo import quebrado em dois arquivos de um pacote é reportado uma vez, no primeiro arquivo, como o golangci-lint 2.15.0 faz. Refs a separate change.
