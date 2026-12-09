---
section: Changed
---

## en

- A test result is also keyed on the linked test binary's content ID, as `go test` keys it, so a code-neutral edit (one that relinks the same program) replays every result from the cache where it used to rerun every package that depends on the edited one. The files and environment variables a run read still invalidate it. Refs #1595.

## pt-br

- O resultado de um teste também é chaveado pelo content ID do binário de teste ligado, como o `go test` faz, então uma edição neutra para o código (que liga o mesmo programa) reaproveita todo resultado do cache, onde antes rodava de novo todo pacote que depende do editado. Os arquivos e as variáveis de ambiente que a execução leu ainda o invalidam. Refs #1595.
