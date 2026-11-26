---
section: Changed
---

## en

- Start-up allocates less in vxfmt, vxlint, vxtest and vxc, with the same output: the package-level regular expressions and tables of vxc's own packages (13 regular expressions, the rule order of `lint/migrate`, its exclusion presets, `typedapi.Members` and `typedapi.Groups`, the vxfmt cache checksum table) are built on first use instead of at package init. Package-init heap with `GODEBUG=inittrace=1 <tool> -h`, bytes and allocations: vxfmt 227,976 to 174,832 B and 1,596 to 1,245, vxlint 213,784 to 166,232 B and 1,548 to 1,134, vxtest 202,864 to 169,400 B and 1,347 to 1,114, vxc 350,168 to 216,008 B and 2,510 to 1,512. Idle peak RSS does not move (10.3, 10.9, 11.3 and 13.5 MB, medians of 5 with THP off): about 90% of it is the pages of the binary and libc, and `net/http` alone sets a 5.6 MB floor, so the 3.6 MB target is not reachable while the tools link it. The init budget tests of vxfmt, vxlint and vxtest are tightened to the new numbers.

## pt-br

- O startup aloca menos em vxfmt, vxlint, vxtest e vxc, com a mesma saída: as expressões regulares e tabelas em nível de pacote dos pacotes próprios do vxc (13 expressões regulares, a ordem das regras de `lint/migrate`, seus conjuntos de exclusão, `typedapi.Members` e `typedapi.Groups`, a tabela de checksum do cache do vxfmt) passam a ser construídas no primeiro uso, e não na inicialização do pacote. Heap da inicialização do pacote com `GODEBUG=inittrace=1 <tool> -h`, em bytes e alocações: vxfmt de 227.976 para 174.832 B e de 1.596 para 1.245, vxlint de 213.784 para 166.232 B e de 1.548 para 1.134, vxtest de 202.864 para 169.400 B e de 1.347 para 1.114, vxc de 350.168 para 216.008 B e de 2.510 para 1.512. O pico de RSS ocioso não muda (10,3, 10,9, 11,3 e 13,5 MB, medianas de 5 com THP desligado): cerca de 90% dele são as páginas do binário e da libc, e só o `net/http` impõe um piso de 5,6 MB, então a meta de 3,6 MB não é alcançável enquanto as ferramentas o linkam. Os testes de orçamento de inicialização de vxfmt, vxlint e vxtest foram apertados para os novos números.
