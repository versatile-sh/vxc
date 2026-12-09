---
section: Changed
---

## en

- `tools/merge-check.sh --full` runs `mise run check:gate`, which is `mise run check` without the 10x floor; the floor stays the last step of `mise run check` and of `tools/release.sh publish`. Semgrep skips the analyzer fixtures under `lint/typed/native/testdata`, and the benchmark verdicts are regenerated for the current conformance scenario count.

## pt-br

- O `tools/merge-check.sh --full` roda o `mise run check:gate`, que é o `mise run check` sem o piso de 10x; o piso continua como último passo do `mise run check` e do `tools/release.sh publish`. O Semgrep ignora as fixtures dos analisadores em `lint/typed/native/testdata`, e os veredictos dos benchmarks são regenerados com a contagem atual de cenários de conformidade.
