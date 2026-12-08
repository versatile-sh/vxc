---
section: Fixed
---

## en

- A `dupl`, `gosec` or `revive` finding that spans several lines prints every source line of its range and no caret in golangci-lint's text output, as golangci-lint 2.15.0 does, where it printed the first line and a caret (`revive` `indent-error-flow` on aws-vault). The json report carries its `LineRange` and every line in `SourceLines`, junit-xml every line in `Details`, and the json offset of a `gosec` finding or one without a column is 0, as in golangci-lint. Typed cache entries written by an older vxc are not reused. Refs a separate change.

## pt-br

- Um achado de `dupl`, `gosec` ou `revive` que ocupa várias linhas imprime todas as linhas de código do seu intervalo e nenhum acento circunflexo na saída de texto do golangci-lint, como o golangci-lint 2.15.0 faz, em vez da primeira linha e um acento circunflexo (`revive` `indent-error-flow` no aws-vault). O relatório json traz o seu `LineRange` e todas as linhas em `SourceLines`, o junit-xml todas as linhas em `Details`, e o offset json de um achado do `gosec` ou sem coluna é 0, como no golangci-lint. Entradas do cache tipado escritas por um vxc anterior não são reaproveitadas. Refs a separate change.
