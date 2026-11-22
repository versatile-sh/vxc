export type RaceId = 'test' | 'lint' | 'fmt' | 'load';

/** One side of a measured pair: a published record of history.jsonl. */
export type RaceSide = { id: string; tool: string; version: string | null; s: number; cpu: number | null; runs: number | null; preliminary: boolean };

/** A vxc record and the peer record it names as its baseline, or null while the pair is being measured. */
export type RacePair = { setup: string; ours: string; peer: string; measured: { ours: RaceSide; peer: RaceSide; ratio: number | null } | null };

export type RaceTab = { id: RaceId; tool: string; corpus: string; commit: string | null; mode: string | null; cpu: string; pairs: RacePair[] };

export type Axis = { end: number; ticks: number[] };

/** A linear axis from zero past max in four or five round steps. */
export function axis(max: number): Axis {
  if (!(max > 0)) return { end: 1, ticks: [0, 1] };
  const raw = max / 4;
  const mag = 10 ** Math.floor(Math.log10(raw));
  const step = [1, 2, 2.5, 5, 10].map((m) => m * mag).find((s) => s >= raw)!;
  const count = Math.ceil(max / step - 1e-9);
  const ticks = Array.from({ length: count + 1 }, (_, i) => Number((i * step).toPrecision(6)));
  return { end: ticks[ticks.length - 1]!, ticks };
}

/** The longest measured wall or CPU time of a tab, which sets its axis. */
export function longest(tab: RaceTab, metric: 's' | 'cpu' = 's'): number {
  return Math.max(0, ...tab.pairs.flatMap((p) => (p.measured ? [p.measured.ours[metric] ?? 0, p.measured.peer[metric] ?? 0] : [])));
}
