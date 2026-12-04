import { readFileSync } from 'node:fs';
import { join } from 'node:path';
import { readRecords, type BenchRecord } from '../../../benchmarks/src/records.mjs';
import { isToolShown } from '../../src/visibility';
import { benchmarksDir } from './bench';
import { currentFor, type IsCurrent } from './current';
import type { Lang } from './i18n';
import type { Measured, RaceId, RacePair, RaceSide, RaceTab, Savings, SavingStep } from './race-model';

type Where = Record<string, string | string[]>;

type Text = Record<Lang, string>;

/** A comparison: a published table of tables.json narrowed to one vxc record, or no table while the pair is still to be measured. */
type PairSpec = { table?: string; where?: Where; corpus?: string; cpu?: string; ours: string; peer: string; setup: Text };

type TabSpec = { id: RaceId; tool: string; pairs: PairSpec[] };

const lockedCores = 'taskset -c 0-3 · GOMAXPROCS=4';

/** The hero chart: per tool, its daily-use headline comparisons against the most used peers, largest repository first; a peer not measured yet stays as measuring. */
export const raceSpec: TabSpec[] = [
  {
    id: 'lint',
    tool: 'vxlint',
    pairs: [
      {
        table: 'golangci-equal-cold',
        where: { corpus: 'prometheus' },
        corpus: 'prometheus',
        cpu: lockedCores,
        ours: 'vxlint',
        peer: 'golangci-lint',
        setup: {
          en: 'Fresh CI runner, empty caches: golangci-lint type-checks every package for three rules vxlint reads from syntax, same findings',
          'pt-br': 'Runner de CI novo, caches vazios: o golangci-lint checa os tipos de cada pacote para três regras que o vxlint lê da sintaxe, mesmos achados',
        },
      },
      {
        table: 'usecases-measured',
        where: { corpus: 'kubernetes', 'note~': 'uc1 inner loop, 10-file edit' },
        corpus: 'kubernetes',
        cpu: lockedCores,
        ours: 'vxlint',
        peer: 'golangci-lint',
        setup: {
          en: 'Editor or pre-commit after a 10-file edit, build and result caches warm on both sides, same rules',
          'pt-br': 'Editor ou pre-commit depois de editar 10 arquivos, caches de build e de resultado quentes dos dois lados, as mesmas regras',
        },
      },
      { ours: 'vxlint -typed', peer: 'go vet', setup: { en: 'The go vet analyzers on a fresh CI runner', 'pt-br': 'Os analisadores do go vet num runner de CI novo' } },
      { ours: 'vxlint -typed', peer: 'staticcheck', setup: { en: 'The staticcheck SA checks on a fresh CI runner', 'pt-br': 'As checagens SA do staticcheck num runner de CI novo' } },
    ],
  },
  {
    id: 'fmt',
    tool: 'vxfmt',
    pairs: [
      {
        table: 'vxfmt-rerun',
        where: { corpus: 'kubernetes', 'note~': 'vxfmt cached, gofmt profile' },
        corpus: 'kubernetes',
        cpu: 'GOMAXPROCS=4',
        ours: 'vxfmt',
        peer: 'gofmt',
        setup: { en: 'Second run in CI or the editor, nothing changed, the gofmt profile, the same files reported', 'pt-br': 'Segunda execução no CI ou no editor, nada mudou, o perfil gofmt, os mesmos arquivos apontados' },
      },
      {
        table: 'vxfmt-rerun',
        where: { corpus: 'kubernetes', 'note~': 'vxfmt cached, goimports profile' },
        corpus: 'kubernetes',
        cpu: 'GOMAXPROCS=4',
        ours: 'vxfmt',
        peer: 'goimports',
        setup: { en: 'Second run, the goimports profile (what editors run through gopls)', 'pt-br': 'Segunda execução, o perfil goimports (o que os editores rodam pelo gopls)' },
      },
      {
        table: 'vxfmt-rerun',
        where: { corpus: 'kubernetes', 'note~': 'vxfmt cached, all profile' },
        corpus: 'kubernetes',
        cpu: 'GOMAXPROCS=4',
        ours: 'vxfmt',
        peer: 'golangci-lint fmt',
        setup: { en: 'Second run, gofmt, gofumpt, goimports and gci in one pass', 'pt-br': 'Segunda execução, gofmt, gofumpt, goimports e gci numa passada' },
      },
    ],
  },
  {
    id: 'test',
    tool: 'vxtest',
    pairs: [
      {
        table: 'vxtest-v1',
        where: { corpus: 'etcd-small', baseline_tool: 'go test' },
        corpus: 'etcd',
        cpu: lockedCores,
        ours: 'vxtest',
        peer: 'go test',
        setup: {
          en: 'A pull request that only touches tests: go test -short -count=1 runs every package, vxtest the ones the change reaches',
          'pt-br': 'Um pull request que só mexe em testes: go test -short -count=1 roda todos os pacotes, o vxtest os que a mudança alcança',
        },
      },
      { ours: 'vxtest', peer: 'gotestsum', setup: { en: 'The same pull request through gotestsum', 'pt-br': 'O mesmo pull request pelo gotestsum' } },
    ],
  },
  {
    id: 'load',
    tool: 'kit/load',
    pairs: [
      {
        table: 'kit-load-full',
        where: { corpus: 'kubernetes' },
        corpus: 'kubernetes',
        cpu: lockedCores,
        ours: 'kit/load',
        peer: 'go list',
        setup: { en: 'Every field of go list -deps -test -json, build cache warm, kit/load with its cache off', 'pt-br': 'Todos os campos de go list -deps -test -json, cache de build quente, kit/load com o cache desligado' },
      },
      { ours: 'kit/load', peer: 'go/packages', setup: { en: 'The package graph through x/tools go/packages', 'pt-br': 'O grafo de pacotes pelo go/packages do x/tools' } },
    ],
  },
];

