import { useState } from 'react';
import { ChevronDown } from 'lucide-react';
import { speedup, type BenchViewData, type BenchGroup, type BenchRow, type Corpus, type Measure } from '@/lib/bench-model';
import type { Metric, View, ViewsCopy } from '@/lib/bench-copy';
import type { Lang } from '@/lib/i18n';
import { RankedChart } from './ranked-chart';
import { CasesView } from './cases-view';
import { SectionBoundary } from './boundary';
import { Segmented } from './segmented';
import { badge, button } from '@/lib/skin';
import { CorpusButton, CorpusLink } from './corpus-link';
import { docsRoute, repoUrl } from '@/lib/shared';

const views: View[] = ['overview', 'results', 'evolution', 'proofs', 'hood', 'market'];
const metrics: Metric[] = ['s', 'cpu', 'rss'];

const locale = (lang: Lang) => (lang === 'en' ? 'en-US' : 'pt-BR');

function fmt(value: number | null, metric: Metric, lang: Lang): string | null {
  if (value === null) return null;
  const n = (v: number, d: number) => new Intl.NumberFormat(locale(lang), { minimumFractionDigits: d, maximumFractionDigits: d }).format(v);
  if (metric === 'rss') return `${n(value, 0)} MB`;
  if (value < 1) return `${n(value * 1000, 0)} ms`;
  return `${n(value, value < 10 ? 2 : 1)} s`;
}

function times(x: number, lang: Lang): string {
  return `${new Intl.NumberFormat(locale(lang), { maximumFractionDigits: x >= 100 ? 0 : 1 }).format(x)}×`;
}

function Missing({ text }: { text: string }) {
  return <span className="missing">{text}</span>;
}

function logWidth(value: number | null, _min: number, max: number): string {
  if (value === null || value <= 0 || max <= 0) return '0px';
  return `max(4px, ${(value / max) * 100}%)`;
}

export function Ranked({ group, metric, lang, t, setup }: { group: BenchGroup; metric: Metric; lang: Lang; t: ViewsCopy; setup: boolean }) {
  const value = (m: Measure) => m[metric];
  const rows = [...group.rows].sort((a, b) => (value(a.warm) ?? value(a.cold) ?? Infinity) - (value(b.warm) ?? value(b.cold) ?? Infinity));
  const warmValues = rows.map((r) => value(r.warm)).filter((v): v is number => v !== null && v > 0);
  const best = warmValues.length ? Math.min(...warmValues) : null;
  const min = best ?? 1;
  const max = warmValues.length ? Math.max(...warmValues) : 1;
  const cell = (r: BenchRow, scenario: 'warm' | 'cold') => {
    const v = value(r[scenario]);
    if (v !== null) return fmt(v, metric, lang);
    if (r.status === 'killed') return null;
    return null;
  };
  return (
    <div className="table-scroll bubble" tabIndex={0} role="region" aria-label={t.titles[group.title] ?? group.title}>
      <table className="rank-table">
        <thead>
          <tr>
            <th scope="col" className="rank">
              {t.rank}
            </th>
            <th scope="col">{t.tool}</th>
            {setup ? <th scope="col">{t.setup}</th> : null}
            <th scope="col" className="num">
              {t.scenario.warm}
            </th>
            <th scope="col" className="num">
              {t.scenario.cold}
            </th>
            <th scope="col" className="num">
              {t.scenario.cached}
            </th>
            <th scope="col" className="num">
              {t.vsBest}
            </th>
            <th scope="col" className="num">
              {t.cores}
            </th>
            <th scope="col" className="chart-col">
              {t.chart}
            </th>
          </tr>
        </thead>
        <tbody>
          {rows.map((r, i) => {
            const warm = value(r.warm);
            const cold = cell(r, 'cold');
            return (
              <tr key={`${r.tool}-${i}`} data-ours={r.ours || undefined}>
                <td className="rank">{i + 1}</td>
                <th scope="row" className="tool">
                  {r.tool}
                </th>
                {setup ? <td className="setup">{r.work}</td> : null}
                <td className="num">{cell(r, 'warm') ?? <Missing text={r.status === 'killed' ? t.killed : t.notMeasured} />}</td>
                <td className="num">{cold ?? <Missing text={r.ours && group.kind === 'same' ? t.noCache : r.status === 'killed' ? t.killed : t.notMeasured} />}</td>
                <td className="num">
                  <Missing text={t.notMeasured} />
                </td>
                <td className="num">{warm !== null && best ? (warm === best ? <strong>1×</strong> : times(warm / best, lang)) : '—'}</td>
                <td className="num">{warm !== null || cold !== null ? '4' : '—'}</td>
                <td className="chart-col">
                  <span className="log-bar" style={{ ['--w' as string]: logWidth(warm, min, max) }} aria-hidden="true" />
                </td>
              </tr>
            );
          })}
        </tbody>
      </table>
    </div>
  );
}

