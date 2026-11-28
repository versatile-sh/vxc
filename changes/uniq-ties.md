---
section: Fixed
---

## en

- `uniq-by-line` keeps the finding golangci-lint emits first in three more ties: goconst keeps the smallest string, a staticcheck finding wins over its own related entries, and an unused `//nolint` directive report loses to every other finding on its line. Refs a separate change.

## pt-br

- O `uniq-by-line` mantém o achado que o golangci-lint emite primeiro em mais três empates: o goconst mantém a menor string, um achado do staticcheck vence as próprias entradas relacionadas, e o aviso de diretiva `//nolint` não usada perde para qualquer outro achado da mesma linha. Refs a separate change.
