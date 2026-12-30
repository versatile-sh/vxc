import type { Lang } from './i18n';
import type { Backing, GridGroup, SortKey } from './grid-model';

type Head = { label: string; tip: string };

export type GridCopy = {
  label: string;
  filters: { tool: string; tier: string; useCase: string; corpus: string; mode: string; all: string; tierName: Record<string, string>; useCases: Record<string, string> };
  sort: { label: string; speedup: string; tool: string; scenario: string; fastest: string; count: (shown: number, total: number) => string; reset: string; announce: (column: string, dir: 'asc' | 'desc') => string };
  heads: Record<SortKey, Head>;
  sub: { ours: string; peer: string };
  groups: Record<GridGroup, { title: string; note: string }>;
  modes: Record<'warm' | 'cold' | 'cached', { name: string; help: string }>;
  card: { finds: string; example: string; peer: string; identical: string; findings: string; run: string; repos: string; takeaway: string; about: string };
  takeaway: (a: { tool: string; peer: string; faster: string | null; cpu: string | null; rss: string | null; differ: number; unchecked: number }) => string;
  equal: { yes: string; no: string; unknown: string };
  noRatio: string;
  prelim: string;
  prelimHelp: string;
  backing: Record<Backing, { label: string; help: string }>;
  rows: (n: number) => string;
  empty: string;
  remeasuring: (n: number) => string;
  method: { title: string; open: string; close: string; hint: string; runs: string; mode: string; cache: string; load: string; notRecorded: string; binary: string; corpus: string; peer: string; findings: string; session: string; price: string; projection: string; records: string; format: string; binaryHash: string; peerBinary: string; history: string; unbacked: string };
  strip: { title: string; cpu: string; ci: string; usd: string; perRun: string; perMonth: string; saved: string; peers: string; sdk: string; covers: string; missing: string; unbacked: string; footnote: string; projection: (price: string, date: string) => string };
  units: { s: string; ms: string; mb: string; min: string; usd: string };
};

