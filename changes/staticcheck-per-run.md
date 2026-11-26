---
section: Fixed
---

## en

- Concurrent typed runs with different `linters.settings.staticcheck` no longer read each other's settings or race on the shared staticcheck config: each run carries its own staticcheck config and the process-wide value is gone.
- A golangci-lint config whose staticcheck block has only `checks`, or none, now ignores `staticcheck.conf` as golangci-lint 2.15.0 does: migration always writes an explicit staticcheck settings key for a config that runs staticcheck checks. Native vxc configs keep reading the file.

## pt-br

- Execuções tipadas concorrentes com `linters.settings.staticcheck` diferentes não leem mais as configurações umas das outras nem disputam a configuração compartilhada do staticcheck: cada execução carrega a sua e o valor global de processo foi removido.
- Uma config do golangci-lint cujo bloco de staticcheck tem só `checks`, ou nenhum, agora ignora o `staticcheck.conf`, como o golangci-lint 2.15.0 faz: a migração sempre escreve uma chave de configurações explícita do staticcheck para uma config que roda checks do staticcheck. Configs nativas do vxc continuam lendo o arquivo.
