---
section: Fixed
---

## en

- `vxtest -cpus N` no longer sets `GOMAXPROCS` inside the test binaries; only `-threads` does, as `go test`, which never caps it. The cap reached the `go build` or `go test` a test starts, so a test that builds ran with one build action and one compiler thread: on a cold cache, cobra took about 18 s against about 9 s for `go test`. `-cpus` still limits how many test binaries run at once.

## pt-br

- O `vxtest -cpus N` deixa de definir `GOMAXPROCS` dentro dos binários de teste; só o `-threads` define, como o `go test`, que nunca limita. O limite chegava ao `go build` ou `go test` que um teste inicia, então um teste que compila rodava com uma ação de build e uma thread do compilador: com o cache frio, o cobra levava cerca de 18 s contra cerca de 9 s do `go test`. O `-cpus` continua limitando quantos binários de teste rodam ao mesmo tempo.
