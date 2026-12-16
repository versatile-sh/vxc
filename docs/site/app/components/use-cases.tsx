import { use } from 'react';
import type { UseCaseRow } from '@/lib/bench-model';
import type { Lang } from '@/lib/i18n';
import { CorpusLink } from './corpus-link';
import type { Refs } from '@/lib/corpora';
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

function fmt(v: number, lang: Lang, d = 1) {
  return new Intl.NumberFormat(lang === 'en' ? 'en-US' : 'pt-BR', { maximumFractionDigits: d }).format(v);
}

function sec(s: number, lang: Lang) {
  return s < 1 ? `${fmt(s * 1000, lang, 0)} ms` : `${fmt(s, lang, s < 10 ? 2 : 1)} s`;
}

function Row({ r, lang, refs }: { r: UseCaseRow; lang: Lang; refs: Refs }) {
  const t = copy[lang];
  const measured = r.status === 'measured' && r.incumbentWallS != null && r.vxcWallS != null && r.wallRatio != null;
  return (
    <li className="bubble" data-pending={measured ? undefined : true}>
      <span className="uc-label">
        <span className="ranked-name">{t.names[r.useCase] ?? r.useCase}</span>
        <span className="ranked-setup">
          <CorpusLink refs={refs} id={r.corpus} lang={lang} /> · {r.scope} · {r.mode} · {r.tool} vs {r.incumbent}
          {r.findings != null ? ` · ${fmt(r.findings, lang, 0)} ${t.findings}` : ''}
        </span>
      </span>
      {measured ? (
        <>
          <span className="uc-bars">
            <span className="uc-bar-line">
              <span className="lin-bar" style={{ ['--w' as string]: '100%' }} />
              <span className="ranked-time">{sec(r.incumbentWallS!, lang)}</span>
            </span>
            <span className="uc-bar-line" data-ours>
              <span className="lin-bar" style={{ ['--w' as string]: `max(4px, ${(r.vxcWallS! / r.incumbentWallS!) * 100}%)` }} />
              <span className="ranked-time">
                {r.tool} {sec(r.vxcWallS!, lang)}
              </span>
            </span>
          </span>
          <span className="uc-ratio">
            <strong>
              {fmt(r.wallRatio!, lang)}× {t.faster}
            </strong>
            <span className="ranked-setup">
              {r.wallRatioCI95 ? `${t.ci} ${fmt(r.wallRatioCI95[0], lang)}–${fmt(r.wallRatioCI95[1], lang)}× · ` : ''}
              {r.pBelow && r.pValue != null ? `p < ${r.pValue} · ` : ''}
              {r.runs} {t.runs}
              {r.cpuRatio ? ` · ${fmt(r.cpuRatio, lang)}× ${t.cpu}` : ''}
            </span>
          </span>
        </>
      ) : (
        <>
          <span className="missing">{t.pending}</span>
          <span />
        </>
      )}
    </li>
  );
}

/** The use-case rows of data.json as charts: incumbent against vxc to scale, the ratio with its interval, pending rows marked. */
export function UseCases() {
  const ctx = use(BenchContext);
  const data = ctx?.bench.usecases;
  if (!ctx || !data) return null;
  const rows = [...data.rows].sort((a, b) => (b.wallRatio ?? -1) - (a.wallRatio ?? -1));
  return (
    <section className="uc-view bubble" data-vxc-data="" aria-label={copy[ctx.lang].title}>
      <p className="ranked-note">{data.scope}</p>
      <ol className="uc-rows">
        {rows.map((r) => (
          <Row key={r.id} r={r} lang={ctx.lang} refs={ctx.bench.refs} />
        ))}
      </ol>
    </section>
  );
}
