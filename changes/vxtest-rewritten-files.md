---
section: Fixed
---

## en

- `vxtest` stores a result only when every path the test read is, after the run, in the state the run found it in: a test that starts a program and leaves another state behind, such as a counter, was served as passed from then on where `go test` fails.
- A test that writes over a file in every run and leaves it as it found it is now served from the cache; such a package ran again each time, as gin does.

## pt-br

- O `vxtest` só guarda um resultado quando cada caminho que o teste leu está, depois da execução, no estado em que ela o encontrou: um teste que inicia um programa e deixa outro estado, como um contador, passava a ser servido como aprovado onde o `go test` falha.
- Um teste que sobrescreve um arquivo a cada execução e o deixa como encontrou agora é servido do cache; um pacote assim rodava de novo toda vez, como o gin.
