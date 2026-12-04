---
section: Changed
---

## en

- `lostcancel` runs on vxc's own port (`lint/typed/native/lostcancel`, from golang.org/x/tools v0.53.0, BSD-3-Clause; see NOTICE) instead of the hosted analyzer. The reports, messages and positions are unchanged on the upstream test data and on the cobra, etcd, prometheus and hugo corpora with injected leaks. `-typed-off native:lostcancel` runs the hosted analyzer.

## pt-br

- `lostcancel` roda no port próprio do vxc em vez do analisador hospedado (`lint/typed/native/lostcancel`, de golang.org/x/tools v0.53.0, BSD-3-Clause; veja NOTICE): os relatórios, mensagens e posições são os mesmos nos dados de teste upstream e nos corpora cobra, etcd, prometheus e hugo com vazamentos injetados. `-typed-off native:lostcancel` roda o analisador hospedado.
