---
section: Added
---

## en

- vxtest `-split N` runs a package whose recorded tests add up to a second or more as up to N processes of its one test binary, each with a `-run` list balanced by recorded seconds. It is off by default; a package with a `TestMain`, a narrowed run or a past failure runs whole, and a failing split reruns the package whole and reports that run. Refs #206.

## pt-br

- O `-split N` do vxtest roda um pacote cujos testes registrados somam um segundo ou mais como até N processos do seu único binário de teste, cada um com uma lista `-run` balanceada pelos segundos registrados. Vem desligado; um pacote com `TestMain`, execução restrita ou falha anterior roda inteiro, e uma divisão que falha reexecuta o pacote inteiro e relata essa execução. Refs #206.
