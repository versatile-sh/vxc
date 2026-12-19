import { createHash } from 'node:crypto';
import { existsSync, readFileSync } from 'node:fs';
import { join } from 'node:path';
import { z } from 'zod';
import { isToolShown } from '../../src/visibility.ts';
import { benchmarksDir, internal } from './bench.ts';
import type { Bench } from './bench-model.ts';
import { deriveEconomics, gridFileSchema, pctBetter, rowKey, summarySchema, type Backing, type Grid, type GridRow, type Prices, type RowInput, type Summary } from './grid-model.ts';
import { caseRegistry } from './grid-registry.ts';
import { currentFor, type IsCurrent } from './current.ts';


const typedPeer = /\b(golangci-lint|staticcheck|go vet)\b/i;

const oursTools = new Set(['vxlint', 'gvlint']);

/** One line of docs/benchmarks/history.jsonl with its id, the first 10 hex digits of the SHA-256 of the line. */
export type Rec = {
  id: string;
  session: string;
  tool: string;
  corpus: string;
  mode: string;
  runs: number | null;
  median_s: number | null;
  cpu_s: number | null;
  rss_mb: number | null;
  findings: number | null;
  ratio: number | null;
  note: string;
  vxlint_commit?: string;
  gvlint_commit?: string;
  v?: number;
  binary_sha256?: string;
  peer_sha256?: string;
  cache?: string;
  env?: { load1_before: number; load1_after: number };
  corrects?: string[];
  invalid?: boolean;
};

export type Records = { byId: Map<string, Rec>; invalid: Set<string> };

/** Reads history.jsonl: every record by id, and the ids that a correction marks invalid. */
export function readRecords(dir: string): Records {
  const byId = new Map<string, Rec>();
  const invalid = new Set<string>();
  for (const line of readFileSync(join(dir, 'history.jsonl'), 'utf8').split('\n').filter(Boolean)) {
    const rec = { ...(JSON.parse(line) as Rec), id: createHash('sha256').update(line).digest('hex').slice(0, 10) };
    byId.set(rec.id, rec);
    if (rec.invalid) for (const id of rec.corrects ?? []) invalid.add(id);
  }
  return { byId, invalid };
}

const commitOf = (r: Rec | undefined) => r?.vxlint_commit || r?.gvlint_commit || null;

const backingOf = (ours: Rec | undefined, peer: Rec | undefined): Backing => (!ours || !peer ? 'unbacked' : (ours.v ?? 1) >= 2 && (peer.v ?? 1) >= 2 ? 'recorded' : 'legacy');

const loadOf = (r: Rec | undefined) => (r?.env ? `load average ${r.env.load1_before} before, ${r.env.load1_after} after` : null);

type Numbers = { wall: GridRow['wall_s']; cpu: GridRow['cpu_s']; rss: GridRow['rss_mb']; n: number; ratio: number | null; findings: number | null };

/** The numbers of a pair of records, or null when either record lacks one. */
function numbersOf(ours: Rec | undefined, peer: Rec | undefined): Numbers | null {
  if (!ours || !peer || ours.median_s == null || peer.median_s == null || ours.cpu_s == null || peer.cpu_s == null || ours.rss_mb == null || peer.rss_mb == null) return null;
  const n = Math.min(ours.runs ?? 0, peer.runs ?? 0);
  if (!n) return null;
  return { wall: { ours: ours.median_s, peer: peer.median_s }, cpu: { ours: ours.cpu_s, peer: peer.cpu_s }, rss: { ours: ours.rss_mb, peer: peer.rss_mb }, n, ratio: ours.ratio ?? null, findings: ours.findings ?? peer.findings ?? null };
}

type Draft = Omit<GridRow, 'rank'>;

type Base = Pick<RowInput, 'id' | 'tool' | 'tier' | 'peer_tier' | 'use_case' | 'case' | 'scope' | 'corpus' | 'corpus_commit' | 'mode' | 'peer' | 'peer_version' | 'equal_output' | 'findings' | 'prelim' | 'cache'>;

function pairRank(rows: Draft[]): GridRow[] {
  return rows.map((r) => {
    const set = rows.filter((x) => x.case === r.case && x.corpus === r.corpus && x.mode === r.mode && x.scope === r.scope);
    return { ...r, rank: { place: 1 + set.filter((x) => x.wall_s.peer < r.wall_s.ours).length, of: 1 + set.length } };
  });
}

