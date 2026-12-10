---
section: Changed
---

## en

- vxtest keeps up to four linked test binaries per package instead of one, evicting the least recently used (and trimming the store to 4 GiB, never the latest binary of a package), so a revert, a branch switch, a bisect or toggling `-race` reuses the earlier binary instead of linking it again. Test results and output are unchanged. Refs #7.

## pt-br

- O vxtest guarda até quatro binários de teste linkados por pacote em vez de um, descartando o usado há mais tempo (e limitando o total a 4 GiB, sem nunca descartar o binário mais recente de um pacote), então um revert, uma troca de branch, um bisect ou ligar e desligar `-race` reaproveita o binário anterior em vez de linká-lo de novo. Resultados e saída dos testes não mudam. Refs #7.
