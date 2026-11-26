---
section: Changed
---

## en

- Six more staticcheck checks that read nothing from the IR run on vxc's own analyzers (`lint/typed/native`): SA9003 (empty branch), ST1006 (receiver names), ST1008 (error result position), ST1016 (consistent receiver names), and S1029 and SA6003 (range over `[]rune(s)`, one shared rule). The differential oracle finds no difference on upstream's test data, on the fixtures of each check and on the corpora cobra, etcd, prometheus, hugo and kubernetes, and on the Go tree; for S1029 and SA6003 the corpora have no matching range, so their parity rests on the upstream fixtures. The CPU of these checks is not measured in this batch.

## pt-br

- Mais seis checks do staticcheck que não leem nada da IR rodam nos analisadores próprios do vxc (`lint/typed/native`): SA9003 (ramo vazio), ST1006 (nomes de receptor), ST1008 (posição do erro no resultado), ST1016 (nomes de receptor consistentes), e S1029 e SA6003 (range sobre `[]rune(s)`, uma regra compartilhada). O oráculo diferencial não encontra diferença nos dados de teste do upstream, nos fixtures de cada check e nos corpora cobra, etcd, prometheus, hugo e kubernetes, e na árvore do Go; para S1029 e SA6003 os corpora não têm range correspondente, então a paridade delas se apoia nos fixtures do upstream. O CPU desses checks não é medido neste lote.