const en: GridCopy = {
  label: 'Benchmark grid',
  filters: {
    tool: 'Tool',
    tier: 'Tier',
    useCase: 'Use case',
    corpus: 'Repository',
    mode: 'Scenario',
    all: 'All',
    tierName: { S: 'Tier S', T: 'Tier T' },
    useCases: { rules: 'Same rules', 'inner-loop': 'Inner loop', 'pr-ci': 'Pull-request CI', 'full-run': 'Full run', nightly: 'Nightly', 'merge-queue': 'Merge queue' },
  },
  sort: { label: 'Sort by', speedup: 'Speedup', tool: 'Tool', scenario: 'Scenario', fastest: 'Fastest first', count: (shown, total) => `Showing ${shown} of ${total} ${total === 1 ? 'comparison' : 'comparisons'}`, reset: 'Clear filters', announce: (column, dir) => `Sorted by ${column}, ${dir === 'asc' ? 'ascending' : 'descending'}` },
  heads: {
    corpus: { label: 'Repo', tip: 'The public repository the run used, at the commit the benchmark pinned, so the numbers can be reproduced.' },
    peer: { label: 'Peer', tip: 'The established tool measured on the same work, with its version.' },
    latency: { label: 'Latency', tip: 'Wall-clock time of one run, the median of n runs. Top line vxc, bottom line the peer. Lower is better.' },
    cpu: { label: 'CPU', tip: 'CPU seconds of the whole process tree, user plus system: what a metered CI runner bills. Top line vxc, bottom line the peer.' },
    rss: { label: 'RSS', tip: 'Peak resident memory of the largest process, in MB. Top line vxc, bottom line the peer. Lower is better.' },
    ratio: { label: '×', tip: 'How many times faster: the peer latency divided by the vxc latency. The bar is on a log scale, so each step is ten times the one before.' },
    pct: { label: '%', tip: 'How much of the peer time vxc saves: 100 × (1 − 1/×). The bar is linear, from 0 to 100. A negative number means vxc is slower.' },
    rank: { label: 'Rank', tip: 'The place of vxc by latency among the tools measured on this repository and case. 1/2 is first of two.' },
    n: { label: 'n', tip: 'Timed runs per side. The table shows their median.' },
    equal: { label: 'Same result', tip: 'Proof of equal output. A check: both tools reported the same findings, compared line by line before any timing. A cross: they differ, so the numbers are context, never a speedup.' },
    saved: { label: 'Saved /1k', tip: 'USD and runner minutes saved per 1,000 runs. A projection from the measured latency at the CI price in the method note, not a measurement.' },
    record: { label: 'Record', tip: 'How the numbers are backed. v2: a format-2 record of history.jsonl that can be run again. legacy: a record with no binary hash, scenario or pins, so it cannot be run again as it was. unbacked: no record; the row is on the re-measure list. The info button lists the record ids.' },
  },
  sub: { ours: 'vxc', peer: 'peer' },
  groups: {
    syntactic: { title: 'Tier S against syntactic peers', note: 'vxc reads syntax only and so does the peer: the same kind of work on both sides.' },
    typed: { title: 'Tier T against typed peers', note: 'Both sides type-check. vxc loads packages with kit/load and checks only what an enabled rule needs.' },
    'types-unneeded': { title: 'The peer pays for types it does not need', note: 'The rule reads syntax only, but the peer type-checks every package before it answers. The gap includes that cost: read it as what a team pays today, not as an engine race on equal terms.' },
  },
  modes: {
    warm: { name: 'Warm', help: 'the Go build cache is full, as on a developer machine; any result cache is emptied before each run.' },
    cold: { name: 'Cold', help: 'every cache emptied first, as on a fresh CI runner. vxlint has no cache, so its cold run is its warm run.' },
    cached: { name: 'Cached', help: 'the caches are restored from the main branch before the run, as on a CI runner that restores its cache.' },
  },
  card: { about: 'What it measures', finds: 'What the rule finds', example: 'Flagged lines, for example', peer: 'The peer, and why it is the reference', identical: 'Identical on both sides', findings: 'Findings, the same count on both sides', run: 'How each run starts', repos: 'The repositories', takeaway: 'Takeaway' },
  takeaway: ({ tool, peer, faster, cpu, rss, differ, unchecked }) =>
    [
      faster ? `${tool} is ${faster} faster than ${peer}` : `${tool} against ${peer}`,
      cpu ? `uses ${cpu} less CPU` : null,
      rss ? `and ${rss} less memory` : null,
    ]
      .filter(Boolean)
      .join(', ')
      .replace(', and ', ' and ') +
    (differ ? `. The findings differ on ${differ} rows, so those carry no speedup.` : unchecked ? `. ${unchecked} rows have no equal-output check yet.` : ', with identical findings.'),
  equal: { yes: 'same findings on both sides', no: 'findings differ: context, not a speedup', unknown: 'equal output not checked' },
  noRatio: 'no ratio published: too few runs for an interval',
  prelim: 'prelim',
  prelimHelp: 'Preliminary: measured on a loaded machine or with few runs. Read the order, not the digits.',
  backing: {
    recorded: { label: 'v2', help: 'format-2 record: scenario, binary hash and pins are recorded, so it can be run again' },
    legacy: { label: 'legacy', help: 'legacy record: medians, sometimes samples, but no scenario, binary hash or pins, so it cannot be run again as it was' },
    unbacked: { label: 'unbacked', help: 'no record in history.jsonl; on the re-measure list' },
  },
  rows: (n) => `${n} ${n === 1 ? 'row' : 'rows'}`,
  empty: 'No row matches these filters.',
  remeasuring: (n) => `Re-measuring: the ${n} comparisons of this grid were recorded on an older vxc binary or peer version, and only records of the current one are shown.`,
  method: { title: 'How this row was measured', open: 'How it was measured', close: 'Close', hint: 'Select a row to see how it was measured.', runs: 'Runs per side', mode: 'Cache state', cache: 'Caches', load: 'Machine load', notRecorded: 'not recorded', binary: 'vxc commit', corpus: 'Repository commit', peer: 'Peer', findings: 'Findings in both', session: 'Session', price: 'CI price', projection: 'Saved /1k is a projection, not a measurement.', records: 'Records', format: 'Record format', binaryHash: 'vxc binary sha256', peerBinary: 'Peer binary sha256', history: 'history.jsonl', unbacked: 'Why unbacked' },
  strip: {
    title: 'What vxc saves in CI',
    cpu: 'CPU per run',
    ci: 'CI minutes per month',
    usd: 'USD per month',
    perRun: 'per run',
    perMonth: 'a month',
    saved: 'saved',
    peers: 'peers',
    sdk: 'vxc',
    covers: 'Measured so far',
    missing: 'Not measured yet',
    unbacked: 'Unbacked',
    footnote: 'Method',
    projection: (price, date) => `Money is a projection from the measured latency at ${price} a runner minute (read ${date}).`,
  },
  units: { s: 's', ms: 'ms', mb: 'MB', min: 'min', usd: 'USD' },
};

