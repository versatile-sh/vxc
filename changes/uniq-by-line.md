---
section: Fixed
---

## en

- `issues.uniq-by-line` keeps the finding of the rule golangci-lint 2.15.0 ranks first when two findings share a line, instead of the alphabetically first rule: errcheck, revive, unused, govet, ineffassign, staticcheck, then the other rules by name. The tie-break was measured on golangci-lint 2.15.0 black-box runs. Partly addresses a separate change.

## pt-br

- `issues.uniq-by-line` mantém o achado da regra que o golangci-lint 2.15.0 ranqueia primeiro quando dois achados caem na mesma linha, em vez da regra alfabeticamente primeira: errcheck, revive, unused, govet, ineffassign, staticcheck, depois as demais regras por nome. O desempate foi medido em execuções de caixa-preta do golangci-lint 2.15.0. Corrige parcialmente a separate change.
