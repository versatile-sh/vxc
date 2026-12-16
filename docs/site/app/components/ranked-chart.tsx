import { useState, type ReactNode } from 'react';
import type { Bench, BenchRow } from '@/lib/bench-model';
import type { Lang } from '@/lib/i18n';
import { Segmented } from './segmented';
import { badge } from '@/lib/skin';
import { CorpusButton, CorpusLink } from './corpus-link';

type Entry = { label: string; setup: string; s: number; ours: boolean; same: boolean; base?: number };

const copy: Record<Lang, { title: (c: ReactNode) => ReactNode; note: string; same: string; slower: string; corpus: string; rank: string; tool: string; time: string; vs: string }> = {
  en: {
    title: (c) => <>Time to lint {c}</>,
    note: 'Each tool with its own rules, warm build cache, four cores, median. Rows marked “same findings” did the same work as vxlint; the same-work cases are below.',
    same: 'same findings',
    slower: 'slower than vxlint',
    corpus: 'Repository',
    rank: '#',
    tool: 'Tool',
    time: 'Wall time',
    vs: 'vs vxlint',
  },
  'pt-br': {
    title: (c) => <>Tempo para fazer o lint do {c}</>,
    note: 'Cada ferramenta com as próprias regras, cache de build quente, quatro núcleos, mediana. Linhas marcadas “mesmos achados” fizeram o mesmo trabalho que o vxlint; os casos de mesmo trabalho estão abaixo.',
    same: 'mesmos achados',
    slower: 'mais lento que o vxlint',
    corpus: 'Repositório',
    rank: '#',
    tool: 'Ferramenta',
    time: 'Tempo de parede',
    vs: 'vs vxlint',
  },
};

function setupOf(row: BenchRow): string {
  return row.work.replace(/ · after perf round \d+$/, '').replace(/^standalone · /, '').replace(/^one golangci-lint linter · golangci --enable-only$/, 'golangci-lint --enable-only').replace(/^the project's own setup · /, 'project config · ');
}

/** Every Go tool measured on one repository, fastest first, vxlint in the accent, with a log-scale bar and the factor against vxlint. */
export function RankedChart({ bench, lang, limit = 15 }: { bench: Pick<Bench, 'corpora' | 'machine' | 'refs'>; lang: Lang; limit?: number }) {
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
    .slice(0, limit);
  const sameOurs = ranked.find((e) => e.ours && e.same)?.s;
  const max = Math.max(...ranked.map((e) => e.s));
  const nf = (v: number, d: number) => new Intl.NumberFormat(lang === 'en' ? 'en-US' : 'pt-BR', { minimumFractionDigits: d, maximumFractionDigits: d }).format(v);
  const time = (s: number) => (s < 1 ? `${nf(s * 1000, 0)} ms` : `${nf(s, s < 10 ? 2 : 1)} s`);
  const width = (s: number) => `max(4px, ${(s / max) * 100}%)`;
  const factor = (e: Entry) => (e.same && sameOurs ? e.s / sameOurs : null);
  return (
    <figure className="ranked-chart bubble">
      <figcaption>
        <span className="ranked-title">{t.title(<CorpusLink refs={bench.refs} id={corpus.id} lang={lang}>{corpus.name}</CorpusLink>)}</span>
        <span className="ranked-note">{t.note}</span>
      </figcaption>
      {usable.length > 1 ? (
        <Segmented label={t.corpus} value={corpus.id} options={usable.map((c) => c.id)} names={Object.fromEntries(usable.map((c) => [c.id, c.name]))} onChange={setCorpusId} mono />
      ) : null}
      <CorpusButton refs={bench.refs} id={corpus.id} lang={lang} />
      <ol className="ranked-rows">
        {ranked.map((e, i) => (
          <li key={`${e.label}-${e.setup}`} className="bubble" data-ours={e.ours || undefined}>
            <span className="ranked-rank">{i + 1}</span>
            <span className="ranked-tool">
              <span className="ranked-name">{e.label}</span>
              <span className="ranked-setup">
                {e.setup}
                {e.same ? <span className={`${badge('available')} same-mark`}>{t.same}</span> : null}
              </span>
            </span>
            <span className="ranked-track">
              <span className="lin-bar" style={{ ['--w' as string]: width(e.s) }} />
              <span className="ranked-time">{time(e.s)}</span>
            </span>
            <span className="ranked-factor">{!e.ours && factor(e) ? `${nf(factor(e)!, factor(e)! >= 100 ? 0 : 1)}× ${t.slower}` : ''}</span>
          </li>
        ))}
      </ol>
      <p className="ranked-foot">{bench.machine}</p>
    </figure>
  );
}
