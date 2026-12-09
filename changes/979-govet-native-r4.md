---
section: Changed
---

## en

- Five more `govet` passes run on vxc's own ports instead of the hosted analyzers: `asmdecl`, `buildtag`, `cgocall`, `directive` and `framepointer` (`lint/typed/native/<pass>`, from golang.org/x/tools v0.53.0, BSD 3-Clause; see NOTICE). Findings, messages and positions are the same: the differential oracle compares both on the upstream test data of each pass, `asmdecl` on each architecture its upstream test covers, and finds no difference. `-typed-off native:<pass>` runs the hosted analyzer.
- The typed engine passes each package's non-Go source files (assembly, C, C++, headers, `.syso`) to every analyzer as `Pass.OtherFiles`, as go/packages lists them and golangci-lint 2.15.0 passes them, and drops a finding in a file other than a `.go` file or `go.mod`, as golangci-lint does: `asmdecl` and `framepointer` now check the assembly, and what they report there stays out of the output, as with golangci-lint. The files are part of the typed cache key; the cache schema is `vxlint-typed-9`.

## pt-br

- Mais cinco passos do `govet` rodam em ports próprios do vxc em vez dos analisadores hospedados: `asmdecl`, `buildtag`, `cgocall`, `directive` e `framepointer` (`lint/typed/native/<passo>`, do golang.org/x/tools v0.53.0, BSD 3-Clause; veja NOTICE). Achados, mensagens e posições são os mesmos: o oráculo diferencial compara os dois nos dados de teste do upstream de cada passo, o `asmdecl` em cada arquitetura que o teste do upstream cobre, e não encontra diferença. `-typed-off native:<passo>` roda o analisador hospedado.
- O motor tipado passa os arquivos de código que não são Go de cada pacote (assembly, C, C++, headers, `.syso`) a todo analisador como `Pass.OtherFiles`, como o go/packages os lista e o golangci-lint 2.15.0 os passa, e descarta um achado num arquivo que não seja `.go` nem `go.mod`, como o golangci-lint faz: `asmdecl` e `framepointer` agora verificam o assembly, e o que reportam ali fica fora da saída, como no golangci-lint. Os arquivos fazem parte da chave do cache tipado; o schema do cache é `vxlint-typed-9`.
