import { useState, type ReactNode } from 'react';
import { Link } from '@/components/site-link';
import type { Bench } from '@/lib/bench-model';
import type { RankEntry, RankTool } from '@/lib/tool-ranks';
import { duration, upTo } from '@/lib/format';
import { prefix, type Lang } from '@/lib/i18n';
import { Segmented } from '@/kit/segmented';
import { Select } from '@/kit/form';
import { BenchTitle } from './bench-title';
import { Bars, type BarRow } from './ranked-chart';
import { Badge } from '@/kit';
import { Verdicts } from './verdicts';
import { CorpusButton, CorpusLink } from './corpus-link';

type Copy = {
  filter: string;
  commit: string;
  scenario: string;
  scenarios: Record<string, string>;
  title: Record<RankTool, (f: ReactNode, etcd: ReactNode) => ReactNode>;
  note: Record<RankTool, string>;
  slower: (ours: string) => string;
  faster: (ours: string) => string;
  cpu: string;
  preliminary: string;
  method: string;
  tables: string;
  proof: (runs: number, tests: string, mismatches: string) => string;
  setup: (s: string) => string;
};

const copy: Record<Lang, Copy> = {
  en: {
    filter: 'Repository',
    commit: 'Commit',
    scenario: 'Scenario',
    scenarios: { warm: 'Warm', cold: 'Cold', rerun: 'No-change rerun', pr: 'Typical PR' },
    title: {
      vxfmt: (f) => <>Time to check the formatting of {f}</>,
      vxtest: (f, etcd) => <>CPU to test {etcd} commit {f}</>,
      parser: (f) => <>CPU to parse {f}</>,
      resolver: (f) => <>Time to load the packages of {f}</>,
    },
    note: {
      vxfmt: 'Each peer and vxfmt ran the same profile on the same file list and reported the same unformatted files; the factor compares the two runs of one profile. Four threads, median.',
      vxtest: 'go test and gotestsum run the full suite; vxtest runs the packages the change can affect, with the same test results proven below. CPU seconds of the whole process tree, median of 3.',
      parser: 'Parsers inside vxlint, not a separate tool. vxc_parser keeps function bodies lazy, so the go/parser rows parse more: context, not equal work. CPU seconds, median.',
      resolver: 'kit/load is the package loader inside vxlint. It returns the same package set and fields as go list (0 differences in 15 comparisons). Four cores, median of 20.',
    },
    slower: (o) => `slower than ${o}`,
    faster: (o) => `faster than ${o}`,
    cpu: 'CPU',
    preliminary: 'Preliminary: measured on a loaded machine, no intervals.',
    method: 'How it was measured',
    tables: 'Full tables',
    proof: (runs, tests, mismatches) => `Same test results on ${runs} commits: ${tests} test results compared, ${mismatches} mismatches.`,
    setup: (s) => s,
  },
  'pt-br': {
    filter: 'Repositório',
    commit: 'Commit',
    scenario: 'Cenário',
    scenarios: { warm: 'Quente', cold: 'Frio', rerun: 'Reexecução sem mudança', pr: 'PR típico' },
    title: {
      vxfmt: (f) => <>Tempo para conferir a formatação do {f}</>,
      vxtest: (f, etcd) => <>CPU para testar o commit {f} do {etcd}</>,
      parser: (f) => <>CPU para fazer o parse do {f}</>,
      resolver: (f) => <>Tempo para carregar os pacotes do {f}</>,
    },
    note: {
      vxfmt: 'Cada par e o vxfmt rodaram o mesmo perfil na mesma lista de arquivos e relataram os mesmos arquivos não formatados; o fator compara as duas execuções de um perfil. Quatro threads, mediana.',
      vxtest: 'go test e gotestsum rodam a suíte inteira; o vxtest roda os pacotes que a mudança pode afetar, com os mesmos resultados de teste comprovados abaixo. Segundos de CPU de toda a árvore de processos, mediana de 3.',
      parser: 'Parsers dentro do vxlint, não uma ferramenta à parte. O vxc_parser deixa o corpo das funções para depois, então as linhas do go/parser fazem mais trabalho: contexto, não o mesmo trabalho. Segundos de CPU, mediana.',
      resolver: 'O kit/load é o carregador de pacotes dentro do vxlint. Ele devolve o mesmo conjunto de pacotes e os mesmos campos que o go list (0 diferenças em 15 comparações). Quatro núcleos, mediana de 20.',
    },
    slower: (o) => `mais lento que o ${o}`,
    faster: (o) => `mais rápido que o ${o}`,
    cpu: 'CPU',
    preliminary: 'Preliminar: medido numa máquina carregada, sem intervalos.',
    method: 'Como foi medido',
    tables: 'Tabelas completas',
    proof: (runs, tests, mismatches) => `Mesmos resultados de teste em ${runs} commits: ${tests} resultados comparados, ${mismatches} divergências.`,
    setup: (s) =>
      ({
        'full suite': 'suíte inteira',
        'affected packages': 'pacotes afetados',
        'loader fields': 'campos do carregador',
        'paired with all fields': 'par do go list com todos os campos',
        'warm GOCACHE': 'GOCACHE quente',
        'empty GOCACHE': 'GOCACHE vazio',
        'lazy bodies': 'corpos sob demanda',
        'vxlint today': 'o vxlint hoje',
        'all bodies': 'todos os corpos',
      })[s] ?? s.replace(/^profile /, 'perfil '),
  },
};

