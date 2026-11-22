import { corpora } from './corpora';
import type { Lang } from './i18n';

const describe = (lang: Lang): Record<string, string> => Object.fromEntries(corpora.map((c) => [c.id, c.description[lang]]));

export type View = 'overview' | 'results' | 'evolution' | 'proofs' | 'hood' | 'market';
export type Metric = 's' | 'cpu' | 'rss';

export type ViewsCopy = {
  views: Record<View, string>;
  metric: Record<Metric, string>;
  unit: Record<Metric, string>;
  scenario: { warm: string; cold: string; cached: string };
  scenarioHelp: { warm: string; cold: string; cached: string };
  corpus: string;
  rank: string;
  tool: string;
  setup: string;
  vsBest: string;
  cores: string;
  chart: string;
  findings: string;
  same: string;
  other: string;
  parser: string;
  titles: Record<string, string>;
  notMeasured: string;
  noCache: string;
  killed: string;
  logScale: string;
  cards: { faster: string; fasterCold: string; memory: string; ci: string; runs: string; vs: string; title: Record<'warm' | 'cold' | 'rss', string>; headline: Record<'warm' | 'cold' | 'rss', (x: string) => string>; caption: Record<'warm' | 'cold' | 'rss', string>; details: string; all: string };
  evolution: { lead: string; session: string; date: string; time: string };
  proofs: { parityLead: string; rule: string; reference: string; ours: string; theirs: string; identical: string; ciLead: string; session: string; runs: string; ratio: string; ci: string; method: string; history: string; report: string };
  hood: { lead: string; tactic: string; status: string; before: string; after: string };
  market: { checklistLead: string; feature: string; peers: string; status: string; landscapeLead: string; approach: string; measured: string; license: string };
  corpora: Record<string, string>;
  goFiles: string;
  commit: string;
  machine: string;
  remeasuring: string;
};

const en: ViewsCopy = {
  views: { overview: 'Overview', results: 'Results', evolution: 'Evolution', proofs: 'Proofs', hood: 'Under the hood', market: 'Market' },
  metric: { s: 'Wall time', cpu: 'CPU time', rss: 'Peak RAM' },
  unit: { s: 'seconds, median', cpu: 'seconds, user + system', rss: 'MB, largest process' },
  scenario: { warm: 'Warm', cold: 'Cold', cached: 'Cached' },
  scenarioHelp: {
    warm: 'Warm: the Go build cache is full; any result cache was cleaned before each run.',
    cold: 'Cold: every cache emptied first, as on a fresh CI runner. vxlint has no cache.',
    cached: 'Cached: a re-run that reuses a result cache. No Go tool has been timed this way yet.',
  },
  corpus: 'Corpus',
  rank: '#',
  tool: 'Tool',
  setup: 'Rules and setup',
  vsBest: 'vs best',
  cores: 'Cores',
  chart: 'Warm, to scale',
  findings: 'findings in both',
  same: 'Same work, same findings',
  other: 'Different rule sets: context, never a ratio',
  parser: 'Parser only, no rule',
  titles: {
    'golangci-equal-2026-11-22': 'no-init, forbid-call, deny-import vs golangci-lint 2.15.0 (gochecknoinits, forbidigo, depguard)',
  },
  notMeasured: 'not measured',
  noCache: 'no cache',
  killed: 'stopped at the memory cap',
  logScale: 'Bars use a logarithmic scale: each step is ten times the one before.',
  cards: {
    faster: 'faster, warm',
    fasterCold: 'faster, empty cache',
    memory: 'less peak RAM',
    ci: '95% CI',
    runs: 'runs',
    vs: 'vs',
    title: { warm: 'Warm', cold: 'Cold (empty cache)', rss: 'Peak memory' },
    headline: { warm: (x) => `up to ${x} faster`, cold: (x) => `up to ${x} faster`, rss: (x) => `up to ${x} less memory` },
    caption: { warm: 'same findings · 95% CI · 20 runs', cold: 'fresh clone, empty caches', rss: 'peak resident memory' },
    details: 'Details',
    all: 'All vxlint benchmarks →',
  },
  evolution: { lead: 'vxlint wall time with five syntax rules (doc-comment, adr-ref, clock-seam, env-root, layout), warm, four cores, across recorded sessions. Lower is better.', session: 'Session', date: 'Date', time: 'Wall time' },
  proofs: {
    parityLead: 'Before any timing, both tools ran the same rule on the same corpus and their findings were compared one by one.',
    rule: 'Rule',
    reference: 'Reference',
    ours: 'vxlint findings',
    theirs: 'Reference findings',
    identical: 'Identical',
    ciLead: 'Interleaved runs with vxbench compare: ratio of medians, 95% bootstrap interval, two-sided Mann-Whitney p < 0.001 on each.',
    session: 'Session',
    runs: 'Runs per side',
    ratio: 'Ratio',
    ci: '95% CI',
    method: 'Benchmark methodology',
    history: 'Every row, append-only (history.jsonl)',
    report: 'The full report',
  },
  hood: { lead: 'Every optimization tried on the engine, kept or reverted, with the numbers before and after.', tactic: 'Tactic', status: 'Status', before: 'Before', after: 'After' },
  market: {
    checklistLead: 'What the incumbents do, and where vxlint stands on each.',
    feature: 'Feature',
    peers: 'Who has it',
    status: 'vxlint',
    landscapeLead: 'The Go linters vxlint is measured against.',
    approach: 'Approach',
    measured: 'Numbers',
    license: 'Licence',
  },
  corpora: describe('en'),
  goFiles: 'Go files',
  commit: 'commit',
  machine: 'Machine',
  remeasuring: 'Re-measuring on the current binary: these views are drawn from records of older vxc binaries, and only records of the current one are shown. The hero above and the benchmark grid show each comparison once it is recorded again.',
};