type Metric3 = 'warm' | 'cold' | 'rss';

/** Three cards, warm, cold and peak memory: golangci-lint against vxlint on the same work, drawn to scale, with the per-repository table behind Details. */
export function OverviewCards({ bench, lang, t }: { bench: BenchViewData; lang: Lang; t: ViewsCopy }) {
  const [open, setOpen] = useState<Metric3 | null>(null);
  const [shown, setShown] = useState<Metric3>('warm');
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
  const sm = shown;
  const sunit: Metric = sm === 'rss' ? 'rss' : 's';
  return (
    <div className="metric-block">
    <div className="metric-cards">
      {metrics.map((m) => {
        const best = rows.reduce<(typeof rows)[number] | null>((acc, r) => ((ratio(r, m) ?? 0) > (acc ? (ratio(acc, m) ?? 0) : 0) ? r : acc), null);
        if (!best) return null;
        const x = ratio(best, m)!;
        const a = value(best, m, 'base')!;
        const b = value(best, m, 'ours')!;
        const unit: Metric = m === 'rss' ? 'rss' : 's';
        const expanded = open === m;
        return (
          <section key={m} className="metric-card bubble" aria-label={t.cards.title[m]} data-open={expanded || undefined}>
            <p className="metric-name">{t.cards.title[m]}</p>
            <p className="metric-head">{t.cards.headline[m](times(x, lang))}</p>
            <div className="metric-bars">
              <span className="metric-tool">golangci-lint</span>
              <span className="metric-track">
                <span className="lin-bar" style={{ ['--w' as string]: '100%' }} />
                <span className="metric-value">{fmt(a, unit, lang)}</span>
              </span>
              <span className="metric-tool ours">vxlint</span>
              <span className="metric-track" data-ours>
                <span className="lin-bar" style={{ ['--w' as string]: `max(4px, ${(b / a) * 100}%)` }} />
                <span className="metric-value">{fmt(b, unit, lang)}</span>
              </span>
            </div>
            <p className="metric-caption">{t.cards.caption[m]}</p>
            <button type="button" className={`${button({ variant: 'quiet', size: 'sm' })} metric-toggle`} aria-expanded={expanded} aria-controls="metric-details" onClick={() => { setOpen(expanded ? null : m); if (!expanded) setShown(m); }}>
              {t.cards.details}
              <ChevronDown aria-hidden="true" className="menu-chevron" />
            </button>
          </section>
        );
      })}
    </div>
    <div id="metric-details" className="metric-more" data-open={open ? true : undefined} aria-hidden={!open}>
      <div>
        <p className="metric-name">{t.cards.title[sm]}</p>
        <div className="table-scroll bubble">
          <table className="rank-table metric-table">
            <thead>
              <tr>
                <th scope="col">{t.corpus}</th>
                <th scope="col" className="num">golangci-lint</th>
                <th scope="col" className="num">vxlint</th>
                <th scope="col" className="num">×</th>
                {sm === 'warm' ? <th scope="col" className="num">{t.cards.ci}</th> : null}
                <th scope="col" className="num">{t.cards.runs}</th>
              </tr>
            </thead>
            <tbody>
              {rows.map((r) => {
                const rx = ratio(r, sm);
                return (
                  <tr key={r.corpus.id}>
                    <th scope="row">
                      <span className="mono">
                        <CorpusLink refs={bench.refs} id={r.corpus.id} lang={lang}>
                          {r.corpus.name}
                        </CorpusLink>
                      </span>
                      <span className="metric-repo">
                        {t.corpora[r.corpus.id]}
                        {r.corpus.size ? ` · ${r.corpus.size}` : ''}
                      </span>
                    </th>
                    <td className="num">{fmt(value(r, sm, 'base'), sunit, lang) ?? '—'}</td>
                    <td className="num ours">{fmt(value(r, sm, 'ours'), sunit, lang) ?? '—'}</td>
                    <td className="num">{rx ? <strong>{times(rx, lang)}</strong> : '—'}</td>
                    {sm === 'warm' ? <td className="num">{r.ci ? `${times(r.ci.lo, lang)}–${times(r.ci.hi, lang)}` : '—'}</td> : null}
                    <td className="num">{(sm === 'cold' ? r.base.cold.runs : r.base.warm.runs) ?? '—'}</td>
                  </tr>
                );
              })}
            </tbody>
          </table>
        </div>
        <a className="tool-bench-more" href={`${lang === 'en' ? '' : '/pt-br'}${docsRoute}/guide/linter/benchmarks`}>
          {t.cards.all}
        </a>
      </div>
    </div>
    </div>
  );
}