type StepSpec = { id: SavingStep['id']; tool: string; peer: string; options: (PairSpec & { id: string; table: string; corpus: string; cpu: string })[] };

/** The pipeline steps of the savings calculator and the recorded scenarios each can be costed with, the default first. */
export const savingSpec: StepSpec[] = [
  {
    id: 'lint',
    tool: 'vxlint',
    peer: 'golangci-lint',
    options: [
      { id: 'fresh', table: 'golangci-equal-cold', where: { corpus: 'prometheus' }, corpus: 'prometheus', cpu: lockedCores, ours: 'vxlint', peer: 'golangci-lint', setup: { en: 'Fresh runner, no cache restored', 'pt-br': 'Runner novo, sem cache restaurado' } },
      { id: 'cached', table: 'golangci-equal-warm', where: { corpus: 'prometheus' }, corpus: 'prometheus', cpu: lockedCores, ours: 'vxlint', peer: 'golangci-lint', setup: { en: 'Build cache restored', 'pt-br': 'Cache de build restaurado' } },
    ],
  },
  {
    id: 'test',
    tool: 'vxtest',
    peer: 'go test',
    options: [
      { id: 'medium', table: 'vxtest-v1', where: { corpus: 'etcd-medium', baseline_tool: 'go test' }, corpus: 'etcd', cpu: lockedCores, ours: 'vxtest', peer: 'go test', setup: { en: 'A change that reaches 34 of 185 packages', 'pt-br': 'Uma mudança que alcança 34 de 185 pacotes' } },
      { id: 'small', table: 'vxtest-v1', where: { corpus: 'etcd-small', baseline_tool: 'go test' }, corpus: 'etcd', cpu: lockedCores, ours: 'vxtest', peer: 'go test', setup: { en: 'A change to 2 test files (2 of 184 packages)', 'pt-br': 'Uma mudança em 2 arquivos de teste (2 de 184 pacotes)' } },
      { id: 'large', table: 'vxtest-v1', where: { corpus: 'etcd-large', baseline_tool: 'go test' }, corpus: 'etcd', cpu: lockedCores, ours: 'vxtest', peer: 'go test', setup: { en: 'A change that reaches 45 of 183 packages', 'pt-br': 'Uma mudança que alcança 45 de 183 pacotes' } },
    ],
  },
  {
    id: 'fmt',
    tool: 'vxfmt',
    peer: 'golangci-lint fmt',
    options: [
      { id: 'fresh', table: 'vxfmt-cold', where: { corpus: 'prometheus', 'note~': 'vxfmt cold, all profile' }, corpus: 'prometheus', cpu: 'GOMAXPROCS=4', ours: 'vxfmt', peer: 'golangci-lint fmt', setup: { en: 'Fresh runner, no cache restored', 'pt-br': 'Runner novo, sem cache restaurado' } },
      { id: 'cached', table: 'vxfmt-rerun', where: { corpus: 'prometheus', 'note~': 'vxfmt cached, all profile' }, corpus: 'prometheus', cpu: 'GOMAXPROCS=4', ours: 'vxfmt', peer: 'golangci-lint fmt', setup: { en: 'Cache restored', 'pt-br': 'Cache restaurado' } },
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
    legacy: r.v !== 2,
  };
}

/** The vxc record a spec narrows a table to (the last one when several match), joined with its baseline record of the same session, corpus, mode and note. */
function measure(records: BenchRecord[], tables: Record<string, Where>, spec: PairSpec): Measured | null {
  if (!spec.table || !tables[spec.table]) return null;
  const where = { ...tables[spec.table], ...spec.where };
  const ours = records.filter((r) => typeof r.baseline_tool === 'string' && num(r.median_s) !== null && matches(r, where)).at(-1);
  const peer = ours && records.find((r) => r.tool === ours.baseline_tool && num(r.median_s) !== null && (['session', 'corpus', 'mode', 'note'] as const).every((k) => r[k] === ours[k]));
  if (!ours || !peer) return null;
  return { ours: side(ours, true), peer: side(peer, false), ratio: num(ours.ratio), commit: text(ours.corpus_commit) || null, mode: text(ours.mode) || null };
}

type Inputs = { records: BenchRecord[]; current: BenchRecord[]; tables: Record<string, Where>; usdPerMinute: number; priceSource: string };

function inputs(dir: string, now: IsCurrent): Inputs {
  const tables = Object.fromEntries((JSON.parse(readFileSync(join(dir, 'tables.json'), 'utf8')) as { tables: { id: string; where: Where }[] }).tables.map((t) => [t.id, t.where]));
  const prices = (JSON.parse(readFileSync(join(dir, 'grid.json'), 'utf8')) as { prices: { usd_per_ci_minute: number; source: string } }).prices;
  const records = readRecords(join(dir, 'history.jsonl'));
  return { records, current: records.filter(now), tables, usdPerMinute: prices.usd_per_ci_minute, priceSource: prices.source };
}

const remeasuring = (input: Inputs, spec: PairSpec) => measure(input.records, input.tables, spec) !== null;

const pairOf = (input: Inputs, spec: PairSpec, lang: Lang): RacePair => {
  const measured = measure(input.current, input.tables, spec);
  return { setup: spec.setup[lang], corpus: spec.corpus ?? null, cpu: spec.cpu ?? '', ours: spec.ours, peer: spec.peer, measured, remeasuring: !measured && remeasuring(input, spec) };
};

/** The hero chart from the current records only: invalid and correction records are left out by readRecords, a pair whose records are of an older binary or peer shows as re-measuring, one with no record as measuring. */
export function buildRace(dir: string = benchmarksDir(), lang: Lang = 'en', now: IsCurrent = currentFor(dir)): RaceTab[] {
  const input = inputs(dir, now);
  return raceSpec.filter((tab) => isToolShown(tab.tool)).map((tab) => ({ id: tab.id, tool: tab.tool, pairs: tab.pairs.map((p) => pairOf(input, p, lang)) }));
}

/** Watts drawn by one busy vCPU, as the economics model of methodology.md states it. */
export const WATTS_PER_CPU = 3.76;

/** The savings calculator's steps with every scenario recorded on the current binary; any other is left out, and a step with none shows as re-measuring (older records exist) or measuring. */
export function buildSavings(dir: string = benchmarksDir(), lang: Lang = 'en', now: IsCurrent = currentFor(dir)): Savings {
  const input = inputs(dir, now);
  const steps = savingSpec.filter((step) => isToolShown(step.tool)).map((step) => ({
    id: step.id,
    tool: step.tool,
    peer: step.peer,
    options: step.options.flatMap((o) => {
      const measured = measure(input.current, input.tables, o);
      return measured ? [{ id: o.id, label: o.setup[lang], corpus: o.corpus, cpu: o.cpu, measured }] : [];
    }),
    remeasuring: step.options.some((o) => remeasuring(input, o)),
  }));
  return { steps, usdPerMinute: input.usdPerMinute, priceSource: input.priceSource, wattsPerCpu: WATTS_PER_CPU };
}
