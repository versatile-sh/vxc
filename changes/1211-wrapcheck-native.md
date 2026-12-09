---
section: Added
---

## en

- vxlint ports wrapcheck, the golangci-lint 2.15.0 linter that reports errors returned from other packages or interfaces without wrapping, as a native analyzer, because its module graph is denied. It reads `linters.settings.wrapcheck`: ignore-sigs, extra-ignore-sigs, ignore-sig-regexps, ignore-package-globs, ignore-interface-regexps and report-internal-errors. A regexp or glob that does not compile, or a value of another type, keeps wrapcheck on golangci-lint, which words the error.

## pt-br

- O vxlint porta o wrapcheck, o linter do golangci-lint 2.15.0 que aponta erros retornados de outros pacotes ou interfaces sem encapsulamento, como analisador nativo, porque o grafo de módulos dele é negado. Ele lê `linters.settings.wrapcheck`: ignore-sigs, extra-ignore-sigs, ignore-sig-regexps, ignore-package-globs, ignore-interface-regexps e report-internal-errors. Uma regexp ou glob que não compila, ou um valor de outro tipo, mantém o wrapcheck no golangci-lint, que redige o erro.
