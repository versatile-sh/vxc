---
section: Changed
---

## en

- A vxtest run in which a package fails `go vet` again no longer links that package's test binary before it reports the failure. A repeated run reads its cost records fewer times, reads the per-test ones only when it needs them, hashes the test sources once, and asks git and vxlint fewer questions. See #854.

## pt-br

- Uma execução do vxtest em que um pacote falha de novo no `go vet` não monta mais o binário de teste desse pacote antes de mostrar a falha. Uma execução repetida lê os registros de custo menos vezes, lê os de cada teste apenas quando precisa, calcula o hash dos arquivos de teste uma vez só e faz menos perguntas ao git e ao vxlint. Veja #854.
