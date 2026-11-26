---
section: Fixed
---

## en

- The native rules follow the `exclusions.generated` mode of a `.golangci.yml` (`lax`, `strict` or `disable`) as the hosted linters do. Before, every native rule skipped a file with the `// Code generated ... DO NOT EDIT.` marker whatever the mode, so `generated: disable` reported nothing in such a file where golangci-lint 2.15.0 reports `nonamedreturns` findings. The prometheus corpus now matches golangci-lint line for line (16479 findings each, with `generated: disable`); cobra and etcd still match. Conformance scenarios `vxlint/gen/generated-mode/*` cover each mode on a marked, a lax-only-marked and a plain file.

## pt-br

- As regras nativas seguem o modo `exclusions.generated` de um `.golangci.yml` (`lax`, `strict` ou `disable`), como os linters hospedados. Antes, toda regra nativa pulava um arquivo com o marcador `// Code generated ... DO NOT EDIT.` em qualquer modo, então `generated: disable` não reportava nada nesse arquivo, onde o golangci-lint 2.15.0 reporta achados de `nonamedreturns`. O corpus prometheus agora bate linha a linha com o golangci-lint (16479 achados cada, com `generated: disable`); cobra e etcd continuam batendo. Os cenários de conformidade `vxlint/gen/generated-mode/*` cobrem cada modo em um arquivo com marcador, um com marcador só do lax e um arquivo comum.
