import { sections } from '../../src/markdown.ts';

/** One timed tool in a ranking; factor is the published ratio of this peer over our run of the same work, null on our own rows. */
export type RankEntry = { label: string; setup: string; value: number; ours: boolean; factor: number | null };

/** The entries measured on one repository (or commit) in one scenario. */
export type RankTable = { filter: string; scenario: string; note: string | null; entries: RankEntry[] };

/** The rankings of one vxc tool or component, read from docs/benchmarks/results.md; `anchor` is the place of its tables on the benchmarks page, or a whole address where that page leaves them out. */
export type ToolRank = { id: RankTool; ours: string; metric: 'wall' | 'cpu'; preliminary: boolean; anchor: string; scenarios: string[]; filters: string[]; tables: RankTable[]; proof?: { runs: number; tests: number; mismatches: number } | null };

export type RankTool = 'vxfmt' | 'vxtest' | 'parser' | 'resolver';

const num = (cell: string) => {
  const m = /-?\d[\d,]*(?:\.\d+)?/.exec(cell);
  return m ? Number(m[0].replace(/,/g, '')) : NaN;
};

/** The Markdown tables of a text, in order, as rows of trimmed cells without the header and separator. */
export function tables(text: string): { title: string | null; rows: string[][] }[] {
  const out: { title: string | null; rows: string[][] }[] = [];
  let title: string | null = null;
  let current: string[][] | null = null;
  for (const line of text.split('\n')) {
    if (/^<!--.*-->$/.test(line.trim())) continue;
    if (line.startsWith('|')) {
      const cells = line.slice(1, line.endsWith('|') ? -1 : undefined).split('|').map((c) => c.trim());
      if (!current) {
        current = [];
        out.push({ title, rows: current });
        continue;
      }
      if (cells.every((c) => /^:?-+:?$/.test(c))) continue;
      current.push(cells);
      continue;
    }
    current = null;
    const bold = /^\*\*(.+)\*\*$/.exec(line.trim());
    if (bold) title = bold[1]!;
    else if (line.trim()) title = null;
  }
  return out;
}

const section = (results: string, name: string) => {
  const body = sections(results, 2).get(name);
  if (!body) throw new Error(`results.md has no section "${name}"`);
  return body;
};

const add = (list: RankTable[], filter: string, scenario: string, note: string | null, entry: RankEntry) => {
  let t = list.find((x) => x.filter === filter && x.scenario === scenario);
  if (!t) list.push((t = { filter, scenario, note, entries: [] }));
  if (!t.entries.some((e) => e.label === entry.label && e.setup === entry.setup)) t.entries.push(entry);
};

function vxfmt(results: string): ToolRank {
  const body = section(results, 'vxfmt against its peers');
  const scenarios: [string, string][] = [['Warm', 'warm'], ['Cold', 'cold'], ['No-change rerun', 'rerun']];
  const list: RankTable[] = [];
  for (const [heading, scenario] of scenarios) {
    const sub = [...sections(body, 3)].find(([k]) => k.startsWith(heading))?.[1] ?? '';
    for (const [corpus, profile, peer, peerS, oursS, ratio] of tables(sub)[0]?.rows ?? []) {
      const setup = `profile ${profile}`;
      add(list, corpus!, scenario, null, { label: 'vxfmt', setup, value: num(oursS!), ours: true, factor: null });
      add(list, corpus!, scenario, null, { label: peer === 'golangci-lint' ? 'golangci-lint fmt' : peer!, setup, value: num(peerS!), ours: false, factor: num(ratio!) });
    }
  }
  return { id: 'vxfmt', ours: 'vxfmt', metric: 'wall', preliminary: false, anchor: 'vxfmt-against-its-peers', scenarios: ['warm', 'cold', 'rerun'], filters: [...new Set(list.map((t) => t.filter))], tables: list };
}

