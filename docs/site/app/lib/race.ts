import { readFileSync } from 'node:fs';
import { join } from 'node:path';
import { readRecords, type BenchRecord } from '../../../benchmarks/src/records.mjs';
import type { Lang } from './i18n';
import type { RaceId, RacePair, RaceSide, RaceTab } from './race-model';

type Where = Record<string, string | string[]>;

type PairSpec = { table: string; where: Where; ours: string; peer: string; setup: Record<Lang, string> };

type TabSpec = { id: RaceId; tool: string; corpus: string; cpu: string; pairs: PairSpec[] };

/** The hero chart: per tool, the published tables and the one record each pair narrows them to; etcd is the one corpus every tool was measured on. */
export const raceSpec: TabSpec[] = [
  {
    id: 'test',
    tool: 'vxtest',
    corpus: 'etcd',
    cpu: 'taskset -c 0-3 · GOMAXPROCS=4',
    pairs: [
      {
        table: 'vxtest-v1',
        where: { corpus: 'etcd-medium', mode: 'warm', baseline_tool: 'go test' },
        ours: 'vxtest',
        peer: 'go test',
        setup: { en: 'go test -short -count=1 on every package; vxtest on the packages the change reaches', 'pt-br': 'go test -short -count=1 em todos os pacotes; vxtest nos pacotes que a mudança alcança' },
      },
      {
        table: 'vxtest-v1',
        where: { corpus: 'etcd-medium', mode: 'warm', baseline_tool: 'gotestsum' },
        ours: 'vxtest',
        peer: 'gotestsum',
        setup: { en: 'gotestsum --format dots on every package', 'pt-br': 'gotestsum --format dots em todos os pacotes' },
      },
    ],
  },
  {
    id: 'lint',
    tool: 'vxlint',
    corpus: 'etcd',
    cpu: 'taskset -c 0-3 · GOMAXPROCS=4',
    pairs: [
      {
        table: 'cases',
        where: { corpus: 'etcd', mode: 'warm', baseline_tool: 'revive', 'note~': 'case 2:' },
        ours: 'vxlint',
        peer: 'revive',
        setup: {
          en: 'Both read syntax only: revive exported, findings identical on the missing-doc subset',
          'pt-br': 'Os dois só leem a sintaxe: revive exported, achados idênticos no subconjunto de doc faltando',
        },
      },
      {
        table: 'cases',
        where: { corpus: 'etcd', mode: 'warm', baseline_tool: 'golangci-lint', 'note~': 'case 1:' },
        ours: 'vxlint',
        peer: 'golangci-lint',
        setup: {
          en: 'gochecknoinits, forbidigo, depguard, same findings: golangci-lint loads and type-checks every package for rules vxlint reads from syntax',
          'pt-br': 'gochecknoinits, forbidigo, depguard, mesmos achados: o golangci-lint carrega e checa os tipos de cada pacote para regras que o vxlint lê da sintaxe',
        },
      },
    ],
  },
  {
    id: 'fmt',
    tool: 'vxfmt',
    corpus: 'etcd',
    cpu: 'GOMAXPROCS=4',
    pairs: [
      {
        table: 'vxfmt-warm',
        where: { corpus: 'etcd', 'note~': 'vxfmt warm, all profile' },
        ours: 'vxfmt',
        peer: 'golangci-lint fmt',
        setup: { en: 'gofmt, gofumpt, goimports and gci in one run, the same files reported', 'pt-br': 'gofmt, gofumpt, goimports e gci numa execução, os mesmos arquivos apontados' },
      },
    ],
  },
  {
    id: 'load',
    tool: 'kit/load',
    corpus: 'etcd',
    cpu: 'taskset -c 0-3 · GOMAXPROCS=4',
    pairs: [
      {
        table: 'kit-load-loader',
        where: { corpus: 'etcd' },
        ours: 'kit/load',
        peer: 'go list',
        setup: { en: 'The loader fields of go list -deps -test, both caches warm', 'pt-br': 'Os campos do carregador de go list -deps -test, os dois caches quentes' },
      },
      {
        table: 'kit-load-full',
        where: { corpus: 'etcd' },
        ours: 'kit/load',
        peer: 'go list',
        setup: { en: 'Every field of go list -json; kit/load with its cache off', 'pt-br': 'Todos os campos de go list -json; kit/load com o cache desligado' },
      },
    ],
  },
];

