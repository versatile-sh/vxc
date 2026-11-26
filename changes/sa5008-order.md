---
section: Changed
---

## en

- SA5008 reports the findings of one struct tag in tag order, then option order, instead of Go map order, so the finding `uniq-by-line` keeps is the first one golangci-lint 2.15.0 emits and no longer changes between runs (a separate change; the test runs the analyzer 50 times).

## pt-br

- SA5008 reporta os achados de uma tag de struct na ordem das tags e, depois, na ordem das opções, em vez da ordem de mapa do Go; assim, o achado que `uniq-by-line` mantém é o primeiro que o golangci-lint 2.15.0 emite e não muda mais entre execuções (a separate change; o teste roda o analisador 50 vezes).