type Fallback = { wall: GridRow['wall_s']; cpu: GridRow['cpu_s']; rss: GridRow['rss_mb']; n: number; ratio: number | null };

/** The measured comparisons the benchmark data holds, as grid rows whose numbers are read from history.jsonl: the same-work cases and the use cases. A row whose records a correction marks invalid is left out; a row with no record keeps the data.json numbers and says so. */
export function rowsFromBench(bench: Bench, usdPerMinute: number, records: Records): GridRow[] {
  const pin = new Map(bench.corpora.map((c) => [c.id, c.pin]));
  const version = new Map(bench.cases.flatMap((c) => c.peers).map((p) => [p.tool, p.version]));
  const all = [...records.byId.values()];
  const find = (f: (r: Rec) => boolean) => all.filter(f).at(-1);
  const out: Draft[] = [];
  const push = (base: Base, ours: Rec | undefined, peer: Rec | undefined, fallback: Fallback, unbacked: string | undefined) => {
    if ((ours && records.invalid.has(ours.id)) || (peer && records.invalid.has(peer.id))) return;
    const nums = numbersOf(ours, peer);
    const used = nums ?? { ...fallback, findings: base.findings };
    const ratio = nums ? nums.ratio ?? fallback.ratio : fallback.ratio;
    out.push({
      ...base,
      wall_s: used.wall,
      cpu_s: used.cpu,
      rss_mb: used.rss,
      n: used.n,
      ratio,
      pct_better: ratio == null ? null : pctBetter(ratio),
      findings: used.findings ?? base.findings,
      records: { ours: nums ? ours!.id : null, peer: nums ? peer!.id : null },
      unbacked: nums ? null : (unbacked ?? 'no record of history.jsonl matches this row'),
      backing: nums ? backingOf(ours, peer) : 'unbacked',
      binary_sha256: nums ? ours?.binary_sha256 ?? null : null,
      peer_sha256: nums ? peer?.peer_sha256 ?? null : null,
      binary_commit: commitOf(ours),
      load: loadOf(ours),
      economics: deriveEconomics(used.wall, used.cpu, usdPerMinute),
    });
  };
  for (const c of bench.cases)
    for (const r of c.rows) {
      if (r.pending || r.source || r.invalid || r.ratio == null || r.peer_s == null || r.vxlint_s == null || r.peer_cpu_s == null || r.vxlint_cpu_s == null || r.peer_rss_mb == null || r.vxlint_rss_mb == null || !r.runs) continue;
      const mode = r.scenario === 'warm' ? 'warm' : 'cold';
      const ours = find((x) => x.session === r.session && oursTools.has(x.tool) && x.corpus === r.corpus && x.mode === mode && !x.corrects);
      const peer = find((x) => x.session === r.session && x.tool === r.peer && x.corpus === r.corpus && x.mode === mode && !x.corrects);
      const parity = c.parity.rows.find((p) => p.corpus === r.corpus && p.peer.includes(r.peer));
      push(
        {
          id: `${c.id}:${r.corpus}:${mode}:${r.peer}`,
          tool: 'vxlint',
          tier: 'S',
          peer_tier: typedPeer.test(r.peer) ? 'T' : 'S',
          use_case: 'rules',
          case: c.id,
          scope: null,
          corpus: r.corpus,
          corpus_commit: pin.get(r.corpus) ?? null,
          mode,
          peer: r.peer,
          peer_version: r.peerVersion ?? null,
          equal_output: parity ? parity.identical : null,
          findings: parity?.findings ?? r.findings ?? null,
          prelim: false,
          cache: peer?.cache ?? r.coldDefinition ?? null,
        },
        ours,
        peer,
        { wall: { ours: r.vxlint_s, peer: r.peer_s }, cpu: { ours: r.vxlint_cpu_s, peer: r.peer_cpu_s }, rss: { ours: r.vxlint_rss_mb, peer: r.peer_rss_mb }, n: r.runs, ratio: r.ratio },
        r.unbacked,
      );
    }
  const session = bench.usecases?.session;
  for (const r of bench.usecases?.rows ?? []) {
    if (r.status !== 'measured' || r.invalid || r.incumbentWallS == null || r.vxcWallS == null || r.incumbentCpuS == null || r.vxcCpuS == null || r.incumbentRssMB == null || r.vxcRssMB == null) continue;
    const mode = r.mode === 'restored' ? 'cached' : r.mode === 'cold' ? 'cold' : 'warm';
    const at = (x: Rec) => x.session === (r.session ?? session) && x.corpus === r.corpus && x.mode === mode && x.note.includes(r.scope) && !x.corrects;
    const ours = r.unbacked ? undefined : find((x) => oursTools.has(x.tool) && at(x));
    const peer = r.unbacked ? undefined : find((x) => x.tool === r.incumbent && at(x));
    push(
      {
        id: r.id,
        tool: r.tool,
        tier: 'S',
        peer_tier: typedPeer.test(r.incumbent) ? 'T' : 'S',
        use_case: r.useCase,
        case: r.useCase,
        scope: r.scope,
        corpus: r.corpus,
        corpus_commit: pin.get(r.corpus) ?? null,
        mode,
        peer: r.incumbent,
        peer_version: version.get(r.incumbent) ?? null,
        equal_output: r.parityDifferences != null ? r.parityDifferences === 0 : r.prs?.length ? r.prs.every((p) => p.parity === true) : null,
        findings: r.findings ?? null,
        prelim: false,
        cache: null,
      },
      ours,
      peer,
      { wall: { ours: r.vxcWallS, peer: r.incumbentWallS }, cpu: { ours: r.vxcCpuS, peer: r.incumbentCpuS }, rss: { ours: r.vxcRssMB, peer: r.incumbentRssMB }, n: r.runs, ratio: r.wallRatio },
      r.unbacked,
    );
  }
  return pairRank(out);
}