const verdictTool: Record<RankTool, string> = { vxfmt: 'vxfmt', vxtest: 'vxtest', parser: 'vxc_parser', resolver: 'kit/load' };

function RankFigure({ bench, lang, tool }: { bench: Bench; lang: Lang; tool: RankTool }) {
  const t = copy[lang];
  const rank = bench.ranks[tool];
  const [filter, setFilter] = useState(rank.filters.find((f) => f === 'prometheus') ?? rank.filters[0] ?? '');
  const [scenario, setScenario] = useState(rank.scenarios[0] ?? '');
  const scenarios = rank.scenarios.filter((s) => rank.tables.some((x) => x.scenario === s && x.filter === filter));
  const sc = scenarios.includes(scenario) ? scenario : (scenarios[0] ?? '');
  const table = rank.tables.find((x) => x.filter === filter && x.scenario === sc);
  const value = (v: number) => (rank.metric === 'cpu' ? `${upTo(lang, v, 2)} s ${t.cpu}` : duration(lang, v));
  const factor = (e: RankEntry) => {
    if (e.factor == null || Number.isNaN(e.factor)) return '';
    return e.factor >= 1 ? `${upTo(lang, e.factor, e.factor >= 100 ? 0 : 1)}× ${t.slower(rank.ours)}` : `${upTo(lang, 1 / e.factor, 1)}× ${t.faster(rank.ours)}`;
  };
  const entries = [...(table?.entries ?? [])].sort((a, b) => a.value - b.value);
  const max = Math.max(...entries.map((e) => e.value), 0);
  const p = prefix(lang);
  const commit = tool === 'vxtest' && /^[0-9a-f]{7,40}$/.test(filter) ? filter : undefined;
  const rows: BarRow[] = entries.map((e) => ({
    key: `${e.label}-${e.setup}`,
    ours: e.ours,
    name: e.label,
    note: e.setup ? t.setup(e.setup) : null,
    lines: [{ value: e.value, text: value(e.value), ours: e.ours }],
    aside: factor(e),
  }));
  return (
    <figure className="ranked-chart k-card bx-box">
      <figcaption className="bx-head">
        <BenchTitle>{t.title[tool](tool === 'vxtest' ? filter : <CorpusLink refs={bench.refs} id={filter} lang={lang} />, <CorpusLink refs={bench.refs} id="etcd" lang={lang} commit={/^[0-9a-f]{7,40}$/.test(filter) ? filter : undefined} />)}</BenchTitle>
        <p className="bx-muted">
          {t.note[tool]}
          {table?.note ? ` (${table.note})` : ''}
          {rank.preliminary ? ` ${t.preliminary}` : ''}
        </p>
      </figcaption>
      <div className="bx-controls results-controls">
        <div data-group="filter">
          <Select label={tool === 'vxtest' ? t.commit : t.filter} value={filter} items={rank.filters.map((f) => ({ value: f, label: f }))} onChange={setFilter} />
        </div>
        {scenarios.length > 1 ? (
          <div data-group="scenario">
            <Segmented label={t.scenario} value={sc} choices={scenarios.map((x) => ({ value: x, label: t.scenarios[x] ?? x }))} onChange={setScenario} />
          </div>
        ) : null}
      </div>
      <Bars rows={rows} max={max} className="ranked-rows" />
      <CorpusButton refs={bench.refs} id={tool === 'vxtest' ? 'etcd' : filter} lang={lang} commit={commit} />
      <p className="bx-links">
        <Link to={`${p}/docs/learn/benchmark-methodology`}>{t.method}</Link>
        <Link to={rank.anchor.startsWith('https:') ? rank.anchor : `${p}/docs/guide/benchmarks#${rank.anchor}`}>{t.tables}</Link>
        <span>{bench.machine}</span>
      </p>
    </figure>
  );
}

/** One tool's measured rankings from results.md: a repository (or commit) and scenario filter, every tool fastest first, ours in the accent, linear bars and the factor against our run of the same work. */
export function ToolRanking({ bench, lang, tool }: { bench: Bench; lang: Lang; tool: RankTool }) {
  const t = copy[lang];
  const rank = bench.ranks[tool];
  return (
    <section className="tool-bench bx not-prose" data-vxc-data="" aria-label={rank.ours}>
      <Verdicts verdicts={bench.verdicts} lang={lang} tool={verdictTool[tool]} compact />
      {rank.proof ? (
        <p className="parity-line">
          <Badge tone="good">✓</Badge> {t.proof(rank.proof.runs, upTo(lang, rank.proof.tests, 0), upTo(lang, rank.proof.mismatches, 0))}
        </p>
      ) : null}
      <RankFigure key={tool} bench={bench} lang={lang} tool={tool} />
    </section>
  );
}