function Overview({ bench, lang, t }: { bench: BenchViewData; lang: Lang; t: ViewsCopy }) {
  return (
    <div className="views-body">
      <OverviewCards bench={bench} lang={lang} t={t} />
    </div>
  );
}

function Results({ bench, lang, t }: { bench: BenchViewData; lang: Lang; t: ViewsCopy }) {
  const [corpusId, setCorpusId] = useState('prometheus');
  const [metric, setMetric] = useState<Metric>('s');
  const corpus: Corpus = bench.corpora.find((c) => c.id === corpusId) ?? bench.corpora[0]!;
  const nf = new Intl.NumberFormat(locale(lang));
  return (
    <div className="views-body">
      <div className="results-controls">
        <Segmented label={t.corpus} value={corpus.id} options={bench.corpora.map((c) => c.id)} names={Object.fromEntries(bench.corpora.map((c) => [c.id, c.name]))} onChange={setCorpusId} mono />
        <Segmented label={t.metric.s} value={metric} options={metrics} names={t.metric} onChange={setMetric} />
        <CorpusButton refs={bench.refs} id={corpus.id} lang={lang} />
      </div>
      <p className="corpus-line">
        <CorpusLink refs={bench.refs} id={corpus.id} lang={lang}>
          {corpus.repo.replace('https://github.com/', '')}
        </CorpusLink> · {t.corpora[corpus.id]}
        {corpus.size ? ` · ${corpus.size}` : ''}
        {corpus.files ? ` · ${nf.format(corpus.files)} ${t.goFiles}` : ''}
        {corpus.pin ? ` · ${t.commit} ${corpus.pin}` : ''} · {t.metric[metric]} ({t.unit[metric]})
      </p>
      {corpus.groups.map((g) => (
        <section key={g.title} className="rank-group" data-kind={g.kind}>
          <h4>
            <span className={`${badge()} group-kind`}>{g.kind === 'same' ? t.same : g.kind === 'other' ? t.other : t.parser}</span>
            {g.kind === 'same' ? (
              <span className="group-title">
                {t.titles[g.title] ?? g.title} · {nf.format(g.rows[0]?.findings ?? 0)} {t.findings}
              </span>
            ) : null}
          </h4>
          <Ranked group={g} metric={metric} lang={lang} t={t} setup={g.kind !== 'same'} />
        </section>
      ))}
      <p className="scenario-help">
        {t.scenarioHelp.warm} {t.scenarioHelp.cold} {t.scenarioHelp.cached}
      </p>
    </div>
  );
}

