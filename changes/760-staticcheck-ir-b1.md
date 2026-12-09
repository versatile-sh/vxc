---
section: Changed
---

## en

- Nine staticcheck checks that read the IR have vxc-owned analyzers on vxc's copy of staticcheck's IR (`lint/typed/native/ir`), off by default (`native.AwaitingFlip`) until the IR flip: SA1025, SA2003, SA4006, SA4008, SA4009, SA4010, SA4031, SA5005 and SA9007. The differential oracle finds no difference on upstream's test data, on fixtures for generics, closures, `//line` files, cgo, goyacc-generated files and callees from another package that never return, and, with and without the pre-filters, on the corpora cobra, etcd, prometheus, hugo and kubernetes, on the Go tree and on all of upstream's test data. Turned on (`Levers.NativeIR`) next to the hosted IR checks, a root package builds both IRs: on kubernetes the second IR build takes 17.6 s of CPU and the run allocates 24.2 GB instead of 20.2 GB (four cores, medians of three runs, not a published benchmark), which is why they wait for the flip; the nine checks themselves cost what the hosted ones cost.

## pt-br

- Nove checks do staticcheck que leem a IR ganham analisadores próprios do vxc, sobre a cópia da IR do staticcheck no vxc (`lint/typed/native/ir`), desligados por padrão (`native.AwaitingFlip`) até a virada da IR: SA1025, SA2003, SA4006, SA4008, SA4009, SA4010, SA4031, SA5005 e SA9007. O oráculo diferencial não encontra diferença nos dados de teste do upstream, em fixtures de genéricos, closures, arquivos com `//line`, cgo, arquivos gerados pelo goyacc e funções de outro pacote que nunca retornam, e, com e sem os pré-filtros, nos corpora cobra, etcd, prometheus, hugo e kubernetes, na árvore do Go e em todos os dados de teste do upstream. Ligados (`Levers.NativeIR`) ao lado dos checks de IR hospedados, um pacote raiz constrói as duas IRs: no kubernetes a segunda construção da IR leva 17.6 s de CPU e a execução aloca 24.2 GB em vez de 20.2 GB (quatro núcleos, medianas de três execuções, não é um benchmark publicado), e por isso eles esperam a virada; os nove checks em si custam o mesmo que os hospedados.
