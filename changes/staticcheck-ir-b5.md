---
section: Changed
---

## en

- Seven of staticcheck's checks run as vxc code with the same findings. S1025 runs on `go/ast` and `go/types` alone and is native by default. ST1005, SA2002, SA4012, SA5007, SA6001 and SA9008 run on vxc's copy of staticcheck's IR and stay off by default, hosted as before, until the IR flip moves every IR check at once. `-typed-off native:<check>` runs any of them hosted.

## pt-br

- Sete checks do staticcheck rodam como código do vxc, com os mesmos achados. O S1025 roda só sobre `go/ast` e `go/types` e é nativo por padrão. ST1005, SA2002, SA4012, SA5007, SA6001 e SA9008 rodam sobre a cópia da IR do staticcheck no vxc e ficam desligados por padrão, hospedados como antes, até a virada da IR mover todos os checks de IR de uma vez. `-typed-off native:<check>` roda qualquer um deles hospedado.
