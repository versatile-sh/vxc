---
section: Changed
---

## en

- Five staticcheck checks that read facts computed from the IR of other packages are ported to vxc's own analyzers, on vxc's copy of staticcheck's IR, and stay on their hosted analyzers by default until the IR flip: SA4023, SA5012, SA4017, SA4018 and S1011, with the nilness, purity and even-length facts they read ported too. Each package exports its facts as one page, read only when a check asks about one of its functions or parameters. The differential oracle finds no difference in the diagnostics or in the facts, compared in both directions for every package and object, on upstream's test data, on fixtures with facts across packages, generics and closures, and on the corpora, the Go tree and all of upstream's test data. With these five checks native, a dependency builds only vxc's IR, with the bodies of the functions that cannot carry a fact skipped.

## pt-br

- Cinco checks do staticcheck que leem fatos calculados da IR de outros pacotes foram portados para analisadores próprios do vxc, sobre a cópia da IR do staticcheck no vxc, e continuam nos analisadores hospedados por padrão até a virada da IR: SA4023, SA5012, SA4017, SA4018 e S1011, com os fatos de nilness, pureza e comprimento par que eles leem também portados. Cada pacote exporta seus fatos como uma página, lida só quando um check pergunta sobre uma das suas funções ou parâmetros. O oráculo diferencial não encontra diferença nos diagnósticos nem nos fatos, comparados nos dois sentidos para cada pacote e objeto, nos dados de teste do upstream, em fixtures com fatos entre pacotes, genéricos e closures, e nos corpora, na árvore do Go e em todos os dados de teste do upstream. Com esses cinco checks nativos, uma dependência constrói só a IR do vxc, pulando os corpos das funções que não podem carregar um fato.