type Extras = {
  usecases?: {
    session: string;
    prices?: { githubLinux4Core?: { usdPerMinute: number; url: string; accessed: string } };
    assumptions?: { prsPerMonth: number };
    projections?: { id: string; basis: string; unbacked?: string; runnerMinutes: { incumbent: number; vxc: number }; githubUsdStepMinutes: { incumbent: number; vxc: number } }[];
    pending?: { tool: string; status: string }[];
  };
};

/** The partial summary the published projections support: vxlint against golangci-lint on the pull-request CI replay with caches restored, only while its basis row is shown (current records); the tools that do not ship are listed as missing, and the projection's own unbacked reason travels with it. */
export function summaryFromProjections(data: Extras, bench: Bench, shown: Set<string>): Summary | null {
  const u = data.usecases;
  const projection = u?.projections?.find((p) => p.id === 'per-1000-prs-uc2-prometheus-restored');
  const basis = bench.usecases?.rows.find((r) => r.id === projection?.basis);
  if (!u || !projection || !basis || !shown.has(basis.id) || basis.incumbentCpuS == null || basis.vxcCpuS == null) return null;
  return {
    scope: { en: 'vxlint against golangci-lint on the pull-request CI replay of prometheus, caches restored from main, 1,000 pull requests a month', 'pt-br': 'vxlint contra golangci-lint no replay de CI de pull request do prometheus, caches restaurados da main, 1.000 pull requests por mês' },
    covers: ['vxlint'],
    missing: (u.pending ?? []).filter((p) => p.status === 'not shipped' && isToolShown(p.tool)).map((p) => p.tool),
    chain: [basis.incumbent],
    runs_per_month: u.assumptions?.prsPerMonth ?? 1000,
    cpu_s_per_run: { ours: basis.vxcCpuS, peer: basis.incumbentCpuS },
    ci_min_per_month: { ours: projection.runnerMinutes.vxc, peer: projection.runnerMinutes.incumbent },
    usd_per_month: { ours: projection.githubUsdStepMinutes.vxc, peer: projection.githubUsdStepMinutes.incumbent },
    unbacked: projection.unbacked ?? basis.unbacked ?? null,
    method: { n: basis.runs, cache: 'caches restored from main before every run', load: null, binary_commit: null, corpus_commit: bench.corpora.find((c) => c.id === basis.corpus)?.pin ?? null, session: u.session },
  };
}

const near = (a: number, b: number) => Math.abs(a - b) <= 1e-9 + 1e-6 * Math.abs(b);

