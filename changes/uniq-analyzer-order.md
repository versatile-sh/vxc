---
section: Fixed
---

## en

- When two staticcheck or govet findings share a line, `uniq-by-line` keeps the one golangci-lint emits first (analyzer order SA, ST, S, QF), not the one that sorts first by name: `ST1023` now wins over `QF1011`. Refs a separate change.

## pt-br

- Quando dois achados do staticcheck ou do govet caem na mesma linha, o `uniq-by-line` mantém o que o golangci-lint emite primeiro (ordem de analisadores SA, ST, S, QF), e não o que vem primeiro pelo nome: `ST1023` agora vence `QF1011`. Refs a separate change.
