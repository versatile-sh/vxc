---
section: Changed
---

## en

- The in-process `test2json` converter writes each event with a hand-written encoder in place of `encoding/json`, byte for byte the same output (strings escaped as `encoding/json` does, including `<`, `>`, `&`, invalid UTF-8 and U+2028; floats and RFC 3339 times as it formats them). An event it cannot encode the way `encoding/json` would (an out-of-range year, a non-finite elapsed time) still goes through `encoding/json`. A cobra run spends about 17 ms less CPU, and an event takes about 190 ns instead of 1200 ns.

## pt-br

- O conversor `test2json` em processo escreve cada evento com um codificador escrito à mão no lugar do `encoding/json`, com a mesma saída byte a byte (strings escapadas como o `encoding/json` faz, inclusive `<`, `>`, `&`, UTF-8 inválido e U+2028; números de ponto flutuante e horários RFC 3339 formatados como ele formata). Um evento que ele não consegue codificar como o `encoding/json` faria (ano fora do intervalo, tempo decorrido não finito) continua passando pelo `encoding/json`. Uma execução do cobra gasta cerca de 17 ms a menos de CPU, e um evento leva cerca de 190 ns em vez de 1200 ns.
