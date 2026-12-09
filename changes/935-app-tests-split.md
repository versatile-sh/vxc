---
section: Changed
---

## en

- The slow hosted-linter tests of `lint/app` run in three sibling test packages (`hostedidentity`, `hostedsettings`, `hostedgoldens`), so their test binaries run at the same time instead of one after the other behind the typed host's request lock. Every test and golden is unchanged and the suite stays under half of the 30 minute test timeout on a loaded machine; `mise run test:wall` fails when one package goes over it.

## pt-br

- Os testes lentos de linters hospedados do `lint/app` rodam em três pacotes de teste irmãos (`hostedidentity`, `hostedsettings`, `hostedgoldens`), então os binários de teste rodam ao mesmo tempo em vez de um depois do outro atrás do bloqueio de requisição do host tipado. Todo teste e todo golden continua igual e a suíte fica abaixo de metade do timeout de 30 minutos numa máquina carregada; `mise run test:wall` falha quando um pacote passa disso.
