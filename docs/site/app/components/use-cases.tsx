import { use } from 'react';
import type { UseCaseRow } from '@/lib/bench-model';
import { duration, upTo } from '@/lib/format';
import type { Lang } from '@/lib/i18n';
import { CorpusLink } from './corpus-link';
import type { Refs } from '@/lib/corpora';
import { Bars, type BarRow } from './ranked-chart';
import { BenchContext } from './tool-benchmarks';

const copy: Record<Lang, { names: Record<string, string>; pending: string; faster: string; ci: string; runs: string; cpu: string; findings: string; title: string }> = {
  en: {
    names: { 'inner-loop': 'Inner loop', 'pr-ci': 'Pull-request CI', 'full-run': 'Monorepo full run', nightly: 'Nightly', 'merge-queue': 'Merge queue' },
    pending: 'pending measurement',
    faster: 'faster',
    ci: '95% CI',
    runs: 'runs',
    cpu: 'less CPU',
    findings: 'findings in both',
    title: 'Measured use cases',
  },
  'pt-br': {
    names: { 'inner-loop': 'Ciclo interno', 'pr-ci': 'CI de pull request', 'full-run': 'Execução completa do monorepo', nightly: 'Noturna', 'merge-queue': 'Fila de merge' },
    pending: 'medição pendente',
    faster: 'mais rápido',
    ci: 'IC 95%',
    runs: 'execuções',
    cpu: 'menos CPU',
    findings: 'achados nos dois',
    title: 'Casos de uso medidos',
  },
};

function row(r: UseCaseRow, lang: Lang, refs: Refs): BarRow {
  const t = copy[lang];
  const base = {
    key: r.id,
    name: t.names[r.useCase] ?? r.useCase,
    note: (
      <>
        <CorpusLink refs={refs} id={r.corpus} lang={lang} /> · {r.scope} · {r.mode} · {r.tool} vs {r.incumbent}
        {r.findings != null ? ` · ${upTo(lang, r.findings, 0)} ${t.findings}` : ''}
      </>
    ),
  };
  if (r.status !== 'measured' || r.incumbentWallS == null || r.vxcWallS == null || r.wallRatio == null) return { ...base, lines: [], pending: t.pending };
  return {
    ...base,
    lines: [
      { name: r.incumbent, value: 1, text: duration(lang, r.incumbentWallS) },
      { name: r.tool, value: r.vxcWallS / r.incumbentWallS, text: duration(lang, r.vxcWallS), ours: true },
    ],
    aside: (
      <>
        <strong>{upTo(lang, r.wallRatio, 1)}×</strong>
        <span>{t.faster}</span>
        <span>
          {r.wallRatioCI95 ? `${t.ci} ${upTo(lang, r.wallRatioCI95[0], 1)}–${upTo(lang, r.wallRatioCI95[1], 1)}× · ` : ''}
          {r.pBelow && r.pValue != null ? `p < ${r.pValue} · ` : ''}
          {r.runs} {t.runs}
          {r.cpuRatio ? ` · ${upTo(lang, r.cpuRatio, 1)}× ${t.cpu}` : ''}
        </span>
      </>
    ),
  };
}

/** The use-case rows of data.json as charts: incumbent against vxc, each pair on its own scale, the ratio with its interval, pending rows marked. */
export function UseCases() {
  const ctx = use(BenchContext);
  const data = ctx?.bench.usecases;
  if (!ctx || !data) return null;
  const rows = [...data.rows].sort((a, b) => (b.wallRatio ?? -1) - (a.wallRatio ?? -1));
  return (
    <section className="uc-view bx k-card bx-box not-prose" data-vxc-data="" aria-label={copy[ctx.lang].title}>
      <p className="bx-muted">{data.scope}</p>
      <Bars rows={rows.map((r) => row(r, ctx.lang, ctx.bench.refs))} max={1} className="uc-rows" />
    </section>
  );
}
