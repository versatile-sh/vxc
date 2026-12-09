---
section: Changed
---

## en

- staticcheck's IR checks now run as vxc code by default, on vxc's copy of staticcheck's IR, with the same findings: SA1015, SA1023, SA4005, SA5000 and SA5010 are ported, and every check that read staticcheck's IR (the call checks, the flow checks, the fact checks and the rest) leaves the hosted analyzers at once, so a default run no longer builds staticcheck's own IR. On kubernetes, `-typed staticcheck` uses 4% less CPU (59.1 s against 61.5 s, median of three runs on four cores) with the same findings, and its peak memory stays within run-to-run noise (1111 MiB against 1073 MiB). `-typed-off native` (or `-typed-off native:<check>`) still runs them hosted.

## pt-br

- As verificações de IR do staticcheck agora rodam como código do vxc por padrão, sobre a cópia da IR do staticcheck no vxc, com os mesmos achados: SA1015, SA1023, SA4005, SA5000 e SA5010 foram portadas, e toda verificação que lia a IR do staticcheck (as de chamada, as de fluxo, as de fatos e as demais) deixa os analisadores hospedados de uma vez, então uma execução padrão não constrói mais a IR do próprio staticcheck. No kubernetes, `-typed staticcheck` usa 4% menos CPU (59,1 s contra 61,5 s, mediana de três execuções em quatro núcleos) com os mesmos achados, e seu pico de memória fica dentro do ruído entre execuções (1111 MiB contra 1073 MiB). `-typed-off native` (ou `-typed-off native:<check>`) ainda as roda hospedadas.
