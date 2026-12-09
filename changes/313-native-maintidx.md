---
section: Changed
---

## en

- `maintidx` runs on vxc's own port instead of the hosted analyzer (`lint/typed/native/maintidx`, from github.com/yagipy/maintidx v1.0.0, MIT; see NOTICE): the under setting is read from each run's settings instead of a package-level flag, and the debug printer the upstream module keeps is dropped. Findings, messages and positions are the same: the differential oracle compares both on the fixtures and on fixtures with the `maintidx-options` settings. `-typed-off native:maintidx` runs the hosted analyzer.

## pt-br

- `maintidx` roda no port próprio do vxc em vez do analisador hospedado (`lint/typed/native/maintidx`, de github.com/yagipy/maintidx v1.0.0, MIT; veja NOTICE): o limite `under` é lido das configurações de cada execução em vez de uma flag de nível de pacote, e o impressor de depuração que o módulo upstream mantém é removido. Achados, mensagens e posições são os mesmos: o oráculo diferencial compara os dois nos fixtures e em fixtures com as configurações `maintidx-options`. `-typed-off native:maintidx` roda o analisador hospedado.
