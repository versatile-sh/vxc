---
section: Fixed
---

## en

- vxlint exits 5 when there is no Go file to lint, as golangci-lint 2.15.0 does, instead of 2, also when every Go file is excluded by build constraints and only typed linters run. With a golangci-lint config, or none, standard error carries golangci-lint's line, `level=error msg="Running error: context loading failed: no go files to analyze: ..."`.
- A load error that go list reports with no position (two package names in one directory, a malformed //go:build line) is now golangci-lint's `typecheck` finding at line 1 of the package's first Go file, exit 1, instead of a logged `typechecking error` with exit 7. A package with no Go file to place it on still logs the error and exits 7, as golangci-lint does.

## pt-br

- O vxlint sai com 5 quando não há arquivo Go para analisar, como o golangci-lint 2.15.0, em vez de 2, também quando todo arquivo Go é excluído por restrições de build e só rodam linters tipados. Com uma configuração do golangci-lint, ou sem nenhuma, o stderr traz a linha do golangci-lint, `level=error msg="Running error: context loading failed: no go files to analyze: ..."`.
- Um erro de carga que o go list informa sem posição (dois nomes de pacote num diretório, uma linha //go:build malformada) agora é o achado `typecheck` do golangci-lint na linha 1 do primeiro arquivo Go do pacote, saída 1, em vez de um `typechecking error` no log com saída 7. Um pacote sem arquivo Go onde colocá-lo continua registrando o erro e saindo com 7, como o golangci-lint.
