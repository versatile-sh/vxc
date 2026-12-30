import { useState } from 'react';
import { Badge } from '@/kit';
import { Select } from '@/kit/form';
import { Segmented } from '@/kit/segmented';
import type { Metric, ViewsCopy } from '@/lib/bench-copy';
import { fmt, times } from '@/lib/bench-format';
import type { BenchGroup, BenchRow, BenchViewData, Corpus, Measure } from '@/lib/bench-model';
import { upTo } from '@/lib/format';
import type { Lang } from '@/lib/i18n';
import { docsRoute, repoUrl } from '@/lib/shared';
import { BenchTitle } from './bench-title';
import { CorpusLink } from './corpus-link';
import { Bars, type BarRow } from './ranked-chart';

const metrics: Metric[] = ['s', 'cpu', 'rss'];

function Ranked({ group, metric, lang, t, setup }: { group: BenchGroup; metric: Metric; lang: Lang; t: ViewsCopy; setup: boolean }) {
  const value = (m: Measure) => m[metric];
  const rows = [...group.rows].sort((a, b) => (value(a.warm) ?? value(a.cold) ?? Infinity) - (value(b.warm) ?? value(b.cold) ?? Infinity));
  const warmValues = rows.map((r) => value(r.warm)).filter((v): v is number => v !== null && v > 0);
  const best = warmValues.length ? Math.min(...warmValues) : null;
  const max = warmValues.length ? Math.max(...warmValues) : 1;
  const bars: BarRow[] = rows.map((r, i) => {
    const warm = value(r.warm);
    const cold = value(r.cold);
    const missing = r.status === 'killed' ? t.killed : t.notMeasured;
    return {
      key: `${r.tool}-${i}`,
      ours: r.ours,
      name: `${i + 1}. ${r.tool}`,
      note: setup ? r.work : null,
      lines: warm === null ? [] : [{ value: warm, text: fmt(warm, metric, lang), ours: r.ours }],
      ...(warm === null ? { pending: `${t.scenario.warm}: ${missing}` } : {}),
      aside: (
        <>
          {warm !== null && best ? <span>{t.vsBest} {warm === best ? <strong>1×</strong> : times(warm / best, lang)}</span> : null}
          <span>
            {t.scenario.cold}: {cold !== null ? fmt(cold, metric, lang) : r.ours && group.kind === 'same' ? t.noCache : missing}
          </span>
        </>
      ),
    };
  });
  return <Bars rows={bars} max={max} className="rank-rows" />;
}

/** Every tool on one repository, group by group. */
export function Results({ bench, lang, t }: { bench: BenchViewData; lang: Lang; t: ViewsCopy }) {
  const [corpusId, setCorpusId] = useState('prometheus');
  const [metric, setMetric] = useState<Metric>('s');
  const corpus: Corpus = bench.corpora.find((c) => c.id === corpusId) ?? bench.corpora[0]!;
  return (
    <div className="views-body bx">
      <div className="results-controls bx-controls">
        <Select label={t.corpus} value={corpus.id} items={bench.corpora.map((c) => ({ value: c.id, label: c.name }))} onChange={setCorpusId} />
        <Segmented label={t.metric.s} value={metric} choices={metrics.map((m) => ({ value: m, label: t.metric[m] }))} onChange={(v) => setMetric(v as Metric)} />
      </div>
      <p className="corpus-line bx-muted">
        <CorpusLink refs={bench.refs} id={corpus.id} lang={lang}>
          {corpus.repo.replace('https://github.com/', '')}
        </CorpusLink> · {t.corpora[corpus.id]}
        {corpus.size ? ` · ${corpus.size}` : ''}
        {corpus.files ? ` · ${upTo(lang, corpus.files, 3)} ${t.goFiles}` : ''}
        {corpus.pin ? ` · ${t.commit} ${corpus.pin}` : ''} · {t.metric[metric]} ({t.unit[metric]})
      </p>
      {corpus.groups.map((g) => (
        <section key={g.title} className="rank-group bx" data-kind={g.kind}>
          <div className="bx-head">
            <BenchTitle sub>{g.kind === 'same' ? t.same : g.kind === 'other' ? t.other : t.parser}</BenchTitle>
            {g.kind === 'same' ? (
              <p className="group-title bx-muted">
                {t.titles[g.title] ?? g.title} · {upTo(lang, g.rows[0]?.findings ?? 0, 3)} {t.findings}
              </p>
            ) : null}
          </div>
          <Ranked group={g} metric={metric} lang={lang} t={t} setup={g.kind !== 'same'} />
        </section>
      ))}
      <p className="scenario-help bx-note">
        {t.scenarioHelp.warm} {t.scenarioHelp.cold} {t.scenarioHelp.cached}
      </p>
    </div>
  );
}

