import type { Metric, NotTimed, ParityPath, Phase, Verdict } from './acceptance-model';
import type { Lang } from './i18n';
import { fixed } from './format';
import type { Direction } from './sort';

/** What the repository tables compare. */
export type ViewKey = Phase | 'mem';

/** The columns the board explains. */
export type TipKey = 'repo' | 'goFiles' | 'peerCold' | 'oursCold' | ViewKey;

type Copy = {
  caption: string;
  phase: Record<Phase, { name: string; what: string }>;
  metric: Record<Metric, string>;
  verdict: Record<Metric, Record<Verdict, string>>;
  median: string;
  range: string;
  beyond: string;
  repos: string;
  tip: Record<TipKey, (waves: string, band: string | null) => string>;
  repo: string;
  goFiles: string;
  view: string;
  views: Record<ViewKey, string>;
  ratio: string;
  memRatio: string;
  meaning: string;
  sorted: (column: string, dir: Direction) => string;
  unjudged: (newer: string, band: string) => string;
  bands: string;
  noJudgments: string;
  legend: string;
  notTimed: (n: string, total: string) => string;
  notTimedWhy: string;
  reason: Record<NotTimed['reason'], string>;
  facts: { run: string; data: string; runner: (vcpus: string, cpus: string) => string; runs: (n: string) => string; method: string; commit: string };
  parity: { caption: string; path: Record<ParityPath['path'], { name: string; what: string }>; identical: string; known: string; different: string; failed: string; data: string; count: (n: string, excluded: string) => string; again: string };
};

