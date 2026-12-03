---
section: Changed
---

## en

- `varnamelen` runs on vxc's own port instead of the hosted analyzer (`lint/typed/native/varnamelen`, from github.com/blizzy78/varnamelen v0.8.0, MIT; see NOTICE): the composite-literal keys, the parameters, results and type parameters of each function, and the type-switch assignments are looked up in sets built during one walk instead of by scanning every earlier node, and the name of each type is built once. Findings, messages and positions are the same: the differential oracle compares both on upstream's test data, on fixtures with the `varnamelen-options` settings and on five corpora (cobra, etcd, prometheus, hugo, kubernetes), and the sorted findings of both are identical on each corpus. On kubernetes, varnamelen alone: user-space instructions 383.9 G to 127.2 G (-66.9%), CPU 57.2 s to 29.8 s (-47.9%), peak RSS 1,448 to 1,315 MiB (-9.2%). `-typed-off native:varnamelen` runs the hosted analyzer.

## pt-br

- `varnamelen` roda no port próprio do vxc em vez do analisador hospedado (`lint/typed/native/varnamelen`, de github.com/blizzy78/varnamelen v0.8.0, MIT; veja NOTICE): as chaves de literais compostos, os parâmetros, resultados e parâmetros de tipo de cada função e as atribuições de type switch são procurados em conjuntos montados numa única passagem, em vez de varrer todos os nós anteriores, e o nome de cada tipo é montado uma vez. Achados, mensagens e posições são os mesmos: o oráculo diferencial compara os dois nos dados de teste do upstream, em fixtures com as configurações `varnamelen-options` e em cinco corpora (cobra, etcd, prometheus, hugo, kubernetes), e os achados ordenados dos dois são idênticos em cada corpus. No kubernetes, só o varnamelen: instruções do espaço do usuário de 383,9 G para 127,2 G (-66,9%), CPU de 57,2 s para 29,8 s (-47,9%), RSS de pico de 1.448 para 1.315 MiB (-9,2%). `-typed-off native:varnamelen` roda o analisador hospedado.