const names: Record<string, string> = { gvlint: 'vxlint', 'vxbench probe load': 'kit/load', go: 'go test' };

const text = (v: unknown) => (typeof v === 'string' ? v : '');

const num = (v: unknown) => (typeof v === 'number' ? v : null);

/** Whether a record has every field of where: equal, one of a list, or a prefix for a key that ends in ~. */
export function matches(r: BenchRecord, where: Where): boolean {
  return Object.entries(where).every(([key, want]) => {
    const prefix = key.endsWith('~');
    const got = text(r[prefix ? key.slice(0, -1) : key]);
    return (Array.isArray(want) ? want : [want]).some((w) => (prefix ? got.startsWith(w) : got === w));
  });
}

const preliminary = (r: BenchRecord) => r.preliminary === true || /^PRELIMINARY/i.test(text(r.note));

const version = (r: BenchRecord) => /(?:go)?v?\d+\.\d+(?:\.\d+)?/.exec(text(r.tool_version))?.[0] ?? null;

function side(r: BenchRecord, ours: boolean): RaceSide {
  const commit = text(r.vxlint_commit) || text(r.gvlint_commit);
  return {
    id: r.id,
    tool: names[text(r.tool)] ?? text(r.tool),
    version: version(r) ?? (ours && commit ? commit.slice(0, 7) : null),
    s: num(r.median_s)!,
    cpu: num(r.cpu_s),
    runs: num(r.runs),
    preliminary: preliminary(r),
  };
}

/** The pair's vxc record (the last one when several match) joined with its baseline record of the same session, corpus, mode and note. */
function pair(records: BenchRecord[], tables: Record<string, Where>, spec: PairSpec, lang: Lang): RacePair & { record: BenchRecord | null } {
  const where = { ...tables[spec.table], ...spec.where };
  const ours = records.filter((r) => typeof r.baseline_tool === 'string' && num(r.median_s) !== null && matches(r, where)).at(-1);
  const peer = ours && records.find((r) => r.tool === ours.baseline_tool && num(r.median_s) !== null && (['session', 'corpus', 'mode', 'note'] as const).every((k) => r[k] === ours[k]));
  const base = { setup: spec.setup[lang], ours: spec.ours, peer: spec.peer };
  if (!ours || !peer) return { ...base, measured: null, record: null };
  return { ...base, measured: { ours: side(ours, true), peer: side(peer, false), ratio: num(ours.ratio) }, record: ours };
}

const benchmarks = join(process.cwd(), '../benchmarks');

/** The hero chart from the published records: invalid and correction records are left out by readRecords, a pair with no record stays as measuring. */
export function buildRace(dir: string = benchmarks, lang: Lang = 'en'): RaceTab[] {
  const records = readRecords(join(dir, 'history.jsonl'));
  const tables = Object.fromEntries((JSON.parse(readFileSync(join(dir, 'tables.json'), 'utf8')) as { tables: { id: string; where: Where }[] }).tables.map((t) => [t.id, t.where]));
  return raceSpec.map((tab) => {
    const pairs = tab.pairs.map((p) => pair(records, tables, p, lang));
    const first = pairs.find((p) => p.record)?.record;
    return {
      id: tab.id,
      tool: tab.tool,
      corpus: tab.corpus,
      commit: first ? text(first.corpus_commit) || null : null,
      mode: first ? text(first.mode) || null : null,
      cpu: tab.cpu,
      pairs: pairs.map(({ record: _, ...p }) => p),
    };
  });
}
