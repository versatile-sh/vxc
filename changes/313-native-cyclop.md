---
section: Changed
---

## en

- `cyclop` runs on vxc's own port instead of the hosted analyzer (`lint/typed/native/cyclop`, from github.com/bkielbasa/cyclop v1.2.3, MIT; see NOTICE): the maximum complexity and the package average are closed over by each analyzer instead of set on package-level flags, and the walk keeps no test-function skip that golangci-lint never enables. Findings, messages and positions are the same: the differential oracle compares both on upstream's test data and on fixtures with the `cyclop-options` settings. `-typed-off native:cyclop` runs the hosted analyzer.

## pt-br

- `cyclop` roda no port próprio do vxc em vez do analisador hospedado (`lint/typed/native/cyclop`, de github.com/bkielbasa/cyclop v1.2.3, MIT; veja NOTICE): a complexidade máxima e a média do pacote ficam presas a cada analisador em vez de flags de nível de pacote, e a varredura não tem o pulo de funções de teste que o cyclop do golangci-lint nunca ativa. Achados, mensagens e posições são os mesmos: o oráculo diferencial compara os dois nos dados de teste do upstream e em fixtures com as configurações `cyclop-options`. `-typed-off native:cyclop` roda o analisador hospedado.
