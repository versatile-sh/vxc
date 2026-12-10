import { isToolListed } from '../../src/visibility';
import type { Acceptance, Phase } from './acceptance-model';
import type { RaceTab } from './race-model';
import { type Measure, type Strip, type StripRow, type StripScenario } from './strip';
import { HEADLINES, type Headline } from './headline-bench';

/** One tool of a tab: its name and version, the seconds it took, its peak memory in MiB where the record has one, whether it is ours, how long its bar is (its seconds against the end of the axis, from 0 to 1) and how long it ran against the slowest (0 to 1, the pace of the replay). */
export type HeroBar = { tool: string; version: string | null; seconds: number; rss: number | null; ours: boolean; share: number; real: number };

/** One tab of the hero card: a scenario on one repository, ours first, and the median that the benchmark strip shows for the same tool and scenario. `ram` is whether every bar has a peak memory, so the column shows only when it can show it for each row. */
export type HeroTab = {
  id: string;
  tool: string;
  scenario: StripScenario;
  subject: string;
  bars: HeroBar[];
  ratio: number;
  summary: Measure;
  axis: { max: number; ticks: number[] };
  ram: boolean;
  setup: HeroSetup;
  href: string;
  note?: { en: string; 'pt-br': string };
};

/** How the numbers of a tab were taken: the runner, the runs behind each median and the published run, each null where the record does not say. */
export type HeroSetup = { machine: string | null; vcpus: number | null; runs: number | null; date: string | null; run: string | null; data: string | null; url?: string };

export type HeroCard = { tabs: HeroTab[] };

const STEPS = [1, 2, 2.5, 5];

/** The ticks of a linear seconds axis from zero: round steps (1, 2, 2.5 or 5 powers of ten), at most five of them, the last one at or above max. */
export function secondsAxis(max: number): { max: number; ticks: number[] } {
  if (!(max > 0)) return { max: 1, ticks: [0, 1] };
  const raw = max / 4;
  const power = 10 ** Math.floor(Math.log10(raw));
  const step = (STEPS.find((unit) => unit * power >= raw) ?? 10) * power;
  const count = Math.ceil(max / step - 1e-9);
  return { max: count * step, ticks: Array.from({ length: count + 1 }, (_, index) => Number((index * step).toPrecision(12))) };
}

type Run = Pick<HeroBar, 'tool' | 'version' | 'seconds' | 'rss' | 'ours'>;

/** The bars of a tab from the tools' runs on one seconds axis: a bar is as long as the time it took, so the faster tool has the shorter bar, and the replay runs each at its real pace against the slowest. */
export function barsOf(runs: Run[], axis: { max: number }): HeroBar[] {
  const slowest = Math.max(...runs.map((run) => run.seconds));
  return runs.map((run) => ({ ...run, share: run.seconds / axis.max, real: run.seconds / slowest }));
}

const short = (commit: string) => commit.slice(0, 7);

const tabOf = (id: string, row: StripRow, subject: string, runs: Run[], setup: HeroSetup): HeroTab | null => {
  const axis = secondsAxis(Math.max(...runs.map((run) => run.seconds)));
  const bars = barsOf(runs, axis);
  const peer = bars.find((bar) => !bar.ours);
  const ours = bars.find((bar) => bar.ours);
  if (!row.measure || !peer || !ours || !(ours.seconds > 0)) return null;
  return { id, tool: row.tool, scenario: row.scenario, subject, bars, ratio: peer.seconds / ours.seconds, summary: row.measure, axis, ram: bars.every((bar) => bar.rss !== null && bar.rss > 0), setup, href: row.href };
};

const FAMOUS = ['kubernetes/kubernetes', 'moby/moby', 'golang/go', 'prometheus/prometheus', 'etcd-io/etcd', 'hashicorp/terraform', 'grafana/grafana', 'gohugoio/hugo'];

const fame = (repo: string) => {
  const rank = FAMOUS.indexOf(repo);
  return rank === -1 ? FAMOUS.length : rank;
};

const headline = (acceptance: Acceptance, phase: Phase) =>
  [...acceptance.rows]
    .filter((row) => row.cells[phase].wall.ratio > 0 && row.cells[phase].wall.peer > 0 && row.cells[phase].wall.ours > 0)
    .sort((a, b) => fame(a.repo) - fame(b.repo) || b.cells[phase].wall.ratio - a.cells[phase].wall.ratio || a.repo.localeCompare(b.repo))[0];

const acceptanceTabs = (acceptance: Acceptance, strip: Strip): HeroTab[] =>
  strip.rows
    .filter((row) => row.tool === 'vxlint' && row.measure && row.scenario === 'cold')
    .flatMap((row) => {
      const phase = row.scenario as Phase;
      const repo = headline(acceptance, phase);
      if (!repo) return [];
      const wall = repo.cells[phase].wall;
      const tab = tabOf(`${row.tool}-${phase}`, row, repo.repo, [
        { tool: row.tool, version: short(acceptance.run.vxc), seconds: wall.ours, rss: repo.cells[phase].mem.ours, ours: true },
        { tool: row.peer, version: row.version, seconds: wall.peer, rss: repo.cells[phase].mem.peer, ours: false },
      ], { machine: null, vcpus: acceptance.run.vcpus, runs: acceptance.run.waves, date: acceptance.run.date, run: acceptance.run.id, data: acceptance.run.data });
      return tab ? [tab] : [];
    });

/** The tab of one published headline: the tool against its peer where it wins by the most. */
export function headlineTab(h: Headline): HeroTab | null {
  const ratio = h.theirs / h.ours;
  const row: StripRow = { tool: h.tool, scenario: h.scenario, peer: h.peer, version: null, measure: { median: ratio, lo: ratio, hi: ratio, repos: 1 }, href: h.href };
  const tab = tabOf(h.id, row, h.subject, [
    { tool: h.tool, version: null, seconds: h.ours, rss: null, ours: true },
    { tool: h.peer, version: null, seconds: h.theirs, rss: null, ours: false },
  ], { machine: h.machine, vcpus: null, runs: h.runs, date: null, run: h.run, data: null, url: h.url });
  return tab ? { ...tab, note: h.sub } : null;
}

/** The tabs of the hero card, every number from the benchmark strip's own rows, the records they stand on, or a tool's published run, for listed tools only: a tab exists only where a measure exists, so a tool being measured again has none. */
export function buildHeroCard({ acceptance, strip, race }: { acceptance: Acceptance; strip: Strip; race: RaceTab[] }): HeroCard {
  const headlines = HEADLINES.filter((h) => isToolListed(h.tool)).map(headlineTab).filter((tab): tab is HeroTab => tab !== null);
  return { tabs: [...acceptanceTabs(acceptance, strip), ...headlines] };
}
