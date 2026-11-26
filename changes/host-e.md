---
section: Added
---

## en

- vxlint hosts three more golangci-lint linters under their own names, with golangci-lint's default settings and all their settings keys: `gomoddirectives`, `gomodguard` and `gomodguard_v2`. Their findings sit at go.mod positions, and the typed engine salts the cache keys of the main modules' go.mod content when one of them runs. Settings decode loosely as golangci-lint does. The upstream modules are github.com/ldez/gomoddirectives v0.10.0 and github.com/ryancurrah/gomodguard v1.4.1 and its v2 (MIT), linked unmodified.

## pt-br

- O vxlint passa a hospedar mais três linters do golangci-lint sob os próprios nomes, com as configurações padrão do golangci-lint e todas as suas chaves de configuração: `gomoddirectives`, `gomodguard` e `gomodguard_v2`. Os achados ficam nas posições do go.mod, e o motor tipado inclui o conteúdo do go.mod dos módulos principais nas chaves de cache quando um deles roda. As configurações são lidas de forma frouxa, como o golangci-lint as lê. Os módulos de origem são github.com/ldez/gomoddirectives v0.10.0 e github.com/ryancurrah/gomodguard v1.4.1 e a v2 (MIT), linkados sem modificação.
