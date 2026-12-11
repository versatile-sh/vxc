---
section: Changed
---

## en

- The benchmark page `docs/benchmarks/index.html` is now generated and untracked: its test counts changed with every pull request that adds a Go test, so each merge made every other open pull request conflict and fail the docs check. `mise run report` builds it with the same content, and the docs check builds it and fails if it is tracked again or a tracked file embeds the counts. Refs #198.

## pt-br

- A página de benchmarks `docs/benchmarks/index.html` agora é gerada e não versionada: as contagens de testes mudavam a cada pull request que adiciona um teste Go, então cada merge gerava conflito em todos os outros pull requests abertos e quebrava a checagem de docs. `mise run report` a gera com o mesmo conteúdo, e a checagem de docs a gera e falha se ela voltar a ser versionada ou se um arquivo versionado embutir as contagens. Refs #198.
