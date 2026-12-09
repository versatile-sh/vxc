---
section: Changed
---

## en

- The site and the benchmark pages show the 2026-12-08 runs on 100 public Go repositories, vxlint at vxc `9ccb1ec9` against golangci-lint 2.15.0 on GitHub-hosted runners. Of the 67 repositories where both tools gave the same findings, vxlint used less wall and CPU time on 52 beyond the noise band, with empty caches (median 6.80x) and after a one-file edit (median 2.57x), and more on none; the other 15 ran on a toolchain with no noise band and are not judged. The unchanged rerun and peak memory are mixed, and the pages say so. The parity run of the same release has 90 identical and 10 known through the existing config, with none different and none failed. The data of both runs is committed in `docs/benchmarks/acceptance/2026-12-08/` and `accept/results/2026-12-08-gha/`.

## pt-br

- O site e as páginas de benchmark mostram as execuções de 2026-12-08 em 100 repositórios Go públicos: o vxlint no vxc `9ccb1ec9` contra o golangci-lint 2.15.0, em runners hospedados do GitHub. Dos 67 repositórios em que as duas ferramentas deram os mesmos achados, o vxlint gastou menos tempo de parede e de CPU em 52 além da faixa de ruído, com caches vazios (mediana de 6,80x) e depois de editar um arquivo (mediana de 2,57x), e mais em nenhum; os outros 15 rodaram num toolchain sem faixa de ruído e não são julgados. A nova execução sem mudança e o pico de memória são mistos, e as páginas dizem isso. A execução de paridade da mesma versão tem 90 idênticos e 10 conhecidos pela config existente, nenhum diferente e nenhum com falha. Os dados das duas execuções estão commitados em `docs/benchmarks/acceptance/2026-12-08/` e `accept/results/2026-12-08-gha/`.
