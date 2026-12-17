---
section: Fixed
---

## en

- vxtest keeps the test binaries within the cache limit. A run stores at most the limit, a binary past it is removed right after its test while its inert mark stays, and a trim may remove the newest binary of a package once it has been idle for an hour. On Kubernetes, 25 GB stayed on disk against a limit of 4 GB. Fixes #724.

## pt-br

- O vxtest mantém os binários de teste dentro do limite do cache. Uma rodada guarda no máximo o limite, o binário que não cabe é apagado logo depois do teste e a marca de inerte dele fica, e a faxina pode apagar o binário mais novo de um pacote depois de uma hora parado. No Kubernetes, 25 GB ficavam no disco contra um limite de 4 GB. Corrige #724.
