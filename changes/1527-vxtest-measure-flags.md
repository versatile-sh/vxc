---
section: Fixed
---

## en

- vxtest runs benchmarks, fuzzing and profiles itself instead of handing them to `go test`: `-bench`, `-benchmem`, `-fuzz`, `-fuzztime`, `-fuzzminimizetime`, `-cpuprofile`, `-memprofile`, `-blockprofile`, `-mutexprofile`, their rate flags, `-trace` and `-outputdir`, after `--`, in `GOFLAGS` or in the go env file, with or without the `-test.` prefix. These flags select every package of the patterns. Benchmarks run one package at a time and stream their output. A profile keeps the binary as `<pkg>.test` and writes under `-outputdir`. Fuzzing writes its corpus to `testdata/fuzz` and `$GOCACHE/fuzz`. vxtest refuses what go test refuses, with the same message and exit code 1: `vxtest -since HEAD ./... -- -cpuprofile c.out` could exit 0 before. `-benchtime` alone is cached, as go caches it. Refs #1527, #1528, #376.

## pt-br

- O vxtest roda benchmarks, fuzzing e profiles ele mesmo em vez de passá-los ao `go test`: `-bench`, `-benchmem`, `-fuzz`, `-fuzztime`, `-fuzzminimizetime`, `-cpuprofile`, `-memprofile`, `-blockprofile`, `-mutexprofile`, as flags de taxa, `-trace` e `-outputdir`, depois de `--`, em `GOFLAGS` ou no arquivo de env do go, com ou sem o prefixo `-test.`. Essas flags selecionam todos os pacotes dos padrões. Benchmarks rodam um pacote por vez e mostram a saída conforme ela sai. Um profile mantém o binário como `<pkg>.test` e escreve sob `-outputdir`. O fuzzing grava o corpus em `testdata/fuzz` e `$GOCACHE/fuzz`. O vxtest recusa o que o go test recusa, com a mesma mensagem e código de saída 1: `vxtest -since HEAD ./... -- -cpuprofile c.out` podia sair com 0 antes. `-benchtime` sozinho entra no cache, como o go o guarda. Refs #1527, #1528, #376.