/** Fills a row of grid.json from the records it cites: it throws when an id is unknown or a number differs from its record, returns null when a record is invalid, and takes the commit, hashes and load from the records. */
export function backRow(row: RowInput, records: Records): GridRow | null {
  const ours = row.records.ours ? records.byId.get(row.records.ours) : undefined;
  const peer = row.records.peer ? records.byId.get(row.records.peer) : undefined;
  for (const [side, id, rec] of [['ours', row.records.ours, ours], ['peer', row.records.peer, peer]] as const) if (id && !rec) throw new Error(`grid.json row ${row.id} cites ${side} record ${id}, which is not in history.jsonl`);
  if ((ours && records.invalid.has(ours.id)) || (peer && records.invalid.has(peer.id))) return null;
  const nums = numbersOf(ours, peer);
  if (nums) {
    const same = near(nums.wall.ours, row.wall_s.ours) && near(nums.wall.peer, row.wall_s.peer) && near(nums.cpu.ours, row.cpu_s.ours) && near(nums.cpu.peer, row.cpu_s.peer) && near(nums.rss.ours, row.rss_mb.ours) && near(nums.rss.peer, row.rss_mb.peer);
    if (!same) throw new Error(`grid.json row ${row.id} does not match its records ${row.records.ours} and ${row.records.peer}: wall, cpu and rss must be their medians`);
  }
  return { ...row, backing: backingOf(ours, peer), binary_sha256: ours?.binary_sha256 ?? null, peer_sha256: peer?.peer_sha256 ?? null, binary_commit: row.binary_commit ?? commitOf(ours), load: row.load ?? loadOf(ours) };
}

/** Reads docs/benchmarks/grid.json when it exists, throwing with the path of the first invalid field; the file is the contract the measurement writes. */
export function readGridFile(dir: string) {
  const file = join(dir, 'grid.json');
  if (!existsSync(file)) return null;
  const parsed = gridFileSchema.safeParse(JSON.parse(readFileSync(file, 'utf8')));
  if (!parsed.success) throw new Error(`${file} does not match the grid schema:\n${z.prettifyError(parsed.error)}`);
  if (internal.test(JSON.stringify([parsed.data.cases, parsed.data.summary]))) throw new Error(`${file} names an internal tool in its cases or summary`);
  return parsed.data;
}

/** The grid of the benchmark page: today's measured comparisons read from history.jsonl through the benchmark data, then the rows of grid.json, which win on the same case, repository, mode, peer and scope. Only rows whose two records are current show; the others are counted as re-measuring, and a record that a correction marks invalid never shows. */
export function loadGrid(bench: Bench, dir: string = benchmarksDir(), now: IsCurrent = currentFor(dir)): Grid {
  const data = JSON.parse(readFileSync(join(dir, 'src/data.json'), 'utf8')) as Extras;
  const records = readRecords(dir);
  const price = data.usecases?.prices?.githubLinux4Core;
  const file = readGridFile(dir);
  const prices: Prices = file?.prices ?? { usd_per_ci_minute: price?.usdPerMinute ?? 0.012, source: price?.url ?? 'https://docs.github.com/en/billing/reference/actions-runner-pricing', accessed: price?.accessed ?? '2026-11-22' };
  const own = (file?.rows ?? [])
    .filter((r) => !internal.test(JSON.stringify(r)))
    .flatMap((r) => {
      const row = backRow(r, records);
      return row ? [{ ...row, economics: row.economics ?? deriveEconomics(row.wall_s, row.cpu_s, prices.usd_per_ci_minute) }] : [];
    });
  const taken = new Set(own.map(rowKey));
  const all = [...rowsFromBench(bench, prices.usd_per_ci_minute, records).filter((r) => !taken.has(rowKey(r))), ...own];
  const isNow = (id: string | null) => {
    const rec = id ? records.byId.get(id) : undefined;
    return rec !== undefined && now(rec);
  };
  const rows = all.filter((r) => isToolShown(r.tool) && isNow(r.records.ours) && isNow(r.records.peer));
  const summary = file?.summary ?? summaryFromProjections(data, bench, new Set(rows.map((r) => r.id)));
  return { rows, remeasuring: all.length - rows.length, cases: { ...caseRegistry, ...(file?.cases ?? {}) }, summary: summary ? summarySchema.parse(summary) : null, prices };
}
