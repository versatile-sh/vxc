import { Fold } from '@/kit';
import type { Metric, ViewsCopy } from '@/lib/bench-copy';
import { fmt, times } from '@/lib/bench-format';
import type { BenchViewData } from '@/lib/bench-model';
import type { Lang } from '@/lib/i18n';
import { docsRoute } from '@/lib/shared';
import { BarLine } from './bar-line';
import { CorpusLink } from './corpus-link';

type Metric3 = 'warm' | 'cold' | 'rss';

/** Warm, cold and peak memory: golangci-lint against vxlint on the same work, drawn to scale, with the per-repository tables folded under it. */
export function OverviewCards({ bench, lang, t }: { bench: BenchViewData; lang: Lang; t: ViewsCopy }) {
  const rows = bench.corpora.flatMap((corpus) => {
    const g = corpus.groups.find((x) => x.title === 'golangci-equal-2026-11-22');
    if (!g) return [];
    const ours = g.rows.find((r) => r.ours)!;
    const base = g.rows.find((r) => !r.ours)!;
    const ci = bench.intervals.find((i) => i.corpus === corpus.id && i.session === g.title);
    return [{ corpus, ours, base, ci }];
  });
  const value = (r: (typeof rows)[number], m: Metric3, who: 'ours' | 'base') => (m === 'rss' ? r[who].warm.rss : r[who][m].s);
  const ratio = (r: (typeof rows)[number], m: Metric3) => {
    const a = value(r, m, 'base');
    const b = value(r, m, 'ours');
    return a && b ? a / b : null;
  };
  const metrics: Metric3[] = ['warm', 'cold', 'rss'];
  return (
    <div className="metric-block bx not-prose">
      <div className="metric-cards k-card bx-box">
        {metrics.map((m) => {
          const best = rows.reduce<(typeof rows)[number] | null>((acc, r) => ((ratio(r, m) ?? 0) > (acc ? (ratio(acc, m) ?? 0) : 0) ? r : acc), null);
          if (!best) return null;
          const x = ratio(best, m)!;
          const a = value(best, m, 'base')!;
          const b = value(best, m, 'ours')!;
          const unit: Metric = m === 'rss' ? 'rss' : 's';
          return (
            <section key={m} className="metric-card metric-row" aria-label={t.cards.title[m]}>
              <div className="bx-head">
                <p className="metric-name bx-muted">{t.cards.title[m]}</p>
                <p className="metric-head bx-big">{t.cards.headline[m](times(x, lang))}</p>
                <p className="bx-muted">
                  {t.cards.caption[m]} · {best.corpus.name}
                </p>
              </div>
              <div className="bx-lines">
                <BarLine name="golangci-lint" share={100}>{fmt(a, unit, lang)}</BarLine>
                <BarLine name="vxlint" share={(b / a) * 100} ours>{fmt(b, unit, lang)}</BarLine>
              </div>
            </section>
          );
        })}
      </div>
      <div className="metric-more">
        <Fold title={t.cards.details}>
          {metrics.map((m) => {
            const unit: Metric = m === 'rss' ? 'rss' : 's';
            return (
              <table key={m} className="metric-table bx-table bx-stack">
                <caption>{t.cards.title[m]}</caption>
                <thead>
                  <tr>
                    <th scope="col">{t.corpus}</th>
                    <th scope="col" className="bx-num">golangci-lint</th>
                    <th scope="col" className="bx-num">vxlint</th>
                    <th scope="col" className="bx-num">×</th>
                  </tr>
                </thead>
                <tbody>
                  {rows.map((r) => {
                    const rx = ratio(r, m);
                    const runs = (m === 'cold' ? r.base.cold.runs : r.base.warm.runs) ?? '—';
                    return (
                      <tr key={r.corpus.id}>
                        <th scope="row">
                          <CorpusLink refs={bench.refs} id={r.corpus.id} lang={lang}>
                            {r.corpus.name}
                          </CorpusLink>
                          <span className="bx-sub">
                            {t.corpora[r.corpus.id]}
                            {r.corpus.size ? ` · ${r.corpus.size}` : ''}
                          </span>
                        </th>
                        <td className="bx-num" data-label="golangci-lint">{fmt(value(r, m, 'base'), unit, lang) ?? '—'}</td>
                        <td className="bx-num" data-label="vxlint">{fmt(value(r, m, 'ours'), unit, lang) ?? '—'}</td>
                        <td className="bx-num" data-label="×">
                          {rx ? <strong>{times(rx, lang)}</strong> : '—'}
                          <span className="bx-sub">
                            {m === 'warm' && r.ci ? `${t.cards.ci} ${times(r.ci.lo, lang)}–${times(r.ci.hi, lang)} · ` : ''}
                            {t.cards.runs}: {runs}
                          </span>
                        </td>
                      </tr>
                    );
                  })}
                </tbody>
              </table>
            );
          })}
          <p>
            <a className="tool-bench-more" href={`${lang === 'en' ? '' : '/pt-br'}${docsRoute}/guide/linter/benchmarks`}>
              {t.cards.all}
            </a>
          </p>
        </Fold>
      </div>
    </div>
  );
}

