export type Scenario = 'warm' | 'cold';

export type Measure = { s: number | null; cpu: number | null; rss: number | null };

export type BenchRow = {
  tool: string;
  work: string;
  ours: boolean;
  findings: number | null;
  warm: Measure;
  cold: Measure;
  status?: string;
};

/** title is a session id of history.jsonl, or other or parser; the page names it. */
export type BenchGroup = { kind: 'same' | 'other' | 'parser'; title: string; source: string; rows: BenchRow[] };

export type Corpus = { id: string; name: string; repo: string; pin: string | null; size: string | null; files: number | null; groups: BenchGroup[] };

export type FormatPeer = { tool: string; why: string };

export type Bench = { machine: string; versions: string; corpora: Corpus[]; formatPeers: FormatPeer[] };

/** Baseline time over our time, when both were measured in the same scenario. */
export function speedup(group: BenchGroup, scenario: Scenario): number | null {
  const ours = group.rows.find((r) => r.ours)?.[scenario].s;
  const base = group.rows.find((r) => !r.ours)?.[scenario].s;
  return ours && base ? base / ours : null;
}
