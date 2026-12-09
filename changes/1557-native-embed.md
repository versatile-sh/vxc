---
section: Added
---

## en

- `vxtest -build native` builds packages with `//go:embed` itself. Before, `nativePackage` sent every embed package to `go test -c`. Each pattern is resolved with kit/load's resolver, which follows go's rules: globs on a quoted package dir, `all:`, hidden and `_` names, VCS dirs, nested modules and go's file-name check. The resolver now also exposes its per-pattern map, `load.ResolveEmbedPatterns`. The compiler gets one embedcfg for the package with its tests and another for the external tests. A pattern go rejects still goes to `go test -c`, so go prints its own error. Under `-race`, files are selected with the `race` tag, as go does. Refs #1557, #1537.

## pt-br

- O `vxtest -build native` compila por conta própria pacotes com `//go:embed`. Antes, o `nativePackage` mandava todo pacote com embed para o `go test -c`. Cada padrão é resolvido pelo resolvedor do kit/load, que segue as regras do go: globs sobre o diretório do pacote escapado, `all:`, nomes ocultos e com `_`, diretórios de VCS, módulos aninhados e a checagem de nomes de arquivo do go. O resolvedor agora também expõe seu mapa por padrão, `load.ResolveEmbedPatterns`. O compilador recebe um embedcfg para o pacote com seus testes e outro para os testes externos. Um padrão que o go rejeita ainda vai para o `go test -c`, que imprime o próprio erro. Sob `-race`, os arquivos são escolhidos com a tag `race`, como no go. Refs #1557, #1537.