/** The words of the 100-repository board. */
export const copy: Record<Lang, Copy> = {
  en: {
    caption: 'golangci-lint over vxlint, median of the comparable repositories; above 1× vxlint used less',
    phase: {
      cold: { name: 'Empty caches', what: 'a fresh CI runner' },
      edit: { name: 'After a one-file edit', what: 'the next run, caches warm' },
      noop: { name: 'Unchanged rerun', what: 'everything from cache' },
    },
    metric: { wall: 'Wall time', cpu: 'CPU time', mem: 'Peak memory' },
    verdict: {
      wall: { faster: 'faster', tie: 'within noise', slower: 'slower', unassessed: 'not judged' },
      cpu: { faster: 'less CPU', tie: 'within noise', slower: 'more CPU', unassessed: 'not judged' },
      mem: { faster: 'less memory', tie: 'within noise', slower: 'more memory', unassessed: 'not judged' },
    },
    median: 'median',
    range: 'lowest to highest',
    beyond: 'beyond noise',
    repos: 'Every comparable repository, largest first',
    tip: {
      repo: () => 'The public repository, at the commit that was measured. Its name opens it on GitHub.',
      goFiles: () => 'Go files in the repository at that commit.',
      peerCold: (waves) => `golangci-lint on a fresh runner with empty caches: wall time in seconds, ${waves === '1' ? 'one run' : `median of ${waves} runs of the same job`}.`,
      oursCold: (waves) => `vxlint in the same job, on the same runner, with empty caches: wall time in seconds, ${waves === '1' ? 'one run' : `median of ${waves} runs`}.`,
      cold: (_, band) => band === null ? `How many times faster vxlint was than golangci-lint with empty caches (wall time). No noise band was available for this comparison.` : `How many times faster vxlint was than golangci-lint with empty caches (wall time). Judged against a ${band} noise band.`,
      edit: (_, band) => band === null ? `The same ratio after a one-file edit, with caches warm. No noise band was available for this comparison.` : `The same ratio after a one-file edit, with caches warm. Judged against a ${band} noise band.`,
      noop: (_, band) => band === null ? `The same ratio on an unchanged rerun, everything from cache. No noise band was available for this comparison.` : `The same ratio on an unchanged rerun, everything from cache. Judged against a ${band} noise band.`,
      mem: (_, band) => band === null ? `Peak memory of golangci-lint over vxlint with empty caches. No noise band was available for this comparison.` : `Peak memory of golangci-lint over vxlint with empty caches. Judged against a ${band} noise band.`,
    },
    repo: 'Repository',
    goFiles: 'Go files',
    view: 'What is compared',
    views: { cold: 'Cold', edit: 'After edit', noop: 'Rerun', mem: 'Memory' },
    ratio: 'Times faster',
    memRatio: 'Times less memory',
    meaning: 'What the columns mean',
    sorted: (column, dir) => `Sorted by ${column}, ${dir === 'asc' ? 'ascending' : 'descending'}`,
    unjudged: (newer, band) => `Not judged: the repositories that ran on Go ${newer}, because the run measured its noise band (the same tool twice in one job) only on Go ${band}. Their ratios are in the table as measured.`,
    noJudgments: 'No Go version was assessed against a noise band. The table shows the measured ratios.',
    bands: 'Noise band, wall / CPU / memory',
    legend: 'In the table, the word under a ratio says whether vxlint is ahead or behind beyond the noise band, or inside it. A ratio with no word was not judged.',
    notTimed: (n, total) => `${n} of ${total} repositories carry no ratio`,
    notTimedWhy: 'The two tools did not do the same work there, or were not timed.',
    reason: {
      typecheck: 'golangci-lint reported a type-check error on the runner',
      'v1-config': 'a version 1 config: the benchmark times one only after a separate same-work check of its migration, which these do not have',
      'tool-failed': 'golangci-lint itself fails on the tree, and so does vxc',
      diagnostics: 'the two tools report different diagnostics',
      known: 'the findings match only through a documented difference',
      missing: 'no run recorded',
    },
    facts: {
      run: 'CI run',
      data: 'every number of the run',
      runner: (vcpus, cpus) => `GitHub-hosted runners, ${vcpus} vCPU on ${cpus} CPU models, both tools in the same job`,
      runs: (n) => (n === '1' ? '1 run per side, both in the same job' : `${n} runs per side, median of the same-job ratios`),
      method: 'How it is measured',
      commit: 'vxc',
    },
    parity: {
      caption: 'Same findings first: the parity run of the same release, before any timing',
      path: {
        'vxc-readthrough': { name: 'vxlint', what: "reading the repository's .golangci.yml" },
        'vxc-migrate': { name: 'vxc migrate, vxlint, vxfmt', what: 'after moving the config to vxc.yml; findings and formatted files' },
      },
      identical: 'identical',
      known: 'documented difference',
      different: 'different',
      failed: 'failed',
      data: 'parity data',
      count: (n, excluded) => `${n} repositories, ${excluded} more left out and listed with the reason`,
      again: 'Run one again',
    },
  },
  'pt-br': {
    caption: 'golangci-lint sobre vxlint, mediana dos repositórios comparáveis; acima de 1× o vxlint gastou menos',
    phase: {
      cold: { name: 'Caches vazios', what: 'um runner de CI novo' },
      edit: { name: 'Depois de editar um arquivo', what: 'a execução seguinte, caches quentes' },
      noop: { name: 'Nova execução sem mudança', what: 'tudo do cache' },
    },
    metric: { wall: 'Tempo de parede', cpu: 'Tempo de CPU', mem: 'Pico de memória' },
    verdict: {
      wall: { faster: 'mais rápido', tie: 'dentro do ruído', slower: 'mais lento', unassessed: 'não avaliado' },
      cpu: { faster: 'menos CPU', tie: 'dentro do ruído', slower: 'mais CPU', unassessed: 'não avaliado' },
      mem: { faster: 'menos memória', tie: 'dentro do ruído', slower: 'mais memória', unassessed: 'não avaliado' },
    },
    median: 'mediana',
    range: 'do menor ao maior',
    beyond: 'além do ruído',
    repos: 'Todos os repositórios comparáveis, o maior primeiro',
    tip: {
      repo: () => 'O repositório público, no commit que foi medido. O nome abre o repositório no GitHub.',
      goFiles: () => 'Arquivos Go do repositório nesse commit.',
      peerCold: (waves) => `golangci-lint num runner novo com caches vazios: tempo de parede em segundos, ${waves === '1' ? 'uma execução' : `mediana de ${waves} execuções do mesmo job`}.`,
      oursCold: (waves) => `vxlint no mesmo job, no mesmo runner, com caches vazios: tempo de parede em segundos, ${waves === '1' ? 'uma execução' : `mediana de ${waves} execuções`}.`,
      cold: (_, band) => band === null ? `Quantas vezes o vxlint foi mais rápido que o golangci-lint com caches vazios (tempo de parede). Não havia faixa de ruído disponível para esta comparação.` : `Quantas vezes o vxlint foi mais rápido que o golangci-lint com caches vazios (tempo de parede). Avaliado com uma faixa de ruído de ${band}.`,
      edit: (_, band) => band === null ? `A mesma razão depois de editar um arquivo, com caches quentes. Não havia faixa de ruído disponível para esta comparação.` : `A mesma razão depois de editar um arquivo, com caches quentes. Avaliado com uma faixa de ruído de ${band}.`,
      noop: (_, band) => band === null ? `A mesma razão numa nova execução sem mudança, tudo do cache. Não havia faixa de ruído disponível para esta comparação.` : `A mesma razão numa nova execução sem mudança, tudo do cache. Avaliado com uma faixa de ruído de ${band}.`,
      mem: (_, band) => band === null ? `Pico de memória do golangci-lint sobre o do vxlint com caches vazios. Não havia faixa de ruído disponível para esta comparação.` : `Pico de memória do golangci-lint sobre o do vxlint com caches vazios. Avaliado com uma faixa de ruído de ${band}.`,
    },
    repo: 'Repositório',
    goFiles: 'Arquivos Go',
    view: 'O que é comparado',
    views: { cold: 'A frio', edit: 'Após editar', noop: 'Repetida', mem: 'Memória' },
    ratio: 'Vezes mais rápido',
    memRatio: 'Vezes menos memória',
    meaning: 'O que as colunas mostram',
    sorted: (column, dir) => `Ordenado por ${column}, ${dir === 'asc' ? 'crescente' : 'decrescente'}`,
    unjudged: (newer, band) => `Não avaliado: os repositórios que rodaram no Go ${newer}, porque a execução mediu a faixa de ruído (a mesma ferramenta duas vezes no mesmo job) só no Go ${band}. As razões deles estão na tabela como foram medidas.`,
    noJudgments: 'Nenhuma versão do Go foi avaliada com base em uma faixa de ruído. A tabela mostra as razões medidas.',
    bands: 'Faixa de ruído, parede / CPU / memória',
    legend: 'Na tabela, a palavra sob a razão diz se o vxlint está à frente ou atrás além da faixa de ruído, ou dentro dela. Razão sem palavra não foi avaliada.',
    notTimed: (n, total) => `${n} de ${total} repositórios não têm razão`,
    notTimedWhy: 'Ali as duas ferramentas não fizeram o mesmo trabalho, ou não foram medidas.',
    reason: {
      typecheck: 'o golangci-lint apontou um erro de checagem de tipos no runner',
      'v1-config': 'uma config da versão 1: o benchmark só cronometra uma depois de uma checagem separada de mesmo trabalho da migração, que estas não têm',
      'tool-failed': 'o próprio golangci-lint falha na árvore, e o vxc também',
      diagnostics: 'as duas ferramentas apontam diagnósticos diferentes',
      known: 'os achados só batem por meio de uma diferença documentada',
      missing: 'nenhuma execução registrada',
    },
    facts: {
      run: 'execução de CI',
      data: 'todos os números da execução',
      runner: (vcpus, cpus) => `runners hospedados do GitHub, ${vcpus} vCPU em ${cpus} modelos de CPU, as duas ferramentas no mesmo job`,
      runs: (n) => (n === '1' ? '1 execução por lado, as duas no mesmo job' : `${n} execuções por lado, mediana das razões do mesmo job`),
      method: 'Como é medido',
      commit: 'vxc',
    },
    parity: {
      caption: 'Mesmos achados primeiro: a execução de paridade da mesma versão, antes de qualquer cronômetro',
      path: {
        'vxc-readthrough': { name: 'vxlint', what: 'lendo o .golangci.yml do repositório' },
        'vxc-migrate': { name: 'vxc migrate, vxlint, vxfmt', what: 'depois de mover a config para o vxc.yml; achados e arquivos formatados' },
      },
      identical: 'idênticos',
      known: 'diferença documentada',
      different: 'diferentes',
      failed: 'falhou',
      data: 'dados de paridade',
      count: (n, excluded) => `${n} repositórios, mais ${excluded} deixados de fora e listados com o motivo`,
      again: 'Rode um de novo',
    },
  },
};

/** A ratio, with fewer decimals the larger it is. */
export const times = (lang: Lang, x: number) => `${fixed(lang, x, x >= 10 ? 0 : x >= 1.995 ? 1 : 2)}×`;
