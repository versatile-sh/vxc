---
section: Fixed
---

## en

- The config-key guard (`TestEveryConfigKeyIsReadOrFailsLoudly`) sets `require-explanation` beside `nolintlint.allow-no-explanation` when it probes the key, so the nolintlint option read since a separate change is classified as read and its `ignored.tsv` entries are dropped; every `linters.settings` key of a hosted linter (errcheck, misspell, unused, unparam, unconvert, nakedret, govet per-pass, staticcheck, ineffassign) was compared with golangci-lint 2.15.0 on a fixture and gives the same findings. Part of a separate change.

## pt-br

- O guarda de chaves de config (`TestEveryConfigKeyIsReadOrFailsLoudly`) define `require-explanation` ao lado de `nolintlint.allow-no-explanation` ao sondar a chave, então a opção do nolintlint lida desde a separate change é classificada como lida e suas entradas em `ignored.tsv` saem; toda chave `linters.settings` de um linter hospedado (errcheck, misspell, unused, unparam, unconvert, nakedret, govet por passe, staticcheck, ineffassign) foi comparada com o golangci-lint 2.15.0 em um fixture e dá os mesmos achados. Part of a separate change.
