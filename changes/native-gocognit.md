---
section: Changed
---

## en

- `gocognit` runs on vxc's own port (`lint/typed/native/gocognit`, from github.com/uudashr/gocognit v1.3.0, MIT; see NOTICE) instead of the hosted analyzer. The reports, messages and positions are unchanged. The port drops the diagnostics output that the hosted configuration never enables. `-typed-off native:gocognit` runs the hosted analyzer.

## pt-br

- `gocognit` roda no port próprio do vxc (`lint/typed/native/gocognit`, de github.com/uudashr/gocognit v1.3.0, MIT; veja NOTICE) em vez do analisador hospedado. Os relatórios, mensagens e posições são os mesmos. O port deixa de lado a saída de diagnósticos, que a configuração hospedada nunca ativa. `-typed-off native:gocognit` roda o analisador hospedado.
