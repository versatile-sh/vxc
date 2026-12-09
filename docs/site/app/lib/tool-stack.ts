import type { Acceptance } from './acceptance-model';
import type { HeroTab } from './hero-card';
import type { Lang } from './i18n';

/** One bar of a card's chart: who it is, the value it stands for and the text shown for it, whether it is ours, and its length against the longest bar of its group. */
export type StackBar = { name: string; value: number; text: string; ours: boolean; share: number };

/** A group of bars on its own scale: a repository, or one measure of one repository. */
export type StackGroup = { label: string; sub: string | null; bars: StackBar[] };

/** One tool's card: the name split into the family prefix and the tool, what it does, the tools it stands in for, three commands from its guide, its guide link, and a chart of published numbers. */
export type StackCard = {
  id: string;
  head: string;
  tail: string;
  preview: boolean;
  what: string;
  replaces: readonly string[];
  commands: readonly string[];
  to: string;
  chart: { title: string; sub: string; groups: StackGroup[]; note: string } | null;
};

const COMMANDS: Record<string, readonly string[]> = {
  vxlint: ['vxlint .', 'vxlint -count .', 'vxlint migrate -write .'],
  vxfmt: ['vxfmt -l .', 'vxfmt -d .', 'vxfmt -w .'],
  vxtest: ['vxtest', 'vxtest --since HEAD~1', 'vxtest -- -race -count=1'],
};

const REPLACES: Record<string, readonly string[]> = {
  vxlint: ['golangci-lint'],
  vxfmt: ['gofmt', 'goimports', 'gofumpt', 'gci'],
  vxtest: ['go test', 'gotestsum'],
};

const FAMOUS = ['kubernetes/kubernetes', 'moby/moby', 'golang/go', 'prometheus/prometheus', 'hashicorp/terraform', 'grafana/grafana', 'gohugoio/hugo', 'etcd-io/etcd'];

const COPY = {
  en: {
    lint: { title: 'Linting well-known Go projects', sub: 'vxlint in colour, golangci-lint in grey, empty caches, lower is better', note: (vcpus: number, run: string) => `Each project has its own scale. ${vcpus} vCPU runner, median of 3, run ${run}.` },
    time: 'Time',
    ram: 'Peak memory',
    lower: 'lower is better',
    note: (machine: string, runs: number) => `Each group has its own scale. ${machine}, median of ${runs}.`,
    files: (n: string) => `${n} Go files`,
  },
  'pt-br': {
    lint: { title: 'Lint em projetos Go conhecidos', sub: 'vxlint em cor, golangci-lint em cinza, caches vazios, menos é melhor', note: (vcpus: number, run: string) => `Cada projeto tem sua própria escala. Runner de ${vcpus} vCPU, mediana de 3, run ${run}.` },
    time: 'Tempo',
    ram: 'Pico de memória',
    lower: 'menos é melhor',
    note: (machine: string, runs: number) => `Cada grupo tem sua própria escala. ${machine}, mediana de ${runs}.`,
    files: (n: string) => `${n} arquivos Go`,
  },
} as const;

const locale = (lang: Lang) => (lang === 'en' ? 'en-US' : 'pt-BR');

/** Seconds as the charts print them: milliseconds below one second, one decimal below ten, none above. */
export function secondsText(lang: Lang, s: number): string {
  const f = (n: number, d: number) => new Intl.NumberFormat(locale(lang), { maximumFractionDigits: d, minimumFractionDigits: d }).format(n);
  if (s < 1) return `${f(s * 1000, 0)}ms`;
  return `${f(s, s < 10 ? 2 : s < 100 ? 1 : 0)}s`;
}

/** MiB as the charts print them: GiB from 1024 MiB up. */
export function memoryText(lang: Lang, mib: number): string {
  const f = (n: number, d: number) => new Intl.NumberFormat(locale(lang), { maximumFractionDigits: d, minimumFractionDigits: d }).format(n);
  return mib >= 1024 ? `${f(mib / 1024, 1)} GB` : `${f(mib, 0)} MB`;
}

