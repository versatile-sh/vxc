---
section: Changed
---

## en

- The binaries link no MPL-2.0 or GPL code, whichever way they are built or installed: revive's `github.com/hashicorp/go-version` dependency (MPL-2.0) is replaced by vxc's own code in `lint/host/revive/internal/goversion`, written from the module's public API and black-box behaviour only, with the same results for every version string revive passes (the 2,500-row recorded table of its `testdata` and 400,000 random strings agree). To reach it without a `replace`, the revive v1.17.1 packages vxlint hosts (MIT) are now part of vxc: `tools/vendor-revive.sh` generates them into `lint/host/revive/internal/revive` with only their imports rewritten, and `github.com/mgechev/revive` is no longer a dependency. The licence guard `lint/host/licence_test.go` resolves every main package of the workspace modules as a dependent build does, without go.work and without the modules' `replace` directives, and fails when a linked module is on the copyleft deny list or names an MPL or GPL licence. Findings are unchanged.

## pt-br

- Os binários não linkam código MPL-2.0 nem GPL, qualquer que seja a forma como são construídos ou instalados: a dependência `github.com/hashicorp/go-version` do revive (MPL-2.0) é substituída pelo código próprio do vxc em `lint/host/revive/internal/goversion`, escrito só a partir da API pública do módulo e do comportamento de caixa-preta, com os mesmos resultados para toda string de versão que o revive passa (a tabela gravada de 2.500 linhas dos `testdata` dele e 400.000 strings aleatórias concordam). Para chegar a ela sem um `replace`, os pacotes do revive v1.17.1 que o vxlint hospeda (MIT) agora fazem parte do vxc: `tools/vendor-revive.sh` os gera em `lint/host/revive/internal/revive` só com os imports reescritos, e `github.com/mgechev/revive` não é mais dependência. A guarda de licença `lint/host/licence_test.go` resolve todo pacote main dos módulos do workspace como um build dependente faz, sem go.work e sem as diretivas `replace` dos módulos, e falha quando um módulo linkado está na lista de negação de copyleft ou declara licença MPL ou GPL. Os achados não mudam.
