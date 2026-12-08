---
section: Changed
---

## en

- vxc, vxlint and vxfmt build for Windows: the typed engine's daemon start detaches the process only on unix. Windows is untested and not part of the releases or the Action. `mise run build:cross` compiles every module of go.work for windows/amd64, darwin/amd64 and darwin/arm64, and runs in the check gate.

## pt-br

- O vxc, o vxlint e o vxfmt compilam para Windows: a partida do daemon do motor tipado só desanexa o processo em unix. O Windows não é testado e não faz parte das versões nem da Action. `mise run build:cross` compila todos os módulos do go.work para windows/amd64, darwin/amd64 e darwin/arm64, e roda no gate de check.
