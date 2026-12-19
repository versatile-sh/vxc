import * as fs from 'node:fs';
import * as path from 'node:path';
import { isToolShown } from '../../src/visibility.ts';
import { toolRanks } from './tool-ranks.ts';
import { corpora as registry, type Refs } from './corpora.ts';
import type { Bench, BenchGroup, Case, CaseParity, CaseRow, Corpus, Feature, Market, Measure, Series, UseCaseRow, Verdict } from './bench-model.ts';

type HistoryRow = {
  session: string;
  tool: string;
  corpus: string;
  corpus_commit: string;
  mode: string;
  median_s: number | null;
  cpu_s: number | null;
  rss_mb: number | null;
  findings: number | null;
  rules: string[];
  date: string;
  runs: number | null;
  ratio: number | null;
  ratio_ci95: [number, number] | null;
};

type DataRow = { tool: string; tier: string; note?: string; warm_s?: number; cold_s?: number; cpu_s?: number; rss_mb?: number; findings?: number; ours?: boolean; status?: string };
type DataCorpus = { id: string; name: string; pin: string; size: string; rows: DataRow[] };
type DataMarket = {
  completeness: Feature[];
  landscape: { tool: string; approach: string; numbers: string; license: string; source: string }[];
  peers: { direct: { tool: string; why: string }[] };
};
type DataParity = { corpus: string; peer?: string; vxlint: number; peerCount?: number; subset?: number; identical?: boolean };
/** A case as data.json writes it: parity is a sentence or one entry per corpus and peer; a row of a combined case names its source case. */
type DataCase = Omit<Case, 'parity' | 'rows'> & { parity: string | DataParity[]; rows: (CaseRow & { case?: string })[] };

const caseNumber = (id: string) => Number(/\d+$/.exec(id)?.[0] ?? Infinity);

/** Cases in id order, each with its parity as lines and its rows keyed uniquely; a row of a combined case keeps its source case. */
export function normalizeCases(cases: DataCase[]): Case[] {
  const ordered = [...cases].sort((a, b) => caseNumber(a.id) - caseNumber(b.id) || a.id.localeCompare(b.id));
  return ordered.map((c) => {
    const parity: CaseParity = typeof c.parity === 'string'
      ? { note: c.parity, rows: [] }
      : { note: null, rows: c.parity.map((p) => ({ corpus: p.corpus, peer: p.peer ?? c.peers.map((x) => x.tool).join(', '), findings: p.subset ?? p.vxlint, identical: p.identical ?? (p.peerCount != null && p.peerCount === p.vxlint) })) };
    const corpora = [...new Set([...c.corpora, ...c.rows.map((r) => r.corpus)])];
    const rows = c.rows.map((r) => ({ ...r, source: r.case && r.case !== c.id ? ordered.findIndex((o) => o.id === r.case) + 1 || null : null }));
    return { ...c, parity, corpora, rows };
  });
}

type Data = {
  machine: string;
  versions: string;
  corpora: DataCorpus[];
  parity: { corpus: string; rule: string; reference: string; vxlint: number; vlint: number }[];
  verdicts?: Verdict[];
  usecases?: { session: string; scope: string; rows: UseCaseRow[] };
  cases?: DataCase[];
  tactics: { name: string; status: string; before: string; after: string; why: string }[];
  market: Record<'vxlint' | 'vxfmt' | 'vxtest', DataMarket>;
};

type Pt = { messages: { 'pt-BR': { data: { tactics?: Record<string, string>[]; market?: Record<string, { landscape?: Record<string, string>[]; completeness?: Record<string, string>[] }> } } } };

const overlay = <T extends object>(items: T[], pt: Record<string, string>[] | undefined): T[] => items.map((x, i) => ({ ...x, ...(pt?.[i] ?? {}) }));

const goOnly = <T,>(items: T[]): T[] => items.filter((x) => !/\b(oxc|oxlint|eslint|biome|prettier|oxfmt|ruff|black|dprint|typescript)\b/i.test(JSON.stringify(x)));

export const internal = /\b(vlint|gvlint golangci)\b/i;

const publicText = (s: string) => s.replace(/go-lint \(vlint\),?\s*/g, '').replace(/,?\s*vlint\b[^,;.]*/g, '').replace(/\bgo-lint\b/g, 'the Versatile rule set');

const FIVE = 'doc-comment,adr-ref,clock-seam,env-root,layout';

/** The benchmark data directory, read at call time: lib/source.ts reaches this module in the browser, where process does not exist. */
export const benchmarksDir = () => path.join(process.cwd(), '../benchmarks');

