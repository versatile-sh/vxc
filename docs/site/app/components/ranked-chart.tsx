import { useState, type ReactNode } from 'react';
import type { Bench, BenchRow } from '@/lib/bench-model';
import type { Lang } from '@/lib/i18n';
import { Badge } from '@/kit';
import { Select } from '@/kit/form';
import { fixed } from '@/lib/format';
import { BarLine } from './bar-line';
import { BenchTitle } from './bench-title';
import { CorpusButton, CorpusLink } from './corpus-link';
import '../bench.css';

/** One measured bar: its value on the axis of the chart, the text beside it, and whether it is ours. */
export type Line = { name?: string; value: number; text: ReactNode; ours?: boolean };

/** One row of a chart: who was measured, its bars, and what the row concludes. */
export type BarRow = { key: string; name: ReactNode; note?: ReactNode; lines: Line[]; aside?: ReactNode; ours?: boolean; pending?: string };

/** The one bar figure of the benchmarks: rows on one shared axis from zero to max, ours in the accent. */
export function Bars({ rows, max, className }: { rows: readonly BarRow[]; max: number; className?: string }) {
  return (
    <ol className={className ? `bx-bars ${className}` : 'bx-bars'}>
      {rows.map((row) => (
        <li key={row.key} data-ours={row.ours || undefined} data-pending={row.pending ? '' : undefined}>
          <span className="bx-who">
            <b>{row.name}</b>
            {row.note ? <span className="bx-muted">{row.note}</span> : null}
          </span>
          <span className="bx-lines">
            {row.pending ??
              row.lines.map((line, i) => (
                <BarLine key={i} name={line.name} ours={line.ours} share={max > 0 ? (line.value / max) * 100 : 0}>
                  {line.text}
                </BarLine>
              ))}
          </span>
          <span className="bx-aside ranked-factor">{row.aside}</span>
        </li>
      ))}
    </ol>
  );
}

type Entry = { label: string; setup: string; s: number; ours: boolean; same: boolean; base?: number };

const copy: Record<Lang, { title: (c: ReactNode) => ReactNode; note: string; same: string; slower: string; corpus: string}> = {
  en: {
    title: (c) => <>Time to lint {c}</>,
    note: 'Each tool with its own rules, warm build cache, four cores, median. Rows marked “same findings” did the same work as vxlint; the same-work cases are below.',
    same: 'same findings',
    slower: 'slower than vxlint',
    corpus: 'Repository',
  },
  'pt-br': {
    title: (c) => <>Tempo para fazer o lint do {c}</>,
    note: 'Cada ferramenta com as próprias regras, cache de build quente, quatro núcleos, mediana. Linhas marcadas “mesmos achados” fizeram o mesmo trabalho que o vxlint; os casos de mesmo trabalho estão abaixo.',
    same: 'mesmos achados',
    slower: 'mais lento que o vxlint',
    corpus: 'Repositório',
  },
};

const LIMIT = 15;

function setupOf(row: BenchRow): string {
  return row.work.replace(/ · after perf round \d+$/, '').replace(/^standalone · /, '').replace(/^one golangci-lint linter · golangci --enable-only$/, 'golangci-lint --enable-only').replace(/^the project's own setup · /, 'project config · ');
}

/** Every Go tool measured on one repository, fastest first, vxlint in the accent, with a log-scale bar and the factor against vxlint. */
export function RankedChart({ bench, lang }: { bench: Pick<Bench, 'corpora' | 'machine' | 'refs'>; lang: Lang }) {
  const t = copy[lang];
  const usable = bench.corpora.filter((c) => c.groups.some((g) => g.kind === 'other'));
  const [corpusId, setCorpusId] = useState(usable.find((c) => c.id === 'prometheus')?.id ?? usable[0]?.id ?? '');
  const corpus = usable.find((c) => c.id === corpusId);
  if (!corpus) return null;
  const entries: Entry[] = [];
  for (const g of corpus.groups) {
    if (g.kind === 'parser') continue;
    for (const r of g.rows) {
      if (r.warm.s === null || r.work.startsWith('one golangci-lint linter')) continue;
      const same = g.kind === 'same';
      const setup = same ? (r.ours ? 'no-init, forbid-call, deny-import' : 'gochecknoinits, forbidigo, depguard') : setupOf(r);
      const label = r.tool.replace(/ · .*$/, '');
      entries.push({ label, setup, s: r.warm.s, ours: r.ours, same });
    }
  }
  const seen = new Set<string>();
  const ranked = entries
    .sort((a, b) => a.s - b.s)
    .filter((e) => {
      const key = `${e.label}|${e.setup}`;
      if (seen.has(key)) return false;
      seen.add(key);
      return true;
    })
    .slice(0, LIMIT);
  const sameOurs = ranked.find((e) => e.ours && e.same)?.s;
  const max = Math.max(...ranked.map((e) => e.s));
  const time = (s: number) => (s < 1 ? `${fixed(lang, s * 1000, 0)} ms` : `${fixed(lang, s, s < 10 ? 2 : 1)} s`);
  const factor = (e: Entry) => (e.same && sameOurs ? e.s / sameOurs : null);
  const rows: BarRow[] = ranked.map((e, i) => {
    const x = e.ours ? null : factor(e);
    return {
      key: `${e.label}-${e.setup}`,
      ours: e.ours,
      name: `${i + 1}. ${e.label}`,
      note: (
        <>
          {e.setup}
          {e.same ? (
            <>
              {' '}
              <Badge>{t.same}</Badge>
            </>
          ) : null}
        </>
      ),
      lines: [{ value: e.s, text: time(e.s), ours: e.ours }],
      aside: x ? `${fixed(lang, x, x >= 100 ? 0 : 1)}× ${t.slower}` : null,
    };
  });
  return (
    <figure className="ranked-chart bx not-prose">
      <figcaption className="bx-head">
        <BenchTitle>{t.title(<CorpusLink refs={bench.refs} id={corpus.id} lang={lang}>{corpus.name}</CorpusLink>)}</BenchTitle>
        <p className="bx-muted">{t.note}</p>
      </figcaption>
      {usable.length > 1 ? (
        <div className="bx-controls" data-group="repository">
          <Select label={t.corpus} value={corpus.id} items={usable.map((c) => ({ value: c.id, label: c.name }))} onChange={setCorpusId} />
        </div>
      ) : null}
      <Bars rows={rows} max={max} className="ranked-rows" />
      <CorpusButton refs={bench.refs} id={corpus.id} lang={lang} />
      <p className="bx-note">{bench.machine}</p>
    </figure>
  );
}
