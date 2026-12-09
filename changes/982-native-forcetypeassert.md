---
section: Changed
---

## en

- `forcetypeassert` runs on vxc's own port (`lint/typed/native/forcetypeassert`, from github.com/gostaticanalysis/forcetypeassert v0.2.0, MIT; see NOTICE) instead of the hosted analyzer. The reports, messages and positions are unchanged: the differential oracle compares both on upstream's test data. `-typed-off native:forcetypeassert` runs the hosted analyzer.

## pt-br

- `forcetypeassert` roda no port próprio do vxc (`lint/typed/native/forcetypeassert`, de github.com/gostaticanalysis/forcetypeassert v0.2.0, MIT; veja NOTICE) em vez do analisador hospedado. Os relatórios, mensagens e posições são os mesmos: o oráculo diferencial compara os dois nos dados de teste do upstream. `-typed-off native:forcetypeassert` roda o analisador hospedado.
