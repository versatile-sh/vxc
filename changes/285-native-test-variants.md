---
section: Added
---

## en

- A package whose test imports a dependency that itself imports the package under test (a dependency go recompiles as `dep [p.test]`) now builds natively under `-cover`, `-coverpkg` and `-fuzz`: vxtest compiles each such dependency in dependency order against the test-augmented package, with the cover tool when `-coverpkg` selects it, instead of handing the package to `go test -c` after the whole native build. A dependency with cgo, `embed`, C files or a remapped import still runs under `go test -c`.

## pt-br

- Um pacote cujo teste importa uma dependência que por sua vez importa o pacote testado (uma dependência que o go recompila como `dep [p.test]`) agora é montado nativamente com `-cover`, `-coverpkg` e `-fuzz`: o vxtest compila cada dependência assim, em ordem de dependência, contra o pacote aumentado pelo teste, com a ferramenta de cobertura quando o `-coverpkg` a seleciona, em vez de entregar o pacote ao `go test -c` depois de toda a montagem nativa. Uma dependência com cgo, `embed`, arquivos C ou import remapeado continua rodando sob o `go test -c`.