/** Go files per corpus, as counted by the build-constraint differential test in results.md. */
export const goFiles: Record<string, number> = { cobra: 36, etcd: 1107, prometheus: 768, kubernetes: 18371 };

const order = ['cobra', 'etcd', 'hugo', 'prometheus', 'kubernetes'];

const sessions: { session: string; baseline: string; source: string }[] = [
  { session: 'golangci-equal-2026-11-22', baseline: 'golangci-lint', source: 'history.jsonl · golangci-equal-2026-11-22' },
];

function parseHistory(text: string): HistoryRow[] {
  return text
    .split('\n')
    .filter((l) => l.trim())
    .map((l) => JSON.parse(l) as HistoryRow);
}

/** Every registry corpus with the longest commit the benchmark data records for it: history.jsonl first, then the pin data.json states. */
function pinRefs(history: HistoryRow[], corpora: DataCorpus[]): Refs {
  return Object.fromEntries(
    registry.map((e) => {
      const known = [...history.filter((h) => h.corpus === e.id).map((h) => h.corpus_commit), corpora.find((c) => c.id === e.id)?.pin ?? ''].filter(Boolean);
      const commit = known.sort((a, b) => b.length - a.length)[0] ?? null;
      return [e.id, { ...e, commit, size: corpora.find((c) => c.id === e.id)?.size ?? null, files: goFiles[e.id] ?? null }];
    }),
  );
}

/** The registry joined with the pinned commits of the benchmark data in dir. */
export function corpusRefs(dir: string = benchmarksDir()): Refs {
  const data = JSON.parse(fs.readFileSync(path.join(dir, 'src/data.json'), 'utf8')) as Data;
  return pinRefs(parseHistory(fs.readFileSync(path.join(dir, 'history.jsonl'), 'utf8')), data.corpora);
}

const measure = (r: HistoryRow | undefined): Measure => ({ s: r?.median_s ?? null, cpu: r?.cpu_s ?? null, rss: r?.rss_mb ?? null, runs: r?.runs ?? null });

const name = (tool: string) => (tool === 'gvlint' ? 'vxlint' : tool);