const ptBr: GridCopy = {
  label: 'Grade de benchmarks',
  filters: {
    tool: 'Ferramenta',
    tier: 'Tier',
    useCase: 'Caso de uso',
    corpus: 'Repositório',
    mode: 'Cenário',
    all: 'Todos',
    tierName: { S: 'Tier S', T: 'Tier T' },
    useCases: { rules: 'Mesmas regras', 'inner-loop': 'Ciclo interno', 'pr-ci': 'CI de pull request', 'full-run': 'Execução completa', nightly: 'Noturna', 'merge-queue': 'Fila de merge' },
  },
  sort: { label: 'Ordenar por', speedup: 'Aceleração', tool: 'Ferramenta', scenario: 'Cenário', fastest: 'Mais rápido primeiro', count: (shown, total) => `Mostrando ${shown} de ${total} ${total === 1 ? 'comparação' : 'comparações'}`, reset: 'Limpar filtros', announce: (column, dir) => `Ordenado por ${column}, ${dir === 'asc' ? 'crescente' : 'decrescente'}` },
  heads: {
    corpus: { label: 'Repo', tip: 'O repositório público usado na execução, no commit fixado pelo benchmark, para que os números possam ser reproduzidos.' },
    peer: { label: 'Par', tip: 'A ferramenta estabelecida medida no mesmo trabalho, com a versão.' },
    latency: { label: 'Latência', tip: 'Tempo de parede de uma execução, a mediana de n execuções. Linha de cima o vxc, linha de baixo o par. Menor é melhor.' },
    cpu: { label: 'CPU', tip: 'Segundos de CPU de toda a árvore de processos, usuário mais sistema: o que um runner de CI medido cobra. Linha de cima o vxc, linha de baixo o par.' },
    rss: { label: 'RSS', tip: 'Pico de memória residente do maior processo, em MB. Linha de cima o vxc, linha de baixo o par. Menor é melhor.' },
    ratio: { label: '×', tip: 'Quantas vezes mais rápido: a latência do par dividida pela do vxc. A barra usa escala logarítmica: cada passo é dez vezes o anterior.' },
    pct: { label: '%', tip: 'Quanto do tempo do par o vxc economiza: 100 × (1 − 1/×). A barra é linear, de 0 a 100. Número negativo significa que o vxc é mais lento.' },
    rank: { label: 'Posição', tip: 'A posição do vxc por latência entre as ferramentas medidas neste repositório e caso. 1/2 é primeiro de dois.' },
    n: { label: 'n', tip: 'Execuções cronometradas por lado. A tabela mostra a mediana.' },
    equal: { label: 'Mesmo resultado', tip: 'Prova de saída igual. Um visto: as duas ferramentas deram os mesmos achados, comparados linha a linha antes de qualquer medição. Um X: diferem, então os números são contexto, nunca um ganho de velocidade.' },
    saved: { label: 'Poupa /1k', tip: 'USD e minutos de runner poupados a cada 1.000 execuções. Uma projeção a partir da latência medida, ao preço de CI da nota de método, não uma medição.' },
    record: { label: 'Registro', tip: 'Como os números são sustentados. v2: um registro de formato 2 do history.jsonl que pode ser executado de novo. legacy: um registro sem hash do binário, cenário ou versões fixadas, então não dá para executar de novo como foi. unbacked: sem registro; a linha está na lista de re-medição. O botão de informação lista os ids dos registros.' },
  },
  sub: { ours: 'vxc', peer: 'par' },
  groups: {
    syntactic: { title: 'Tier S contra pares sintáticos', note: 'O vxc lê só a sintaxe e o par também: o mesmo tipo de trabalho nos dois lados.' },
    typed: { title: 'Tier T contra pares tipados', note: 'Os dois lados fazem type-check. O vxc carrega pacotes com kit/load e checa só o que uma regra ativa precisa.' },
    'types-unneeded': { title: 'O par paga por tipos de que não precisa', note: 'A regra lê só a sintaxe, mas o par faz type-check de todos os pacotes antes de responder. A diferença inclui esse custo: leia como o que um time paga hoje, não como uma disputa de motores em pé de igualdade.' },
  },
  modes: {
    warm: { name: 'Quente', help: 'o cache de build do Go está cheio, como numa máquina de desenvolvedor; qualquer cache de resultados é esvaziado antes de cada execução.' },
    cold: { name: 'Frio', help: 'todos os caches esvaziados antes, como num runner de CI novo. O vxlint não tem cache, então a execução fria dele é a quente.' },
    cached: { name: 'Com cache', help: 'os caches são restaurados da branch main antes da execução, como num runner de CI que restaura o cache.' },
  },
  card: { about: 'O que mede', finds: 'O que a regra encontra', example: 'Linhas apontadas, por exemplo', peer: 'O par, e por que é a referência', identical: 'Idêntico nos dois lados', findings: 'Achados, a mesma contagem nos dois lados', run: 'Como cada execução começa', repos: 'Os repositórios', takeaway: 'Conclusão' },
  takeaway: ({ tool, peer, faster, cpu, rss, differ, unchecked }) =>
    [
      faster ? `${tool} é ${faster} mais rápido que ${peer}` : `${tool} contra ${peer}`,
      cpu ? `usa ${cpu} menos CPU` : null,
      rss ? `e ${rss} menos memória` : null,
    ]
      .filter(Boolean)
      .join(', ')
      .replace(', e ', ' e ') +
    (differ ? `. Os achados diferem em ${differ} linhas, que por isso não têm ganho de velocidade.` : unchecked ? `. ${unchecked} linhas ainda não têm a checagem de saída igual.` : ', com achados idênticos.'),
  equal: { yes: 'mesmos achados nos dois lados', no: 'achados diferentes: contexto, não ganho de velocidade', unknown: 'saída igual não verificada' },
  noRatio: 'sem razão publicada: poucas execuções para um intervalo',
  prelim: 'prelim',
  prelimHelp: 'Preliminar: medido numa máquina carregada ou com poucas execuções. Leia a ordem, não os dígitos.',
  backing: {
    recorded: { label: 'v2', help: 'registro de formato 2: cenário, hash do binário e versões fixadas estão registrados, então pode ser executado de novo' },
    legacy: { label: 'legacy', help: 'registro legado: medianas, às vezes amostras, mas sem cenário, hash do binário ou versões fixadas, então não dá para executar de novo como foi' },
    unbacked: { label: 'unbacked', help: 'sem registro no history.jsonl; na lista de re-medição' },
  },
  rows: (n) => `${n} ${n === 1 ? 'linha' : 'linhas'}`,
  empty: 'Nenhuma linha combina com estes filtros.',
  remeasuring: (n) => `Remedindo: as ${n} comparações desta grade foram registradas num binário do vxc ou numa versão de par mais antiga, e só os registros do atual aparecem.`,
  method: { title: 'Como esta linha foi medida', open: 'Como foi medido', close: 'Fechar', hint: 'Selecione uma linha para ver como foi medida.', runs: 'Execuções por lado', mode: 'Estado do cache', cache: 'Caches', load: 'Carga da máquina', notRecorded: 'não registrada', binary: 'Commit do vxc', corpus: 'Commit do repositório', peer: 'Par', findings: 'Achados nos dois', session: 'Sessão', price: 'Preço de CI', projection: 'Poupa /1k é uma projeção, não uma medição.', records: 'Registros', format: 'Formato do registro', binaryHash: 'sha256 do binário do vxc', peerBinary: 'sha256 do binário do par', history: 'history.jsonl', unbacked: 'Por que sem registro' },
  strip: {
    title: 'O que o vxc poupa no CI',
    cpu: 'CPU por execução',
    ci: 'Minutos de CI por mês',
    usd: 'USD por mês',
    perRun: 'por execução',
    perMonth: 'por mês',
    saved: 'poupados',
    peers: 'pares',
    sdk: 'vxc',
    covers: 'Medido até agora',
    missing: 'Ainda não medido',
    unbacked: 'Sem registro',
    footnote: 'Método',
    projection: (price, date) => `O dinheiro é uma projeção a partir da latência medida a ${price} por minuto de runner (lido em ${date}).`,
  },
  units: { s: 's', ms: 'ms', mb: 'MB', min: 'min', usd: 'USD' },
};

export const gridCopy: Record<Lang, GridCopy> = { en, 'pt-br': ptBr };
