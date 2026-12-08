---
section: Fixed
---

## en

- When a `.golangci.yml` drives the run, `//nolint` names follow golangci-lint 2.15.0: a vxlint rule id such as `//nolint:no-init`, or any other name golangci-lint does not know, no longer suppresses the finding, is no longer reported as unused by nolintlint, and is listed in `level=warning msg="[runner/nolint_filter] Found unknown linters in //nolint directives: ..."` on standard error. Under `vxc.yml` or `.vxlint.yml` the vxlint rule ids keep working. Fixes a separate change.

## pt-br

- Quando um `.golangci.yml` conduz a execução, os nomes em `//nolint` seguem o golangci-lint 2.15.0: um id de regra do vxlint como `//nolint:no-init`, ou qualquer outro nome que o golangci-lint não conhece, não suprime mais o achado, não é mais apontado como sem uso pelo nolintlint e aparece em `level=warning msg="[runner/nolint_filter] Found unknown linters in //nolint directives: ..."` na saída de erro. Com `vxc.yml` ou `.vxlint.yml` os ids de regra do vxlint continuam valendo. Fixes a separate change.
