---
section: Changed
---

## en

- `exhaustive` runs on vxc's own port (`lint/typed/native/exhaustive`, from github.com/nishanths/exhaustive v0.15.0, BSD-3-Clause; see NOTICE) instead of the hosted analyzer. The reports, messages and positions are unchanged for every flag set of the upstream test that the hosted configuration can express. The global flags of the upstream analyzer are now a settings struct per analyzer, so the port keeps no global state. `-typed-off native:exhaustive` runs the hosted analyzer.

## pt-br

- `exhaustive` roda no port próprio do vxc em vez do analisador hospedado (`lint/typed/native/exhaustive`, de github.com/nishanths/exhaustive v0.15.0, BSD-3-Clause; veja NOTICE): os relatórios, mensagens e posições são os mesmos para cada conjunto de opções do teste upstream que a configuração hospedada consegue expressar. As flags globais do analisador upstream viraram uma struct de configurações por analisador, então o port não guarda estado global. `-typed-off native:exhaustive` roda o analisador hospedado.