const ptBr: ViewsCopy = {
  views: { overview: 'Visão geral', results: 'Resultados', evolution: 'Evolução', proofs: 'Provas', hood: 'Por dentro', market: 'Mercado' },
  metric: { s: 'Tempo de parede', cpu: 'Tempo de CPU', rss: 'Pico de RAM' },
  unit: { s: 'segundos, mediana', cpu: 'segundos, usuário + sistema', rss: 'MB, maior processo' },
  scenario: { warm: 'Quente', cold: 'Frio', cached: 'Com cache' },
  scenarioHelp: {
    warm: 'Quente: o cache de build do Go está cheio; qualquer cache de resultados foi limpo antes de cada execução.',
    cold: 'Frio: todos os caches esvaziados antes, como num runner de CI novo. O vxlint não tem cache.',
    cached: 'Com cache: uma nova execução que reaproveita um cache de resultados. Nenhuma ferramenta Go foi medida assim ainda.',
  },
  corpus: 'Corpus',
  rank: '#',
  tool: 'Ferramenta',
  setup: 'Regras e configuração',
  vsBest: 'vs melhor',
  cores: 'Núcleos',
  chart: 'Quente, em escala',
  findings: 'achados nos dois',
  same: 'Mesmo trabalho, mesmos achados',
  other: 'Conjuntos de regras diferentes: contexto, nunca uma razão',
  parser: 'Só o parser, sem regra',
  titles: {
    'golangci-equal-2026-11-22': 'no-init, forbid-call, deny-import vs golangci-lint 2.15.0 (gochecknoinits, forbidigo, depguard)',
  },
  notMeasured: 'não medido',
  noCache: 'sem cache',
  killed: 'parou no limite de memória',
  logScale: 'As barras usam escala logarítmica: cada passo é dez vezes o anterior.',
  cards: {
    faster: 'mais rápido, quente',
    fasterCold: 'mais rápido, cache vazio',
    memory: 'menos pico de RAM',
    ci: 'IC 95%',
    runs: 'execuções',
    vs: 'vs',
    title: { warm: 'Quente', cold: 'Frio (cache vazio)', rss: 'Pico de memória' },
    headline: { warm: (x) => `até ${x} mais rápido`, cold: (x) => `até ${x} mais rápido`, rss: (x) => `até ${x} menos memória` },
    caption: { warm: 'mesmos achados · IC 95% · 20 execuções', cold: 'clone novo, caches vazios', rss: 'pico de memória residente' },
    details: 'Detalhes',
    all: 'Todos os benchmarks do vxlint →',
  },
  evolution: { lead: 'Tempo de parede do vxlint com cinco regras de sintaxe (doc-comment, adr-ref, clock-seam, env-root, layout), quente, quatro núcleos, nas sessões registradas. Menor é melhor.', session: 'Sessão', date: 'Data', time: 'Tempo de parede' },
  proofs: {
    parityLead: 'Antes de qualquer medição, as duas ferramentas rodaram a mesma regra no mesmo corpus e os achados foram comparados um a um.',
    rule: 'Regra',
    reference: 'Referência',
    ours: 'Achados do vxlint',
    theirs: 'Achados da referência',
    identical: 'Idênticos',
    ciLead: 'Execuções intercaladas com vxbench compare: razão das medianas, intervalo bootstrap de 95%, Mann-Whitney bilateral p < 0,001 em cada uma.',
    session: 'Sessão',
    runs: 'Execuções por lado',
    ratio: 'Razão',
    ci: 'IC 95%',
    method: 'Metodologia de benchmark',
    history: 'Cada linha, só acréscimo (history.jsonl)',
    report: 'O relatório completo',
  },
  hood: { lead: 'Cada otimização tentada no motor, mantida ou revertida, com os números de antes e depois.', tactic: 'Tática', status: 'Estado', before: 'Antes', after: 'Depois' },
  market: {
    checklistLead: 'O que as ferramentas estabelecidas fazem, e onde o vxlint está em cada item.',
    feature: 'Recurso',
    peers: 'Quem tem',
    status: 'vxlint',
    landscapeLead: 'Os linters Go contra os quais o vxlint é medido.',
    approach: 'Abordagem',
    measured: 'Números',
    license: 'Licença',
  },
  corpora: describe('pt-br'),
  goFiles: 'arquivos Go',
  commit: 'commit',
  machine: 'Máquina',
  remeasuring: 'Remedindo no binário atual: estas visões vêm de registros de binários antigos do vxc, e só registros do atual aparecem. O destaque acima e a grade de benchmarks mostram cada comparação quando ela for registrada de novo.',
};

export const viewsCopy: Record<Lang, ViewsCopy> = { en, 'pt-br': ptBr };
