import { createContext, use } from 'react';
import { Link } from 'react-router';
import type { Bench } from '@/lib/bench-model';
import { viewsCopy } from '@/lib/bench-copy';
import { prefix, type Lang } from '@/lib/i18n';
import { BenchViews, OverviewCards } from './bench-views';
import { RankedChart } from './ranked-chart';

/** The benchmark data a docs page was built with, when its source includes ToolBenchmarks. */
export const BenchContext = createContext<{ bench: Bench; lang: Lang } | null>(null);

const more: Record<Lang, { all: string; parity: (n: number, rules: number) => string }> = {
  en: { all: 'All vxlint benchmarks →', parity: (n, rules) => `Same findings as the reference tool in all ${n} parity runs, across ${rules} rules.` },
  'pt-br': { all: 'Todos os benchmarks do vxlint →', parity: (n, rules) => `Mesmos achados da ferramenta de referência nas ${n} execuções de paridade, em ${rules} regras.` },
};

/** A tool's benchmarks: the full tabbed views, or with compact the cards, the parity line and the top of the ranking. */
export function ToolBenchmarks({ tool, compact = false }: { tool: 'vxlint'; compact?: boolean }) {
  const ctx = use(BenchContext);
  if (!ctx || tool !== 'vxlint') return null;
  const { bench, lang } = ctx;
  const t = viewsCopy[lang];
  if (!compact) return <BenchViews bench={bench} lang={lang} t={t} />;
  const identical = bench.parity.filter((p) => p.ours === p.theirs);
  return (
    <section className="tool-bench" aria-label={t.views.overview}>
      <RankedChart bench={bench} lang={lang} />
      <OverviewCards bench={bench} lang={lang} t={t} />
      <p className="parity-line">
        <span className="ok">✓</span> {more[lang].parity(identical.length, new Set(identical.map((p) => p.rule)).size)}
      </p>
      <Link className="tool-bench-more" to={`${prefix(lang)}/docs/guide/linter/benchmarks`}>
        {more[lang].all}
      </Link>
    </section>
  );
}
