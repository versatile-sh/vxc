import { readFileSync } from 'node:fs';
import { join } from 'node:path';
import type { Bench, BenchGroup, Corpus, Measure } from './bench-model';

type HistoryRow = {
  session: string;
  tool: string;
  corpus: string;
  corpus_commit: string;
  mode: string;
  median_s: number | null;
  cpu_s: number | null;
  rss_mb: number | null;
  findings: number | null;
  rules: string[];
};

type DataRow = { tool: string; tier: string; note?: string; warm_s?: number; cold_s?: number; cpu_s?: number; rss_mb?: number; findings?: number; ours?: boolean; status?: string };
type DataCorpus = { id: string; name: string; pin: string; size: string; rows: DataRow[] };
type Data = { machine: string; versions: string; corpora: DataCorpus[]; market: { vxfmt: { peers: { direct: { tool: string; why: string }[] } } } };

const benchmarks = join(process.cwd(), '../benchmarks');

const repos: Record<string, string> = {
  cobra: 'https://github.com/spf13/cobra',
  etcd: 'https://github.com/etcd-io/etcd',
  hugo: 'https://github.com/gohugoio/hugo',
  prometheus: 'https://github.com/prometheus/prometheus',
  kubernetes: 'https://github.com/kubernetes/kubernetes',
};

/** Go files per corpus, as counted by the build-constraint differential test in results.md. */
export const goFiles: Record<string, number> = { cobra: 36, etcd: 1107, prometheus: 768, kubernetes: 18371 };

const order = ['cobra', 'etcd', 'hugo', 'prometheus', 'kubernetes'];

const sessions: { session: string; baseline: string; source: string }[] = [
  { session: 'golangci-equal-2026-11-22', baseline: 'golangci-lint', source: 'history.jsonl · golangci-equal-2026-11-22' },
  { session: 'verify-2026-11-22', baseline: 'vlint', source: 'history.jsonl · verify-2026-11-22' },
  { session: 'v0.1.0', baseline: 'vlint', source: 'history.jsonl · v0.1.0' },
];

function parseHistory(text: string): HistoryRow[] {
  return text
    .split('\n')
    .filter((l) => l.trim())
    .map((l) => JSON.parse(l) as HistoryRow);
}

const measure = (r: HistoryRow | undefined): Measure => ({ s: r?.median_s ?? null, cpu: r?.cpu_s ?? null, rss: r?.rss_mb ?? null });

const name = (tool: string) => (tool === 'gvlint' ? 'vxlint' : tool);

/** Builds the landing grid from docs/benchmarks: history.jsonl for the same-work pairs, data.json for the other rows. */
export function buildBench(dir: string = benchmarks): Bench {
  const data = JSON.parse(readFileSync(join(dir, 'src/data.json'), 'utf8')) as Data;
  const history = parseHistory(readFileSync(join(dir, 'history.jsonl'), 'utf8'));
  const corpora = data.corpora;
  const pins = new Map<string, string>();
  for (const h of history) if (h.corpus_commit && !pins.has(h.corpus)) pins.set(h.corpus, h.corpus_commit.slice(0, 9));
  for (const c of corpora) pins.set(c.id, c.pin);

  const result: Corpus[] = order.map((id) => {
    const dc = corpora.find((c) => c.id === id);
    const groups: BenchGroup[] = [];
    for (const s of sessions) {
      const rows = history.filter((h) => h.session === s.session && h.corpus === id);
      if (!rows.some((r) => r.mode === 'warm' && r.median_s !== null)) continue;
      const tools = [...new Set(rows.map((r) => r.tool))].sort((a) => (a === 'gvlint' ? -1 : 1));
      groups.push({
        kind: 'same',
        title: s.session,
        source: s.source,
        rows: tools.map((tool) => {
          const warm = rows.find((r) => r.tool === tool && r.mode === 'warm');
          const cold = rows.find((r) => r.tool === tool && r.mode === 'cold');
          return { tool: name(tool), work: s.baseline === tool ? 'baseline' : 'same findings', ours: tool === 'gvlint', findings: warm?.findings ?? cold?.findings ?? null, warm: measure(warm), cold: measure(cold) };
        }),
      });
    }
    const other = (dc?.rows ?? []).filter((r) => ['tool', 'project', 'per-linter'].includes(r.tier));
    if (other.length)
      groups.push({
        kind: 'other',
        title: 'other',
        source: 'data.json · corpora',
        rows: other.map((r) => ({
          tool: r.tool,
          work: [r.tier === 'per-linter' ? 'one golangci-lint linter' : r.tier === 'project' ? "the project's own setup" : 'standalone', r.note].filter(Boolean).join(' · '),
          ours: Boolean(r.ours),
          findings: r.findings ?? null,
          warm: { s: r.warm_s ?? null, cpu: r.warm_s != null ? (r.cpu_s ?? null) : null, rss: r.warm_s != null ? (r.rss_mb ?? null) : null },
          cold: { s: r.cold_s ?? null, cpu: null, rss: r.warm_s == null ? (r.rss_mb ?? null) : null },
          status: r.status,
        })),
      });
    const parser = (dc?.rows ?? []).filter((r) => r.tier === 'parser');
    if (parser.length)
      groups.push({
        kind: 'parser',
        title: 'parser',
        source: 'data.json · corpora',
        rows: parser.map((r) => ({ tool: r.tool, work: r.note ?? '', ours: Boolean(r.ours), findings: null, warm: { s: r.warm_s ?? null, cpu: r.cpu_s ?? null, rss: r.rss_mb ?? null }, cold: { s: null, cpu: null, rss: null } })),
      });
    return { id, name: dc?.name ?? id, repo: repos[id]!, pin: pins.get(id) ?? null, size: dc?.size ?? null, files: goFiles[id] ?? null, groups };
  });

  return { machine: data.machine, versions: data.versions, corpora: result, formatPeers: data.market.vxfmt.peers.direct };
}
