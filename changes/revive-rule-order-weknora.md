---
section: Changed
---

## en

- `vxaccept` has a `rule` class for a revive finding of one side and a revive finding of the other on the same file and line as `exported` and `unused-parameter`, and `accept/known-differences.jsonl` lists it as known for `Tencent/WeKnora` (`lint/DIVERGENCES.md`, `revive-rule-order`): golangci-lint 2.15.0 keeps one revive rule per line in map order, and on the same sha it kept `unused-parameter` on 28 lines in one acceptance run and `exported` in another, where vxlint always keeps `exported`. A line that only one side reports, and any other linter, stay different. Fixes a separate change.

## pt-br

- O `vxaccept` ganha a classe `rule` para um achado de revive de um lado e um achado de revive do outro no mesmo arquivo e linha como `exported` e `unused-parameter`, e `accept/known-differences.jsonl` a lista como conhecida para `Tencent/WeKnora` (`lint/DIVERGENCES.md`, `revive-rule-order`): o golangci-lint 2.15.0 mantém uma regra do revive por linha na ordem do mapa, e no mesmo sha ele manteve `unused-parameter` em 28 linhas numa execução da aceitação e `exported` em outra, enquanto o vxlint sempre mantém `exported`. Uma linha que só um lado reporta e qualquer outro linter continuam diferentes. Fixes a separate change.
