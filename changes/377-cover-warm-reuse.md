---
section: Fixed
---

## en

- A second identical `-cover` run reuses the test binaries of the first instead of compiling and linking them again. The kept-binary key now includes the coverage mode and the `-coverpkg` selection, so a binary built for one coverage setup is never reused for another.

## pt-br

- Uma segunda execução idêntica com `-cover` reaproveita os binários de teste da primeira em vez de compilá-los e ligá-los de novo. A chave do binário guardado agora inclui o modo de cobertura e a seleção do `-coverpkg`, então um binário montado para uma configuração de cobertura nunca é reaproveitado em outra.
