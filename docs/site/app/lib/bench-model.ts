import type { Refs } from './corpora.ts';
export type Scenario = 'warm' | 'cold';

export type Measure = { s: number | null; cpu: number | null; rss: number | null; runs?: number | null };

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

export type Interval = { corpus: string; session: string; runs: number; ratio: number; lo: number; hi: number };

export type Parity = { corpus: string; rule: string; reference: string; ours: number; theirs: number };

export type Point = { session: string; date: string; s: number };

export type Series = { corpus: string; rules: string; points: Point[] };

export type Tactic = { name: string; status: string; before: string; after: string; why: string };

export type Feature = { feature: string; peers: string; status: string };

export type Peer = { tool: string; approach: string; numbers: string; license: string; source: string };

export type Market = { completeness: Feature[]; landscape: Peer[]; peers: FormatPeer[] };

export type Range = { lo: number; hi: number; corpora?: number } | null;

export type Target = { metric: string; min: number; scope: string; measured: number | null; corpora: number; met: boolean; gap: number | null; why: string };

export type Verdict = {
  tool: string;
  peer: string;
  peerVersion?: string | null;
  work: string;
  status: 'measured' | 'partial' | 're-measuring' | 'pending';
  sameResult: { proof: string; corpora: string[]; counts?: { corpus: string; ours: number; peer: number }[] | null; conformanceScenarios?: number | null } | null;
  more: string[];
  less: string[];
  speed: { warm: Range; cold: Range; rerun: Range; ci95: Range; p: number | null } | null;
  cpu: Range;
  ram: Range;
  earlier?: { session: string; date: string; warm: Range; cold: Range; rerun: Range; cpu: Range; ram: Range } | null;
  targets: Target[];
  floor?: { min: number; red: number; unmeasured: number };
};

export type UseCaseRow = {
  id: string;
  useCase: string;
  corpus: string;
  scope: string;
  mode: string;
  tool: string;
  incumbent: string;
  status: string;
  runs: number;
  incumbentWallS: number | null;
  vxcWallS: number | null;
  incumbentCpuS?: number | null;
  vxcCpuS?: number | null;
  incumbentRssMB?: number | null;
  vxcRssMB?: number | null;
  wallRatio: number | null;
  wallRatioCI95?: [number, number] | null;
  pValue?: number | null;
  pBelow?: boolean;
  cpuRatio?: number | null;
  findings?: number | null;
  parityDifferences?: number | null;
  prs?: { parity?: boolean }[];
  session?: string;
  unbacked?: string;
  invalid?: string;
};

export type CaseRow = {
  scenario: string;
  corpus: string;
  peer: string;
  peerVersion?: string;
  pending: boolean;
  runs?: number;
  findings?: number | null;
  peer_s?: number;
  vxlint_s?: number;
  ratio?: number;
  ratio_ci95?: [number, number] | null;
  p?: number | null;
  p_holm?: number | null;
  peer_rss_mb?: number;
  vxlint_rss_mb?: number;
  peer_cpu_s?: number;
  vxlint_cpu_s?: number;
  session?: string;
  coldDefinition?: string;
  unbacked?: string;
  invalid?: string;
  /** For a combined case, the position of the case this row comes from; null otherwise. */
  source?: number | null;
};

export type CaseParity = { note: string | null; rows: { corpus: string; peer: string; findings: number; identical: boolean }[] };

export type Case = {
  id: string;
  name: string;
  description: string;
  rules: { vxlint: string[]; peer: string[] };
  peers: { tool: string; version: string; config: string }[];
  parity: CaseParity;
  corpora: string[];
  scenarios: string[];
  maxRatio?: number | null;
  rows: CaseRow[];
};

import type { RankTool, ToolRank } from './tool-ranks.ts';

export type Bench = {
  ranks: Record<RankTool, ToolRank>;
  verdicts: Verdict[];
  usecases: { session: string; scope: string; rows: UseCaseRow[] } | null;
  cases: Case[];
  machine: string;
  versions: string;
  corpora: Corpus[];
  refs: Refs;
  intervals: Interval[];
  parity: Parity[];
  evolution: Series[];
  tactics: Tactic[];
  market: Record<'vxlint' | 'vxfmt' | 'vxtest', Market>;
};

/** Fields shared by the tool cards and parity table on the home page. */
export type ParityVerdict = Pick<Verdict, 'tool' | 'peer' | 'peerVersion' | 'status' | 'sameResult'>;

/** Results used by the vxlint benchmark tabs, including views opened after hydration. */
export type BenchViewData = Pick<Bench, 'cases' | 'corpora' | 'refs' | 'machine' | 'intervals' | 'parity' | 'evolution' | 'tactics'> & {
  market: { vxlint: Pick<Market, 'completeness' | 'landscape'> };
};

/** Whether a verdict's same result is proven: a parity proof exists and the pair is measured or partly measured. */
export const proven = (v: ParityVerdict) => v.sameResult !== null && v.status !== 'pending';

/** Baseline time over our time, when both were measured in the same scenario. */
export function speedup(group: BenchGroup, scenario: Scenario): number | null {
  const ours = group.rows.find((r) => r.ours)?.[scenario].s;
  const base = group.rows.find((r) => !r.ours)?.[scenario].s;
  return ours && base ? base / ours : null;
}
