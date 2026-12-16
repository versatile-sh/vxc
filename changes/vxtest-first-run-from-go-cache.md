---
section: Changed
---

## en

- The first `-build scheduled` run with some settings takes from Go's build cache what `go test` left there: compiled packages, test packages, vet facts and clean vet results. Until now it compiled the standard library and every dependency again and vetted them, with a full cache beside it. A run after a new import takes only the standard library from there. The findings of vet are the same, and an archive or a vet result is used only for the sources Go read.

## pt-br

- A primeira execução com `-build scheduled` em uma configuração usa do cache de build do Go o que o `go test` deixou ali: pacotes compilados, pacotes de teste, fatos do vet e resultados limpos do vet. Até agora ela compilava de novo a biblioteca padrão e todas as dependências e passava o vet nelas, com um cache cheio ao lado. Uma execução depois de um import novo pega dali só a biblioteca padrão. Os achados do vet são os mesmos, e um pacote ou resultado do vet só é usado para os fontes que o Go leu.
