---
section: Added
---

## en

- vxtest `-trace-spans file` (or `VXTEST_TRACE`) appends a span trace of the run as JSON lines, in the record shape of vtc's trace: a span for every phase (startup, git, go env, load, select, cache lookup and write, every `go test -c` batch, kept binaries, every test binary, event decode, report, remote cache I/O) and a record for every child process, with wall, CPU and peak memory, and three summary lines on stderr at the end. Off by default, with no file and no allocation on the hot path; the variable is removed from the environment of every command vxtest runs. A program that runs vxtest in process passes its own trace through the Go API and gets vxtest's records under its span.

## pt-br

- `-trace-spans file` do vxtest (ou `VXTEST_TRACE`) acrescenta um trace de spans da execução em linhas JSON, no formato de registro do trace do vtc: um span para cada fase (startup, git, go env, load, select, consulta e escrita no cache, cada lote de `go test -c`, binários guardados, cada binário de teste, decodificação dos eventos, relatório, E/S do cache remoto) e um registro para cada processo filho, com wall, CPU e pico de memória, e três linhas de resumo no stderr ao final. Desligado por padrão, sem arquivo e sem alocação no caminho quente; a variável é removida do ambiente de todo comando que o vxtest roda. Um programa que roda o vxtest no mesmo processo passa o próprio trace pela API Go e recebe os registros do vxtest sob o seu span.
