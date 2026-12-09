export type RaceId = 'test' | 'lint' | 'fmt' | 'load';

/** One side of a measured pair: a published record of history.jsonl, or one tool of a published CI run. */
export type RaceSide = { id: string; tool: string; version: string | null; s: number; cpu: number | null; runs: number | null; preliminary: boolean; legacy: boolean };

/** A CI run published as a whole, not as records of history.jsonl: its run id and the committed file that holds its data. */
export type RunSource = { run: string; data: string };

/** A measured vxc record and the peer record it names as its baseline, or both sides of one repository of a published CI run (source). */
export type Measured = { ours: RaceSide; peer: RaceSide; ratio: number | null; commit: string | null; mode: string | null; source?: RunSource };

/** One comparison of a tab: the scenario it stands for, on one corpus, or null while it is being measured; remeasuring when its only records are of an older binary or peer. */
export type RacePair = { setup: string; corpus: string | null; cpu: string; ours: string; peer: string; measured: Measured | null; remeasuring: boolean };

export type RaceTab = { id: RaceId; tool: string; pairs: RacePair[] };

/** One recorded way to run a step of a pipeline, as the savings calculator offers it. */
export type SavingOption = { id: string; label: string; corpus: string; cpu: string; measured: Measured };

/** A pipeline step and the scenarios recorded on the current binary it can be costed with, the first the default; remeasuring when older records exist. */
export type SavingStep = { id: 'lint' | 'test' | 'fmt'; tool: string; peer: string; options: SavingOption[]; remeasuring: boolean };

export type Savings = { steps: SavingStep[]; usdPerMinute: number; priceSource: string; wattsPerCpu: number };

export type Team = { engineers: number; prsPerDay: number; runsPerPr: number; deploysPerDay: number; days: number; usdPerMinute: number };

export const defaultTeam: Omit<Team, 'usdPerMinute'> = { engineers: 100, prsPerDay: 1.5, runsPerPr: 4, deploysPerDay: 20, days: 21 };

export type Projection = { pipelines: number; prRuns: number; wallSaved: number; cpuSaved: number; ciMinutes: number; usd: number; waitHours: number; cpuHours: number; kwh: number };

/** A month of the team's pipelines costed with the chosen recorded scenarios: every step runs once per pipeline, one after another, and the author waits on each PR run. */
export function project(team: Team, chosen: Measured[], wattsPerCpu: number): Projection {
  const prRuns = team.engineers * team.prsPerDay * team.runsPerPr * team.days;
  const pipelines = prRuns + team.deploysPerDay * team.days;
  const wallSaved = chosen.reduce((sum, m) => sum + Math.max(0, m.peer.s - m.ours.s), 0);
  const cpuSaved = chosen.reduce((sum, m) => sum + Math.max(0, (m.peer.cpu ?? 0) - (m.ours.cpu ?? 0)), 0);
  const ciMinutes = (pipelines * wallSaved) / 60;
  const cpuHours = (pipelines * cpuSaved) / 3600;
  return { pipelines, prRuns, wallSaved, cpuSaved, ciMinutes, usd: ciMinutes * team.usdPerMinute, waitHours: (prRuns * wallSaved) / 3600, cpuHours, kwh: (cpuHours * wattsPerCpu) / 1000 };
}
