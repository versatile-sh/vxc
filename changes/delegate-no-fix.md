---
section: Fixed
---

## en

- With `issues.fix: true`, the golangci-lint that `vxlint` delegates to no longer rewrites source files: the config copy it receives drops `issues.fix`, so the `issues.fix is not applied` note is true for the whole run. `issues.fix` no longer keeps `wsl_v5` or the vxfmt formatters on golangci-lint, and their findings are reported as golangci-lint reports them with `issues.fix: false`.

## pt-br

- Com `issues.fix: true`, o golangci-lint para o qual o `vxlint` delega não reescreve mais arquivos de código: a cópia da config que ele recebe remove `issues.fix`, então o aviso `issues.fix is not applied` vale para a execução inteira. `issues.fix` não mantém mais o `wsl_v5` nem os formatadores do vxfmt no golangci-lint, e os achados deles saem como o golangci-lint os mostra com `issues.fix: false`.
