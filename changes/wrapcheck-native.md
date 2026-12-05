---
section: Added
---

## en

- vxlint ports wrapcheck, the golangci-lint 2.15.0 linter that reports errors returned from other packages or interfaces without wrapping, as a native analyzer, because its module graph is denied. It reads `linters.settings.wrapcheck`: ignore-sigs, extra-ignore-sigs, ignore-sig-regexps, ignore-package-globs, ignore-interface-regexps and report-internal-errors. A regexp or glob that does not compile, or a value of another type, keeps wrapcheck on golangci-lint, which words the error.

## pt-br

- O vxlint porta o wrapcheck, o linter do golangci-lint 2.15.0 que aponta erros retornados de outros pacotes ou interfaces sem encapsulamento, como analisador nativo, porque o grafo de módulos dele é negado. Ele lê `linters.settings.wrapcheck`: ignore-sigs, extra-ignore-sigs, ignore-sig-regexps, ignore-package-globs, ignore-interface-regexps e report-internal-errors. Uma regexp ou glob que não compila, ou um valor de outro tipo, mantém o wrapcheck no golangci-lint, que redige o erro.

## known divergence

- A finding on a function of another package that returns a value inside a range-over-func loop, when golangci-lint reads that package from export data (another module, or a package with its own test files), prints its unnamed results as (#rv1 error) in golangci-lint 2.15.0 and as error in vxlint (wrapcheck-result-names, lint/DIVERGENCES.md). Locations and other messages are identical.

## divergência conhecida

- Um achado sobre uma função de outro pacote que retorna um valor dentro de um laço range-over-func, quando o golangci-lint lê esse pacote dos dados de exportação (outro módulo, ou um pacote com arquivos de teste próprios), mostra os resultados sem nome como (#rv1 error) no golangci-lint 2.15.0 e como error no vxlint (wrapcheck-result-names, lint/DIVERGENCES.md). As localizações e as outras mensagens são idênticas.
