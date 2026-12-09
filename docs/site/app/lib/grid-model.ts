import { z } from 'zod';

export const tiers = ['S', 'T'] as const;

/** vxc's target ratio against every peer in every scenario; the grid draws it on each bar and marks the ratios below it. */
export const floorRatio = 10;
export const modes = ['warm', 'cold', 'cached'] as const;

const text = z.strictObject({ en: z.string().min(1), 'pt-br': z.string().min(1) });

/** A measurement of the same thing on both sides; ours is vxc, peer is the established tool. */
const pair = z.strictObject({ ours: z.number().positive(), peer: z.number().positive() });

const recordId = z.string().regex(/^[0-9a-f]{10}$/, 'a record id is the first 10 hex digits of the SHA-256 of its history.jsonl line');

const economics = z.strictObject({
  cpu_saved_s: z.number().describe('CPU seconds the peer spends beyond vxc in one run'),
  ci_min_saved_1k: z.number().describe('runner minutes saved per 1,000 runs, from wall time'),
  usd_saved_1k: z.number().describe('USD saved per 1,000 runs at prices.usd_per_ci_minute'),
});

/** One comparison of vxc against one peer on one repository, case and mode, with the records of docs/benchmarks/history.jsonl its numbers come from. ratio is the peer's wall time over vxc's (above 1 means vxc is faster); pct_better is 100 * (1 - 1/ratio); both are null together when no ratio may be published (too few runs). */
export const rowSchema = z
  .strictObject({
    id: z.string().min(1),
    tool: z.string().min(1).describe('the vxc tool measured: vxlint, vxfmt, vxtest, kit/load, vxc_parser'),
    tier: z.enum(tiers).describe('S: the work needs syntax only; T: it needs types'),
    peer_tier: z.enum(tiers).describe('S: the peer reads syntax; T: the peer type-checks'),
    use_case: z.string().min(1),
    case: z.string().min(1).describe('key of the explanation card in cases'),
    scope: z.string().nullable(),
    corpus: z.string().min(1),
    corpus_commit: z.string().nullable(),
    records: z.strictObject({ ours: recordId.nullable(), peer: recordId.nullable() }),
    unbacked: z.string().nullable().describe('why the numbers have no record in history.jsonl; null when records names both'),
    mode: z.enum(modes),
    peer: z.string().min(1),
    peer_version: z.string().nullable(),
    wall_s: pair,
    cpu_s: pair,
    rss_mb: pair,
    ratio: z.number().positive().nullable(),
    pct_better: z.number().nullable(),
    rank: z.strictObject({ place: z.number().int().positive(), of: z.number().int().min(2) }),
    n: z.number().int().positive(),
    equal_output: z.boolean().nullable().describe('true: the findings of both sides were compared line by line and match; null: not checked'),
    findings: z.number().int().nonnegative().nullable(),
    binary_commit: z.string().nullable(),
    prelim: z.boolean(),
    cache: z.string().nullable(),
    load: z.string().nullable().describe('machine load while the run was timed, as text'),
    economics: economics.optional(),
  })
  .refine((r) => !(r.tier === 'T' && r.peer_tier === 'S'), { message: 'a typed rule cannot be compared with a syntactic peer' })
  .refine((r) => r.unbacked !== null || (r.records.ours !== null && r.records.peer !== null), { message: 'records names both sides or unbacked says why not' })
  .refine((r) => r.rank.place <= r.rank.of, { message: 'rank.place is above rank.of' })
  .refine((r) => (r.ratio === null) === (r.pct_better === null), { message: 'ratio and pct_better are both null or both set' })
  .refine((r) => r.ratio === null || r.pct_better === null || Math.abs(r.pct_better - pctBetter(r.ratio)) <= 0.5, { message: 'pct_better is not 100 * (1 - 1/ratio) within 0.5' });

export type RowInput = z.infer<typeof rowSchema>;

/** How a row's numbers are backed: recorded (both records are format 2 and can be run again), legacy (records without binary hash, scenario or pins) or unbacked (no record; on the re-measure list). */
export type Backing = 'recorded' | 'legacy' | 'unbacked';

/** A row as the page shows it: the input plus what the loader reads from its records. */
export type GridRow = RowInput & { backing: Backing; binary_sha256: string | null; peer_sha256: string | null };

/** The explanation card of a case, in both languages; example holds the lines the rule flags. */
export const caseInfoSchema = z.strictObject({
  title: text,
  about: text.describe('what the case measures, one sentence'),
  finds: text.describe('what the rule finds'),
  example: z.array(z.strictObject({ code: z.string().min(1), rule: z.string().min(1) })).max(4),
  peer: text.describe('who the peer is and why it is the reference'),
  identical: text.describe('what is identical on both sides: rule, config'),
  takeaway: text.optional().describe('one line; the page computes one from the rows when absent'),
});

