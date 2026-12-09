---
section: Added
---

## en

- `tools/port-linter <name>` writes the mechanical part of the port of a hosted linter: the upstream package under `lint/typed/native/<name>` with its comments stripped and its imports on the copies vxc owns, the licence, the upstream tests and test data, the registration with the settings code of the hosted adapter, the oracle fixtures from the `// want` notes of upstream, the recordings, NOTICE, the coverage inventory and the change fragment. It then runs the differential oracle and the gates of a port and lists what is left for a person; `-variant name=pkg,pkg={json}` names the settings a group of upstream test packages needs.

## pt-br

- `tools/port-linter <nome>` escreve a parte mecânica do port de um linter hospedado: o pacote upstream em `lint/typed/native/<nome>` sem comentários e com os imports nas cópias do vxc, a licença, os testes e dados de teste do upstream, o registro com o código de configurações do adaptador hospedado, os fixtures do oráculo a partir das notas `// want` do upstream, as gravações, o NOTICE, o inventário de cobertura e o fragmento de mudança. Depois roda o oráculo diferencial e os gates de um port e lista o que fica para uma pessoa; `-variant nome=pkg,pkg={json}` diz as configurações que um grupo de pacotes de teste do upstream precisa.