function resolver(results: string): ToolRank {
  const found = tables(section(results, 'Package loading: kit/load against go list'));
  const kinds: { scenario: string; peer: string; ours: string }[] = [
    { scenario: 'warm', peer: 'go list (loader fields)', ours: 'kit/load (own cache)' },
    { scenario: 'cold', peer: 'go list (loader fields)', ours: 'kit/load' },
    { scenario: 'warm', peer: 'go list -json (all fields)', ours: 'kit/load (no cache)' },
  ];
  const list: RankTable[] = [];
  kinds.forEach((k, i) => {
    for (const [corpus, peer, ours, ratio] of found[i]?.rows ?? []) {
      add(list, corpus!, k.scenario, null, { label: k.ours, setup: k.ours === 'kit/load (no cache)' ? 'paired with all fields' : 'loader fields', value: num(ours!), ours: true, factor: null });
      add(list, corpus!, k.scenario, null, { label: k.peer, setup: k.scenario === 'cold' ? 'empty GOCACHE' : 'warm GOCACHE', value: num(peer!), ours: false, factor: num(ratio!) });
    }
  });
  return { id: 'resolver', ours: 'kit/load', metric: 'wall', preliminary: false, anchor: 'package-loading-kitload-against-go-list', scenarios: ['warm', 'cold'], filters: [...new Set(list.map((t) => t.filter))], tables: list };
}

function parser(results: string): ToolRank {
  const list: RankTable[] = [];
  for (const t of tables(section(results, 'Preliminary scoreboard (2026-11-22, load average 50-75)'))) {
    const m = /^Row 5: (\w+), (\w+)$/.exec(t.title ?? '');
    if (!m) continue;
    const ref = t.rows.find((r) => r[0]!.startsWith('vxc_parser (lazy'));
    if (!ref) continue;
    for (const r of t.rows) {
      const ours = r === ref;
      add(list, m[1]!, m[2]!, null, { label: r[0]!.replace(/ \(.*\)$/, ''), setup: /\((.*)\)/.exec(r[0]!)?.[1] ?? '', value: num(r[3]!), ours, factor: ours ? null : num(r[5]!) });
    }
  }
  return { id: 'parser', ours: 'vxc_parser', metric: 'cpu', preliminary: true, anchor: 'https://github.com/versatile-sh/vxc/blob/main/docs/benchmarks/results.md#preliminary-scoreboard-2026-11-22-load-average-50-75', scenarios: ['warm'], filters: [...new Set(list.map((t) => t.filter))], tables: list };
}

function vxtest(results: string): ToolRank {
  const list: RankTable[] = [];
  let commit = '';
  let note: string | null = null;
  const found = tables(section(results, 'vxtest vs go test and gotestsum (etcd, typical PR)'));
  const rows = found[0]?.rows ?? [];
  const checks = found[1]?.rows ?? [];
  const proof = { runs: checks.length, tests: checks.reduce((n, r) => n + num(r[3]!) + num(r[5]!), 0), mismatches: checks.reduce((n, r) => n + num(r[4]!) + num(r[6]!), 0) };
  const groups: { key: string; commit: string; note: string | null; rows: string[][] }[] = [];
  for (const r of rows) {
    if (r[0] && r[0] !== groups.at(-1)?.key) {
      commit = /`([0-9a-f]+)`/.exec(r[0])?.[1] ?? r[0];
      note = /\(([^:]+)/.exec(r[0])?.[1] ?? null;
      groups.push({ key: r[0], commit, note, rows: [] });
    }
    groups.at(-1)?.rows.push(r);
  }
  for (const g of groups) {
    const ref = g.rows.find((r) => r[1] === 'vxtest');
    if (!ref) continue;
    for (const r of g.rows) add(list, g.commit, 'pr', g.note, { label: r[1]!, setup: r[1] === 'vxtest' ? 'affected packages' : 'full suite', value: num(r[2]!), ours: r === ref, factor: r === ref ? null : num(r[5]!) });
  }
  return { id: 'vxtest', ours: 'vxtest', metric: 'cpu', preliminary: false, anchor: 'vxtest-vs-go-test-and-gotestsum-etcd-typical-pr', scenarios: ['pr'], filters: groups.map((g) => g.commit), tables: list, proof };
}

/** Every per-tool ranking the benchmark pages show beside vxlint's. */
export function toolRanks(results: string): Record<RankTool, ToolRank> {
  return { vxfmt: vxfmt(results), vxtest: vxtest(results), parser: parser(results), resolver: resolver(results) };
}