/** Builds the landing grid from docs/benchmarks: history.jsonl for the same-work pairs, data.json for the other rows. */
export function buildBench(dir: string = benchmarksDir(), lang: 'en' | 'pt-br' = 'en'): Bench {
  const data = JSON.parse(fs.readFileSync(path.join(dir, 'src/data.json'), 'utf8')) as Data;
  const pt = lang === 'pt-br' ? (JSON.parse(fs.readFileSync(path.join(dir, 'src/i18n.json'), 'utf8')) as Pt).messages['pt-BR'].data : null;
  const keep = <T,>(items: T[], tr: Record<string, string>[] | undefined): T[] => {
    const local = pt ? overlay(items as object[], tr) : items;
    return (local as T[]).filter((_, i) => goOnly([items[i]]).length === 1 && !/\bvlint\b/i.test(JSON.stringify((items as object[])[i]).replace(/go-lint \(vlint\),?\s*/g, ''))).map((x) => JSON.parse(publicText(JSON.stringify(x))) as T);
  };
  const history = parseHistory(fs.readFileSync(path.join(dir, 'history.jsonl'), 'utf8'));
  const corpora = data.corpora;
  const refs = pinRefs(history, corpora);
  const pins = new Map(Object.values(refs).map((r) => [r.id, r.commit]));

  const result: Corpus[] = order.map((id) => {
    const dc = corpora.find((c) => c.id === id);
    const groups: BenchGroup[] = [];
    for (const s of sessions) {
      const rows = history.filter((h) => h.session === s.session && h.corpus === id);
      if (!rows.some((r) => r.mode === 'warm' && r.median_s !== null)) continue;
      const tools = [...new Set(rows.map((r) => r.tool))].sort((a) => (a === 'gvlint' ? -1 : 1));
      groups.push({
        kind: 'same',
        title: s.session,
        source: s.source,
        rows: tools.map((tool) => {
          const warm = rows.find((r) => r.tool === tool && r.mode === 'warm');
          const cold = rows.find((r) => r.tool === tool && r.mode === 'cold');
          return { tool: name(tool), work: s.baseline === tool ? 'baseline' : 'same findings', ours: tool === 'gvlint', findings: warm?.findings ?? cold?.findings ?? null, warm: measure(warm), cold: measure(cold) };
        }),
      });
    }
    const other = (dc?.rows ?? []).filter((r) => ['tool', 'project', 'per-linter'].includes(r.tier) && !internal.test(r.tool));
    if (other.length)
      groups.push({
        kind: 'other',
        title: 'other',
        source: 'data.json · corpora',
        rows: other.map((r) => ({
          tool: r.tool,
          work: [r.tier === 'per-linter' ? 'one golangci-lint linter' : r.tier === 'project' ? "the project's own setup" : 'standalone', r.note].filter(Boolean).join(' · '),
          ours: Boolean(r.ours),
          findings: r.findings ?? null,
          warm: { s: r.warm_s ?? null, cpu: r.warm_s != null ? (r.cpu_s ?? null) : null, rss: r.warm_s != null ? (r.rss_mb ?? null) : null },
          cold: { s: r.cold_s ?? null, cpu: null, rss: r.warm_s == null ? (r.rss_mb ?? null) : null },
          status: r.status,
        })),
      });
    const parser = (dc?.rows ?? []).filter((r) => r.tier === 'parser');
    if (parser.length)
      groups.push({
        kind: 'parser',
        title: 'parser',
        source: 'data.json · corpora',
        rows: parser.map((r) => ({ tool: r.tool, work: r.note ?? '', ours: Boolean(r.ours), findings: null, warm: { s: r.warm_s ?? null, cpu: r.cpu_s ?? null, rss: r.rss_mb ?? null }, cold: { s: null, cpu: null, rss: null } })),
      });
    return { id, name: dc?.name ?? id, repo: refs[id]!.repo, pin: pins.get(id)?.slice(0, 9) ?? null, size: dc?.size ?? null, files: goFiles[id] ?? null, groups };
  });

  const market = (m: DataMarket, id: 'vxlint' | 'vxfmt' | 'vxtest'): Market => ({
    completeness: keep(m.completeness, pt?.market?.[id]?.completeness),
    landscape: keep(m.landscape, pt?.market?.[id]?.landscape).map((l) => ({ tool: l.tool, approach: l.approach, numbers: l.numbers, license: l.license, source: l.source })),
    peers: goOnly(m.peers.direct).filter((x) => !internal.test(x.tool)),
  });
  const evolution: Series[] = ['prometheus', 'kubernetes'].map((corpus) => ({
    corpus,
    rules: 'doc-comment, adr-ref, clock-seam, env-root, layout',
    points: history
      .filter((h) => h.tool === 'gvlint' && h.corpus === corpus && h.mode === 'warm' && h.median_s !== null && h.rules.join(',') === FIVE)
      .map((h) => ({ session: h.session, date: h.date, s: h.median_s! })),
  }));
  const shipped = new Set(['vxlint', 'vxfmt', 'vxtest', 'kit/load', 'vxc_parser'].filter(isToolShown));
  const verdicts = (data.verdicts ?? []).filter((v) => shipped.has(v.tool) && !internal.test(v.peer)).map((v) => JSON.parse(publicText(JSON.stringify(v))) as Verdict)
    .map((v) => ({ ...v, more: v.more ?? [], less: v.less ?? [], targets: v.targets ?? [], sameResult: v.sameResult ? { ...v.sameResult, corpora: v.sameResult.corpora ?? [] } : null }));
  const cases = normalizeCases(
    (data.cases ?? []).filter((c) => !internal.test(JSON.stringify(c.peers))).map((c) => ({ ...c, rows: c.rows.filter((r) => !internal.test(r.peer)) })),
  );
  return {
    ranks: toolRanks(fs.readFileSync(path.join(dir, 'results.md'), 'utf8')),
    verdicts,
    usecases: data.usecases ? { session: data.usecases.session, scope: data.usecases.scope, rows: data.usecases.rows.filter((r) => isToolShown(r.tool) && !internal.test(r.incumbent)) } : null,
    cases,
    machine: data.machine,
    versions: data.versions.replace(/vlint [^·]*· /, ''),
    corpora: result,
    refs,
    intervals: history
      .filter((h) => h.tool === 'gvlint' && h.ratio_ci95 && h.runs && h.session !== 'stats-demo')
      .map((h) => ({ corpus: h.corpus, session: h.session, runs: h.runs!, ratio: h.ratio!, lo: h.ratio_ci95![0], hi: h.ratio_ci95![1] })),
    parity: data.parity.filter((p) => !internal.test(p.reference)).map((p) => ({ corpus: p.corpus, rule: p.rule, reference: p.reference, ours: p.vxlint, theirs: p.vlint })),
    evolution,
    tactics: keep(data.tactics, pt?.tactics).map((t) => ({ name: t.name, status: t.status, before: t.before, after: t.after, why: t.why })),
    market: { vxlint: market(data.market.vxlint, 'vxlint'), vxfmt: market(data.market.vxfmt, 'vxfmt'), vxtest: market(data.market.vxtest, 'vxtest') },
  };
}