function Evolution({ bench, lang, t }: { bench: BenchViewData; lang: Lang; t: ViewsCopy }) {
  const width = 640;
  const height = 220;
  const pad = 40;
  return (
    <div className="views-body">
      <p className="view-lead">{t.evolution.lead}</p>
      <div className="evolution-grid">
        {bench.evolution.map((series) => {
          const max = Math.max(...series.points.map((p) => p.s)) * 1.15;
          const x = (i: number) => pad + (i * (width - 2 * pad)) / Math.max(1, series.points.length - 1);
          const y = (s: number) => height - pad - (s / max) * (height - 2 * pad);
          const path = series.points.map((p, i) => `${i ? 'L' : 'M'}${x(i).toFixed(1)},${y(p.s).toFixed(1)}`).join(' ');
          return (
            <figure key={series.corpus} className="evolution bubble">
              <figcaption>
                <CorpusLink refs={bench.refs} id={series.corpus} lang={lang} /> · {t.evolution.time}
              </figcaption>
              <svg viewBox={`0 0 ${width} ${height}`} role="img" aria-label={`${series.corpus}: ${series.points.map((p) => `${p.session} ${fmt(p.s, 's', lang)}`).join(', ')}`}>
                <line x1={pad} y1={height - pad} x2={width - pad} y2={height - pad} className="axis" />
                <path d={path} className="line" />
                {series.points.map((p, i) => (
                  <g key={p.session}>
                    <circle cx={x(i)} cy={y(p.s)} r="5" className="dot" />
                    <text x={x(i)} y={y(p.s) - 12} textAnchor="middle" className="value">
                      {fmt(p.s, 's', lang)}
                    </text>
                    <text x={x(i)} y={height - pad + 18} textAnchor="middle" className="label">
                      {i + 1}
                    </text>
                  </g>
                ))}
              </svg>
              <ol className="evolution-legend">
                {series.points.map((p) => (
                  <li key={p.session}>
                    <span>{p.session}</span>
                    <span>{p.date}</span>
                    <span className="num">{fmt(p.s, 's', lang)}</span>
                  </li>
                ))}
              </ol>
            </figure>
          );
        })}
      </div>
    </div>
  );
}

