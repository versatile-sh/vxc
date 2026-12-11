---
section: Changed
---

## en

- vxtest converts test output to JSON events in its own process, with a port of the `test2json` converter, instead of building `go tool test2json` and piping every package through it. A cold run no longer compiles the tool and does not start one converter process per package. The events and the text are the same as before. The port matches Go 1.27; with any other toolchain vxtest builds and uses `go tool test2json` as before.

## pt-br

- O vxtest converte a saída dos testes em eventos JSON no próprio processo, com uma porta do conversor `test2json`, em vez de compilar o `go tool test2json` e passar cada pacote por ele. Uma execução a frio não compila mais a ferramenta nem inicia um processo conversor por pacote. Os eventos e o texto são os mesmos de antes. A porta corresponde ao Go 1.27; com qualquer outra toolchain o vxtest compila e usa o `go tool test2json` como antes.
