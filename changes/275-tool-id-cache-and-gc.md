---
section: Changed
---

## en

- The `-V=full` identity of the compile and vet tools is cached under `$GOCACHE/vxtest/toolid`, keyed by the tool path, size, modification time and build environment, so a run no longer starts those probes. The `go list`, compile, vet and link children run with `GOGC=400` unless `GOGC` is set, which lowers their CPU. The cache directory trim never evicts an entry used within the last hour, and a vet fact that another process evicted between the lookup and the read is recomputed instead of reported as a vet failure. Part of #275.

## pt-br

- A identidade `-V=full` das ferramentas compile e vet fica em `$GOCACHE/vxtest/toolid`, com chave do caminho, tamanho, data de modificação e ambiente de build da ferramenta, então uma execução deixa de iniciar essas sondas. Os filhos `go list`, compile, vet e link rodam com `GOGC=400` quando `GOGC` não está definido, o que reduz a CPU deles. A limpeza do diretório de cache nunca remove uma entrada usada na última hora, e um fato de vet removido por outro processo entre a busca e a leitura é recalculado em vez de virar falha de vet. Part of #275.
