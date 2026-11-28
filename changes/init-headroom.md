---
section: Changed
---

## en

- `vxlint` does less work at start-up: gosec's G101 rule compiles its 34 secret patterns on the first check instead of at init (`tools/gosec-lazy-secret-patterns.patch` on the vendored gosec; see NOTICE and `lint/DIVERGENCES.md`), and the appends, assign, atomic, defers, ifaceassert, nilfunc, reflectvaluecompare, sigchanyzer, slog, stdmethods, stringintconv, testinggoroutine, timeformat and unmarshal ports carry their Doc as a constant instead of parsing doc.go at init. Init work of the test binary falls from about 29,970 to about 26,790 allocations and from 8.2 MB to 7.8 MB; findings, messages and Doc text are unchanged. Refs a separate change.

## pt-br

- O `vxlint` faz menos trabalho na inicialização: a regra G101 do gosec compila seus 34 padrões de segredo na primeira verificação em vez de no init (`tools/gosec-lazy-secret-patterns.patch` sobre o gosec vendorizado; ver NOTICE e `lint/DIVERGENCES.md`), e os ports appends, assign, atomic, defers, ifaceassert, nilfunc, reflectvaluecompare, sigchanyzer, slog, stdmethods, stringintconv, testinggoroutine, timeformat e unmarshal trazem o Doc como constante em vez de analisar o doc.go no init. O trabalho de init do binário de teste cai de cerca de 29.970 para cerca de 26.790 alocações e de 8,2 MB para 7,8 MB; achados, mensagens e o texto do Doc não mudam. Refs a separate change.
