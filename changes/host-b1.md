---
section: Added
---

## en

- vxlint hosts four more golangci-lint linters under their own names, with golangci-lint's default settings and all their settings keys: `decorder` (the declaration order, init-first and declaration-count checks stay off by default, as in golangci-lint), `dupword` (`keywords`, `ignore`, `comments-only` and `skip-raw-strings`), `ginkgolinter` (all 14 settings keys) and `inamedparam` (`skip-single-param`). Their upstream analyzers are the MIT-licensed modules gitlab.com/bosi/decorder v0.4.2, github.com/Abirdcfly/dupword v0.1.8, github.com/nunnatsa/ginkgolinter v0.24.0 and github.com/macabu/inamedparam v0.2.0, linked unmodified; the licence guard passes for them.

## pt-br

- O vxlint passa a hospedar quatro linters a mais do golangci-lint sob os próprios nomes, com as configurações padrão do golangci-lint e todas as suas chaves de configuração: `decorder` (as verificações de ordem de declaração, de `init` primeiro e de contagem de declarações ficam desligadas por padrão, como no golangci-lint), `dupword` (`keywords`, `ignore`, `comments-only` e `skip-raw-strings`), `ginkgolinter` (as 14 chaves de configuração) e `inamedparam` (`skip-single-param`). Os analisadores de origem são os módulos com licença MIT gitlab.com/bosi/decorder v0.4.2, github.com/Abirdcfly/dupword v0.1.8, github.com/nunnatsa/ginkgolinter v0.24.0 e github.com/macabu/inamedparam v0.2.0, linkados sem modificação; o guarda de licenças passa para eles.