const group = (label: string, sub: string | null, bars: Omit<StackBar, 'share'>[]): StackGroup => {
  const top = Math.max(...bars.map((bar) => bar.value));
  return { label, sub, bars: bars.map((bar) => ({ ...bar, share: top > 0 ? bar.value / top : 0 })) };
};

const lintChart = (lang: Lang, acceptance: Acceptance) => {
  const c = COPY[lang];
  const rows = FAMOUS.flatMap((repo) => acceptance.rows.filter((row) => row.repo === repo && row.cells.cold.wall.ours > 0 && row.cells.cold.wall.peer > 0)).slice(0, 4);
  if (rows.length === 0) return null;
  const groups = rows.map((row) =>
    group(row.repo, c.files(new Intl.NumberFormat(locale(lang)).format(row.goFiles)), [
      { name: 'vxlint', value: row.cells.cold.wall.ours, text: secondsText(lang, row.cells.cold.wall.ours), ours: true },
      { name: 'golangci-lint', value: row.cells.cold.wall.peer, text: secondsText(lang, row.cells.cold.wall.peer), ours: false },
    ]),
  );
  return { title: c.lint.title, sub: c.lint.sub, groups, note: c.lint.note(acceptance.run.vcpus, acceptance.run.id) };
};

const tabChart = (lang: Lang, tab: HeroTab) => {
  const c = COPY[lang];
  const verb = { vxfmt: { en: 'Formatting', 'pt-br': 'Formatação de' }, vxtest: { en: 'Testing', 'pt-br': 'Testes de' } }[tab.tool as 'vxfmt' | 'vxtest'];
  const time = group(c.time, null, tab.bars.map((bar) => ({ name: bar.tool, value: bar.seconds, text: secondsText(lang, bar.seconds), ours: bar.ours })));
  const ram = tab.bars.every((bar) => bar.rss !== null && bar.rss > 0) ? [group(c.ram, null, tab.bars.map((bar) => ({ name: bar.tool, value: bar.rss!, text: memoryText(lang, bar.rss!), ours: bar.ours })))] : [];
  const peer = tab.bars.find((bar) => !bar.ours)?.tool ?? '';
  const sub = `${tab.tool} ${lang === 'en' ? 'in colour' : 'em cor'}, ${peer} ${lang === 'en' ? 'in grey' : 'em cinza'} · ${tab.note?.[lang] ?? c.lower}`;
  return {
    title: `${verb?.[lang] ?? tab.tool} ${tab.subject}`,
    sub,
    groups: [time, ...ram],
    note: c.note(tab.setup.machine ?? `${tab.setup.vcpus} vCPU`, tab.setup.runs ?? 3),
  };
};

type Pair = { label: string; sub: string | null; ours: number; theirs: number };

const FMT: Pair[] = [
  { label: 'kubernetes/kubernetes', sub: null, ours: 0.1272, theirs: 6.7356 },
  { label: 'prometheus/prometheus', sub: null, ours: 0.0369, theirs: 0.7559 },
  { label: 'etcd-io/etcd', sub: null, ours: 0.0746, theirs: 1.0934 },
  { label: 'gohugoio/hugo', sub: null, ours: 0.0424, theirs: 0.5204 },
];

const TEST: { label: Record<Lang, string>; ours: number; theirs: number }[] = [
  { label: { en: 'small change', 'pt-br': 'mudança pequena' }, ours: 2.8362, theirs: 76.67 },
  { label: { en: 'medium change', 'pt-br': 'mudança média' }, ours: 10.801, theirs: 53.7231 },
  { label: { en: 'large change', 'pt-br': 'mudança grande' }, ours: 14.5966, theirs: 48.5258 },
];