export type CaseInfo = z.infer<typeof caseInfoSchema>;

const method = z.strictObject({
  n: z.number().int().positive(),
  cache: z.string().nullable(),
  load: z.string().nullable(),
  binary_commit: z.string().nullable(),
  corpus_commit: z.string().nullable(),
  session: z.string().nullable(),
});

export type Method = z.infer<typeof method>;

/** The whole SDK against the chain of peers it replaces, for one scenario; covers lists the vxc tools in it and missing those not measured yet. */
export const summarySchema = z.strictObject({
  scope: text,
  covers: z.array(z.string()),
  missing: z.array(z.string()),
  chain: z.array(z.string()).describe('the peers vxc replaces in this scenario'),
  runs_per_month: z.number().int().positive(),
  cpu_s_per_run: pair,
  ci_min_per_month: pair,
  usd_per_month: pair,
  unbacked: z.string().nullable().describe('why the figures have no record in history.jsonl; null when they do'),
  method,
});

export type Summary = z.infer<typeof summarySchema>;

const prices = z.strictObject({ usd_per_ci_minute: z.number().positive(), source: z.string().min(1), accessed: z.string().min(1) });

export type Prices = z.infer<typeof prices>;

/** The file docs/benchmarks/grid.json: schema 1. rows is empty until a measurement lands; summary and cases are optional. */
export const gridFileSchema = z.strictObject({
  schema: z.literal(1),
  generated: z.string().min(1),
  prices,
  rows: z.array(rowSchema),
  cases: z.record(z.string(), caseInfoSchema).optional(),
  summary: summarySchema.optional(),
});

export type GridFile = z.infer<typeof gridFileSchema>;

/** The grid as the page shows it: only rows backed by current records; remeasuring counts the rows whose records are older or missing. */
export type Grid = { rows: GridRow[]; remeasuring: number; cases: Record<string, CaseInfo>; summary: Summary | null; prices: Prices };

/** The share of the peer's time that vxc saves, in percent: 100 * (1 - 1/ratio), negative when vxc is slower. */
export function pctBetter(ratio: number): number {
  return 100 * (1 - 1 / ratio);
}

/** The runner minutes and USD of 1,000 runs, and the CPU seconds of one, that the peer spends beyond vxc. */
export function deriveEconomics(wall: GridRow['wall_s'], cpu: GridRow['cpu_s'], usdPerMinute: number): NonNullable<GridRow['economics']> {
  const minutes = (1000 * (wall.peer - wall.ours)) / 60;
  return { cpu_saved_s: cpu.peer - cpu.ours, ci_min_saved_1k: minutes, usd_saved_1k: minutes * usdPerMinute };
}

export type GridGroup = 'syntactic' | 'typed' | 'types-unneeded';

export const groupOrder: readonly GridGroup[] = ['syntactic', 'typed', 'types-unneeded'];

/** Tier S against a syntactic peer, tier T against a typed peer, or tier S against a peer that type-checks for nothing. */
export function groupOf(row: Pick<GridRow, 'tier' | 'peer_tier'>): GridGroup {
  if (row.tier === row.peer_tier) return row.tier === 'S' ? 'syntactic' : 'typed';
  return 'types-unneeded';
}

export const rowKey = (r: Pick<GridRow, 'case' | 'corpus' | 'mode' | 'peer' | 'scope'>) => [r.case, r.corpus, r.mode, r.peer, r.scope ?? ''].join('|');

export type SortKey = 'corpus' | 'peer' | 'latency' | 'cpu' | 'rss' | 'ratio' | 'pct' | 'rank' | 'n' | 'equal' | 'saved' | 'record';
export type OrderKey = SortKey | 'tool' | 'scenario';
export type Sort = { key: OrderKey; dir: 'asc' | 'desc' };

export const sortKeys: readonly SortKey[] = ['corpus', 'peer', 'latency', 'cpu', 'rss', 'ratio', 'pct', 'rank', 'n', 'equal', 'saved', 'record'];
export const orderKeys: readonly OrderKey[] = [...sortKeys, 'tool', 'scenario'];

/** The orders the sort bar of the page offers. */
export const barOrders = ['ratio', 'tool', 'scenario'] as const satisfies readonly OrderKey[];

const caseOrders: readonly OrderKey[] = ['tool', 'scenario'];
export const defaultSort: Sort = { key: 'ratio', dir: 'desc' };

