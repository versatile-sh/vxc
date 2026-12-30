/** One published head-to-head where a tool wins by the most: its scenario, the subject, both medians in seconds, the runs behind them, and where the record lives. */
export type Headline = {
  id: string;
  tool: string;
  peer: string;
  subject: string;
  scenario: 'cold' | 'edit' | 'runs';
  sub: { en: string; 'pt-br': string };
  ours: number;
  theirs: number;
  runs: number;
  machine: string;
  run: string;
  url: string;
  href: string;
  famous: boolean;
};

/** The headline of each tool besides vxlint; only a headline measured on a widely known repository shows in the hero, every number copied from a published record: vxfmt and vxtest from history.jsonl, vtc from its CI run. */
export const HEADLINES: Headline[] = [
  {
    id: 'vxfmt-rerun',
    tool: 'vxfmt',
    peer: 'gofmt',
    subject: 'kubernetes/kubernetes',
    scenario: 'runs',
    sub: { en: 'unchanged rerun · seconds (lower is better)', 'pt-br': 'nova execução sem mudanças · segundos (menos é melhor)' },
    ours: 0.1272,
    theirs: 6.7356,
    runs: 5,
    machine: '4 vCPU, measurement lock',
    run: 'vxfmt-v1-2026-11-22',
    url: 'https://github.com/versatile-sh/vxc/blob/main/docs/benchmarks/history.jsonl',
    href: '/docs/guide/formatter',
    famous: true,
  },
  {
    id: 'vxtest-edit',
    tool: 'vxtest',
    peer: 'go test',
    subject: 'etcd-io/etcd',
    scenario: 'edit',
    sub: { en: 'after a small change · seconds (lower is better)', 'pt-br': 'depois de uma mudança pequena · segundos (menos é melhor)' },
    ours: 2.8362,
    theirs: 76.67,
    runs: 3,
    machine: '4 vCPU, measurement lock',
    run: 'vxtest-v1-2026-11-22',
    url: 'https://github.com/versatile-sh/vxc/blob/main/docs/benchmarks/history.jsonl',
    href: '/docs/guide/test-runner',
    famous: false,
  },
  {
    id: 'vtc-cold',
    tool: 'vtc',
    peer: 'go test',
    subject: 'realistic corpus',
    scenario: 'edit',
    sub: { en: 'one commit changed, fresh build cache · seconds (lower is better)', 'pt-br': 'um commit mudado, cache de build vazio · segundos (menos é melhor)' },
    ours: 27.93,
    theirs: 65.14,
    runs: 5,
    machine: '4 vCPU GitHub runner',
    run: '48407015619',
    url: 'https://github.com/versatile-labs/orchestrator-bench/actions/runs/48407015619',
    href: 'https://github.com/versatile-sh/vtc#benchmarks',
    famous: false,
  },
];