function Proofs({ bench, lang, t }: { bench: BenchViewData; lang: Lang; t: ViewsCopy }) {
  const nf = new Intl.NumberFormat(locale(lang));
  const intervals = bench.intervals.filter((i) => i.session === 'golangci-equal-2026-11-22');
  return (
    <div className="views-body">
      <p className="view-lead">{t.proofs.parityLead}</p>
      <div className="table-scroll bubble" tabIndex={0} role="region" aria-label={t.views.proofs}>
        <table className="rank-table">
          <thead>
            <tr>
              <th scope="col">{t.corpus}</th>
              <th scope="col">{t.proofs.rule}</th>
              <th scope="col">{t.proofs.reference}</th>
              <th scope="col" className="num">
                {t.proofs.ours}
              </th>
              <th scope="col" className="num">
                {t.proofs.theirs}
              </th>
              <th scope="col">{t.proofs.identical}</th>
            </tr>
          </thead>
          <tbody>
            {bench.parity.map((p) => (
              <tr key={`${p.corpus}-${p.rule}-${p.reference}`}>
                <td className="mono">
                  <CorpusLink refs={bench.refs} id={p.corpus} lang={lang} />
                </td>
                <td className="mono">{p.rule}</td>
                <td>{p.reference}</td>
                <td className="num">{nf.format(p.ours)}</td>
                <td className="num">{nf.format(p.theirs)}</td>
                <td>{p.ours === p.theirs ? <span className="ok">✓</span> : '✗'}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
      <p className="view-lead">{t.proofs.ciLead}</p>
      <div className="table-scroll bubble" tabIndex={0} role="region" aria-label={t.proofs.ci}>
        <table className="rank-table">
          <thead>
            <tr>
              <th scope="col">{t.corpus}</th>
              <th scope="col">{t.proofs.session}</th>
              <th scope="col" className="num">
                {t.proofs.runs}
              </th>
              <th scope="col" className="num">
                {t.proofs.ratio}
              </th>
              <th scope="col" className="num">
                {t.proofs.ci}
              </th>
            </tr>
          </thead>
          <tbody>
            {intervals.map((i) => (
              <tr key={`${i.corpus}-${i.session}`} data-ours>
                <td className="mono">
                  <CorpusLink refs={bench.refs} id={i.corpus} lang={lang} />
                </td>
                <td className="mono">{i.session}</td>
                <td className="num">{i.runs}</td>
                <td className="num">
                  <strong>{times(i.ratio, lang)}</strong>
                </td>
                <td className="num">
                  {times(i.lo, lang)} – {times(i.hi, lang)}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
      <p className="links-line">
        <a href={`${lang === 'en' ? '' : '/pt-br'}${docsRoute}/learn/benchmark-methodology`}>{t.proofs.method}</a> · <a href={`${repoUrl}/blob/main/docs/benchmarks/history.jsonl`}>{t.proofs.history}</a>
      </p>
    </div>
  );
}

function Hood({ bench, t }: { bench: BenchViewData; t: ViewsCopy }) {
  return (
    <div className="views-body">
      <p className="view-lead">{t.hood.lead}</p>
      <div className="table-scroll bubble" tabIndex={0} role="region" aria-label={t.views.hood}>
        <table className="rank-table text-table">
          <thead>
            <tr>
              <th scope="col">{t.hood.tactic}</th>
              <th scope="col">{t.hood.status}</th>
              <th scope="col">{t.hood.before}</th>
              <th scope="col">{t.hood.after}</th>
            </tr>
          </thead>
          <tbody>
            {bench.tactics.map((x) => (
              <tr key={x.name} data-ours={/^kept/i.test(x.status) || undefined}>
                <th scope="row">{x.name}</th>
                <td>
                  <span className="tactic-status">
                    {x.status}
                  </span>
                </td>
                <td>{x.before}</td>
                <td>{x.after}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}

function MarketView({ bench, t }: { bench: BenchViewData; t: ViewsCopy }) {
  const m = bench.market.vxlint;
  return (
    <div className="views-body">
      <p className="view-lead">{t.market.checklistLead}</p>
      <div className="table-scroll bubble" tabIndex={0} role="region" aria-label={t.market.feature}>
        <table className="rank-table text-table">
          <thead>
            <tr>
              <th scope="col">{t.market.feature}</th>
              <th scope="col">{t.market.peers}</th>
              <th scope="col">{t.market.status}</th>
            </tr>
          </thead>
          <tbody>
            {m.completeness.map((f) => (
              <tr key={f.feature}>
                <th scope="row">{f.feature}</th>
                <td>{f.peers}</td>
                <td>
                  <span className="tactic-status">
                    {f.status}
                  </span>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
      <p className="view-lead">{t.market.landscapeLead}</p>
      <div className="table-scroll bubble" tabIndex={0} role="region" aria-label={t.market.approach}>
        <table className="rank-table text-table">
          <thead>
            <tr>
              <th scope="col">{t.tool}</th>
              <th scope="col">{t.market.approach}</th>
              <th scope="col">{t.market.measured}</th>
              <th scope="col">{t.market.license}</th>
            </tr>
          </thead>
          <tbody>
            {m.landscape.map((l) => (
              <tr key={l.tool}>
                <th scope="row">{l.source ? <a href={l.source}>{l.tool}</a> : l.tool}</th>
                <td>{l.approach}</td>
                <td>{l.numbers}</td>
                <td className="mono">{l.license}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}

/** The benchmark views of vxlint: overview cards, ranked results, evolution, proofs, tactics and the market. */
export function BenchViews({ bench, lang, t }: { bench: BenchViewData; lang: Lang; t: ViewsCopy }) {
  const [view, setView] = useState<View>('overview');
  return (
    <div className="bench-views">
      <SectionBoundary lang={lang}>
        <RankedChart bench={bench} lang={lang} />
      </SectionBoundary>
      <SectionBoundary lang={lang}>
        <CasesView bench={bench} lang={lang} />
      </SectionBoundary>
      <Segmented label={t.views.overview} value={view} options={views} names={t.views} onChange={setView} tabs />
      <SectionBoundary lang={lang} key={view}>
      <div role="tabpanel" aria-label={t.views[view]} className="views-panel">
        {view === 'overview' ? <Overview bench={bench} lang={lang} t={t} /> : null}
        {view === 'results' ? <Results bench={bench} lang={lang} t={t} /> : null}
        {view === 'evolution' ? <Evolution bench={bench} lang={lang} t={t} /> : null}
        {view === 'proofs' ? <Proofs bench={bench} lang={lang} t={t} /> : null}
        {view === 'hood' ? <Hood bench={bench} t={t} /> : null}
        {view === 'market' ? <MarketView bench={bench} t={t} /> : null}
      </div>
      </SectionBoundary>
      <p className="machine">
        {t.machine}: {bench.machine}.
      </p>
    </div>
  );
}