/** The direction a first click on a column sorts in. */
export const firstDirection: Record<OrderKey, Sort['dir']> = { corpus: 'asc', peer: 'asc', latency: 'asc', cpu: 'asc', rss: 'asc', ratio: 'desc', pct: 'desc', rank: 'asc', n: 'desc', equal: 'desc', saved: 'desc', record: 'asc', tool: 'asc', scenario: 'asc' };

/** True when the sort is the page's default: fastest first. */
export const isFastestFirst = (sort: Sort) => sort.key === defaultSort.key && sort.dir === defaultSort.dir;

const backingOrder: readonly Backing[] = ['recorded', 'legacy', 'unbacked'];

type Value = number | string | null;

function sortValue(r: GridRow, key: OrderKey): Value {
  switch (key) {
    case 'tool': return r.tool;
    case 'scenario': return modes.indexOf(r.mode);
    case 'corpus': return r.corpus;
    case 'peer': return r.peer;
    case 'latency': return r.wall_s.ours;
    case 'cpu': return r.cpu_s.ours;
    case 'rss': return r.rss_mb.ours;
    case 'ratio': return r.ratio;
    case 'pct': return r.pct_better;
    case 'rank': return r.rank.place;
    case 'n': return r.n;
    case 'equal': return r.equal_output === null ? null : Number(r.equal_output);
    case 'saved': return r.economics?.usd_saved_1k ?? null;
    case 'record': return backingOrder.indexOf(r.backing);
  }
}

function compare(a: Value, b: Value, sign: 1 | -1): number {
  if (a === null || b === null) return a === b ? 0 : a === null ? 1 : -1;
  const by = typeof a === 'string' ? a.localeCompare(b as string) : a - (b as number);
  return by * sign;
}

const signOf = (sort: Sort): 1 | -1 => (sort.dir === 'asc' ? 1 : -1);

/** The rows ordered by one key; rows with no value for it go last in either direction. Ties keep their order, except under tool and scenario, where the faster row comes first. */
export function sortRows(rows: readonly GridRow[], sort: Sort): GridRow[] {
  const sign = signOf(sort);
  const faster = sort.key === 'tool' || sort.key === 'scenario';
  return rows
    .map((row, index) => ({ row, index, value: sortValue(row, sort.key) }))
    .sort((a, b) => compare(a.value, b.value, sign) || (faster ? compare(a.row.ratio, b.row.ratio, -1) : 0) || a.index - b.index)
    .map((x) => x.row);
}

export type Filters = { tool: string; tier: string; useCase: string; corpus: string; mode: string };
export const noFilters: Filters = { tool: 'all', tier: 'all', useCase: 'all', corpus: 'all', mode: 'all' };

export function filterRows(rows: readonly GridRow[], f: Filters): GridRow[] {
  return rows.filter(
    (r) => (f.tool === 'all' || r.tool === f.tool) && (f.tier === 'all' || r.tier === f.tier) && (f.useCase === 'all' || r.use_case === f.useCase) && (f.corpus === 'all' || r.corpus === f.corpus) && (f.mode === 'all' || r.mode === f.mode),
  );
}

export type Block = { group: GridGroup; cases: { id: string; rows: GridRow[] }[] };

/** The rows in their groups and cases, groups in fixed order, rows sorted; empty groups and cases are left out. Cases follow the data's order, except under tool and scenario, where they follow the first row of each. */
export function organize(rows: readonly GridRow[], sort: Sort): Block[] {
  const paged = caseOrders.includes(sort.key);
  return groupOrder.flatMap((group) => {
    const inGroup = rows.filter((r) => groupOf(r) === group);
    const ids = [...new Set(inGroup.map((r) => r.case))];
    const cases = ids.map((id) => ({ id, rows: sortRows(inGroup.filter((r) => r.case === id), sort) }));
    if (paged) cases.sort((a, b) => compare(sortValue(a.rows[0]!, sort.key), sortValue(b.rows[0]!, sort.key), signOf(sort)));
    return cases.length ? [{ group, cases }] : [];
  });
}

const spread = (values: number[]): [number, number] | null => (values.length ? [Math.min(...values), Math.max(...values)] : null);

/** The ranges the one-line takeaway of a case states: times faster, times less CPU and memory, and whether every output matched. */
export function takeaway(rows: readonly GridRow[]) {
  return {
    faster: spread(rows.flatMap((r) => (r.ratio === null ? [] : [r.ratio]))),
    cpu: spread(rows.map((r) => r.cpu_s.peer / r.cpu_s.ours)),
    rss: spread(rows.map((r) => r.rss_mb.peer / r.rss_mb.ours)),
    differ: rows.filter((r) => r.equal_output === false).length,
    unchecked: rows.filter((r) => r.equal_output === null).length,
    tools: [...new Set(rows.map((r) => r.tool))],
    peers: [...new Set(rows.map((r) => r.peer))],
  };
}
