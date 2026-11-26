---
section: Changed
---

## en

- `vxlint` no longer builds zxcvbn-go's frequency lists, keyboard graphs and matchers at start-up: gosec's G101 rule uses a vendored copy (`lint/host/internal/upstream/ccojocar/zxcvbn-go`, MIT; see NOTICE) with `tools/zxcvbn-lazy-init.patch`, which builds them on the first entropy check. Start-up init work of the test binary falls from 109,242 allocations and 25.9 MB to 22,140 allocations and 7.1 MB; findings are unchanged. Refs a separate change.

## pt-br

- O `vxlint` não monta mais as listas de frequência, os grafos de teclado e os casadores do zxcvbn-go na inicialização: a regra G101 do gosec usa uma cópia vendorizada (`lint/host/internal/upstream/ccojocar/zxcvbn-go`, MIT; ver NOTICE) com `tools/zxcvbn-lazy-init.patch`, que os monta na primeira verificação de entropia. O trabalho de init do binário de teste cai de 109.242 alocações e 25,9 MB para 22.140 alocações e 7,1 MB; os achados não mudam. Refs a separate change.
