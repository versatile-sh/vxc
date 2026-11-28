---
section: Changed
---

## en

- A cold typed run no longer compiles the whole dependency graph with `go list -export` when the typed engine found nothing wrong, which was most of the cold wall time on large repositories. Local packages with a bodyless func, assembly or a linkname-style directive are compiled alone to catch gc-only failures, and the full listing still compiles when a type error, a load error, a parse error or a degraded dependency (cgo fallback, unchecked package) needs the compiler's text. Fixes a separate change.

## pt-br

- Uma execução tipada a frio não compila mais o grafo de dependências inteiro com `go list -export` quando o motor tipado não achou nada de errado, o que era a maior parte do tempo a frio em repositórios grandes. Pacotes locais com função sem corpo, assembly ou diretiva de linkname são compilados à parte para pegar falhas só do gc, e a listagem completa ainda compila quando um erro de tipo, de carga, de parse ou uma dependência degradada (cgo sem arquivos, pacote não checado) precisa do texto do compilador. Fixes a separate change.