/** The time of each recorded session. */
export function Evolution({ bench, lang, t }: { bench: BenchViewData; lang: Lang; t: ViewsCopy }) {
  return (
    <div className="views-body bx">
      <p className="view-lead">{t.evolution.lead}</p>
      {bench.evolution.map((series) => {
        const max = Math.max(...series.points.map((p) => p.s));
        return (
          <figure key={series.corpus} className="evolution bx">
            <figcaption>
              <CorpusLink refs={bench.refs} id={series.corpus} lang={lang} /> · {t.evolution.time}
            </figcaption>
            <Bars
              max={max}
              className="evolution-legend"
              rows={series.points.map((p, i) => ({
                key: p.session,
                ours: i === series.points.length - 1,
                name: p.date,
                note: p.session,
                lines: [{ value: p.s, text: fmt(p.s, 's', lang), ours: i === series.points.length - 1 }],
              }))}
            />
          </figure>
        );
      })}
    </div>
  );
}

/** The parity runs and the confidence intervals. */
export function Proofs({ bench, lang, t }: { bench: BenchViewData; lang: Lang; t: ViewsCopy }) {
  const intervals = bench.intervals.filter((i) => i.session === 'golangci-equal-2026-11-22');
  return (
    <div className="views-body bx">
      <p className="view-lead">{t.proofs.parityLead}</p>
      <table className="bx-table bx-stack">
        <thead>
          <tr>
            <th scope="col">{t.corpus}</th>
            <th scope="col">{t.proofs.rule}</th>
            <th scope="col" className="bx-num">
              {t.proofs.ours} / {t.proofs.theirs}
            </th>
            <th scope="col">{t.proofs.identical}</th>
          </tr>
        </thead>
        <tbody>
          {bench.parity.map((p) => (
            <tr key={`${p.corpus}-${p.rule}-${p.reference}`}>
              <th scope="row">
                <CorpusLink refs={bench.refs} id={p.corpus} lang={lang} />
              </th>
              <td data-label={t.proofs.rule}>
                <code>{p.rule}</code>
                <span className="bx-sub">{p.reference}</span>
              </td>
              <td className="bx-num" data-label={`${t.proofs.ours} / ${t.proofs.theirs}`}>
                {upTo(lang, p.ours, 3)} / {upTo(lang, p.theirs, 3)}
              </td>
              <td data-label={t.proofs.identical}>
                <Badge tone={p.ours === p.theirs ? 'good' : 'bad'}>{p.ours === p.theirs ? '✓' : '✗'}</Badge>
              </td>
            </tr>
          ))}
        </tbody>
      </table>
      <p className="view-lead">{t.proofs.ciLead}</p>
      <table className="bx-table bx-stack">
        <thead>
          <tr>
            <th scope="col">{t.corpus}</th>
            <th scope="col">{t.proofs.session}</th>
            <th scope="col" className="bx-num">
              {t.proofs.ratio}
            </th>
            <th scope="col" className="bx-num">
              {t.proofs.ci}
            </th>
          </tr>
        </thead>
        <tbody>
          {intervals.map((i) => (
            <tr key={`${i.corpus}-${i.session}`} data-ours>
              <th scope="row">
                <CorpusLink refs={bench.refs} id={i.corpus} lang={lang} />
              </th>
              <td data-label={t.proofs.session}>
                <code>{i.session}</code>
                <span className="bx-sub">
                  {t.proofs.runs}: {i.runs}
                </span>
              </td>
              <td className="bx-num" data-label={t.proofs.ratio}>
                <strong>{times(i.ratio, lang)}</strong>
              </td>
              <td className="bx-num" data-label={t.proofs.ci}>
                {times(i.lo, lang)} – {times(i.hi, lang)}
              </td>
            </tr>
          ))}
        </tbody>
      </table>
      <p className="links-line bx-links">
        <a href={`${lang === 'en' ? '' : '/pt-br'}${docsRoute}/learn/benchmark-methodology`}>{t.proofs.method}</a>
        <a href={`${repoUrl}/blob/main/docs/benchmarks/history.jsonl`}>{t.proofs.history}</a>
      </p>
    </div>
  );
}
