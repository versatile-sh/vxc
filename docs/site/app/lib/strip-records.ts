type Localized = { en: string; 'pt-br': string };

/** One published head-to-head of a tool against its peer: the ratios it stands on, how many repositories they cover, the words for its basis (null when the count of repositories says it) the record each number was copied from, and whether the tool is in preview. */
export type StripRecord = { tool: string; peer: string; version: string | null; ratios: number[]; repos: number; basis: Localized | null; record: string; href: string; preview: boolean };

const HISTORY = 'docs/benchmarks/history.jsonl';

/** The median of a list of numbers; the mean of the two middle ones when the count is even. */
export function middle(values: number[]): number {
  const sorted = [...values].sort((a, b) => a - b);
  const mid = sorted.length >> 1;
  return sorted.length % 2 ? sorted[mid]! : (sorted[mid - 1]! + sorted[mid]!) / 2;
}

/** The rows of the benchmark strip that come from a published record other than the acceptance run, one per tool, in the order they show. */
export const STRIP_RECORDS: StripRecord[] = [
  {
    tool: 'vxfmt',
    peer: 'gofmt',
    version: null,
    ratios: [2.3952, 14.6615, 12.2746, 52.9553, 20.4642],
    repos: 5,
    basis: null,
    record: `${HISTORY}, session vxfmt-v1-2026-11-22, gofmt profile, unchanged rerun on cobra, etcd, hugo, kubernetes and prometheus (kubernetes: vxfmt 0.1272 s vs gofmt 6.7356 s, n=5)`,
    href: '/docs/guide/benchmarks',
    preview: false,
  },
  {
    tool: 'vxtest',
    peer: 'go test',
    version: null,
    ratios: [27.0322, 4.9739, 3.3245],
    repos: 1,
    basis: { en: 'etcd, three change sizes', 'pt-br': 'etcd, três tamanhos de mudança' },
    record: `${HISTORY}, session vxtest-v1-2026-11-22, after a small change: etcd-small 27.03x, etcd-medium 4.97x, etcd-large 3.32x (n=3)`,
    href: '/docs/guide/benchmarks',
    preview: true,
  },
  {
    tool: 'vtc',
    peer: 'go test',
    version: null,
    ratios: [65.14 / 27.93],
    repos: 1,
    basis: { en: 'generated corpus, 5 runs', 'pt-br': 'corpus gerado, 5 execuções' },
    record: 'versatile-labs/orchestrator-bench, run 48407015619: vtc 27.93 s vs go test 65.14 s, one commit changed, fresh build cache, n=5 (https://github.com/versatile-labs/orchestrator-bench/actions/runs/48407015619)',
    href: 'https://github.com/versatile-sh/vtc#benchmarks',
    preview: true,
  },
  {
    tool: 'shinsoku',
    peer: 'turbo',
    version: '2.11.14',
    ratios: [26.3 / 8.6],
    repos: 1,
    basis: { en: 'cobra, 5 runs', 'pt-br': 'cobra, 5 execuções' },
    record: 'versatile-sh/shinsoku, run 48257325876: shinsoku 8.6 ms vs turbo 26.3 ms, cached re-run with nothing to execute, cobra, median of 5 (https://github.com/versatile-sh/shinsoku/actions/runs/48257325876)',
    href: 'https://github.com/versatile-sh/shinsoku#quick-start',
    preview: true,
  },
];