const pairChart = (lang: Lang, tool: string, peer: string, pairs: Pair[], title: Record<Lang, string>, sub: Record<Lang, string>, note: Record<Lang, string>) => ({
  title: title[lang],
  sub: sub[lang],
  groups: pairs.map((pair) =>
    group(pair.label, pair.sub, [
      { name: tool, value: pair.ours, text: secondsText(lang, pair.ours), ours: true },
      { name: peer, value: pair.theirs, text: secondsText(lang, pair.theirs), ours: false },
    ]),
  ),
  note: note[lang],
});

const fmtChart = (lang: Lang) =>
  pairChart(lang, 'vxfmt', 'gofmt', FMT, { en: 'Formatting well-known Go projects', 'pt-br': 'Formatação em projetos Go conhecidos' }, { en: 'vxfmt in colour, gofmt in grey, unchanged rerun, lower is better', 'pt-br': 'vxfmt em cor, gofmt em cinza, nova execução sem mudanças, menos é melhor' }, {
    en: 'Each project has its own scale. 4 vCPU, measurement lock, median of 5 to 10, session vxfmt-v1-2026-11-22.',
    'pt-br': 'Cada projeto tem sua própria escala. 4 vCPU, lock de medição, mediana de 5 a 10, sessão vxfmt-v1-2026-11-22.',
  });

const testChart = (lang: Lang) =>
  pairChart(
    lang,
    'vxtest',
    'go test',
    TEST.map((row) => ({ label: row.label[lang], sub: 'etcd-io/etcd', ours: row.ours, theirs: row.theirs })),
    { en: 'Testing etcd after a change', 'pt-br': 'Testes do etcd depois de uma mudança' },
    { en: 'vxtest in colour, go test in grey, three change sizes, lower is better', 'pt-br': 'vxtest em cor, go test em cinza, três tamanhos de mudança, menos é melhor' },
    { en: 'Each change has its own scale. 4 vCPU, measurement lock, median of 3, session vxtest-v1-2026-11-22.', 'pt-br': 'Cada mudança tem sua própria escala. 4 vCPU, lock de medição, mediana de 3, sessão vxtest-v1-2026-11-22.' },
  );

/** The cards of the tool stack: one per listed tool that has commands, in the order of the site, each with the chart its published numbers allow and none where there is no number. */
export function toolStack({ lang, tools, acceptance, tabs, p }: { lang: Lang; tools: readonly { id: string; what: string; href: string; status: string }[]; acceptance: Acceptance; tabs: readonly HeroTab[]; p: string }): StackCard[] {
  const ofTools = tools.flatMap((tool) => {
    const commands = COMMANDS[tool.id];
    if (!commands) return [];
    const tab = tabs.find((entry) => entry.tool === tool.id && entry.id !== 'vxlint-cold');
    const chart = tool.id === 'vxlint' ? lintChart(lang, acceptance) : tool.id === 'vxfmt' ? fmtChart(lang) : tool.id === 'vxtest' ? testChart(lang) : tab ? tabChart(lang, tab) : null;
    return [{ id: tool.id, head: 'vx', tail: tool.id.slice(2), preview: tool.status === 'preview', what: tool.what, replaces: REPLACES[tool.id] ?? [], commands, to: `${p}${tool.href}`, chart }];
  });
  return ofTools;
}

/** What the tool stack section says around the cards, in each language. */
export const stackCopy = {
  en: {
    lines: ['Three tools, one parser.', 'Adopt one, or all of them.'] as [string, string],
    lead: 'vxlint reads the .golangci.yml you already have, and vxfmt writes what gofmt writes, byte for byte. Nothing to migrate.',
    label: 'Tools',
    replaces: 'Replaces',
    stamp: 'Replaces',
  },
  'pt-br': {
    lines: ['Três ferramentas, um parser.', 'Adote uma, ou todas.'] as [string, string],
    lead: 'O vxlint lê o .golangci.yml que você já tem, e o vxfmt escreve o que o gofmt escreve, byte a byte. Nada para migrar.',
    label: 'Ferramentas',
    replaces: 'Substitui',
    stamp: 'Substitui',
  },
} as const;
