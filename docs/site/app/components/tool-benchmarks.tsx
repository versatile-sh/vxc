import { createContext, use } from 'react';
import { Link } from '@/components/site-link';
import { Badge } from '@/kit';
import '../bench.css';
import type { Bench } from '@/lib/bench-model';
import { viewsCopy } from '@/lib/bench-copy';
import { prefix, type Lang } from '@/lib/i18n';
import { BenchViews } from './bench-views';
import { TitleLevel } from './bench-title';
import { OverviewCards } from './bench-overview';
import { RankedChart } from './ranked-chart';
import { Verdicts } from './verdicts';
import { ToolRanking } from './tool-ranking';
import type { RankTool } from '@/lib/tool-ranks';

/** The benchmark data a docs page was built with, when its source includes ToolBenchmarks. */
export const BenchContext = createContext<Data | null>(null);

const more: Record<Lang, { all: string; parity: (n: number, rules: number) => string }> = {
  en: { all: 'All vxlint benchmarks', parity: (n, rules) => `Same findings as the reference tool in all ${n} parity runs, across ${rules} rules.` },
  'pt-br': { all: 'Todos os benchmarks do vxlint', parity: (n, rules) => `Mesmos achados da ferramenta de referência nas ${n} execuções de paridade, em ${rules} regras.` },
};

type Shown = { tool: 'vxlint' | RankTool; compact?: boolean };
type Data = { bench: Bench; lang: Lang };

/** A tool's benchmarks: vxlint's full tabbed views (or, compact, the cards, the parity line and the top of the ranking); for vxfmt, vxtest, the parser and the resolver, their verdict and ranked tables. A page that opens with them says `level={2}`. */
export function ToolBenchmarks({ level = 3, ...shown }: Shown & { level?: 2 | 3 }) {
  const data = use(BenchContext);
  if (!data) return null;
  return (
    <TitleLevel value={level}>
      <Benchmarks {...data} {...shown} />
    </TitleLevel>
  );
}

function Benchmarks({ bench, lang, tool, compact = false }: Data & Shown) {
  if (tool !== 'vxlint') return <ToolRanking bench={bench} lang={lang} tool={tool} />;
  const t = viewsCopy[lang];
  if (!compact)
    return (
      <>
        <Verdicts verdicts={bench.verdicts} lang={lang} tool="vxlint" />
        <BenchViews bench={bench} lang={lang} t={t} />
      </>
    );
  const identical = bench.parity.filter((p) => p.ours === p.theirs);
  return (
    <section className="tool-bench bx not-prose" data-vxc-data="" aria-label={t.views.overview}>
      <Verdicts verdicts={bench.verdicts} lang={lang} tool={tool} compact />
      <RankedChart bench={bench} lang={lang} />
      <OverviewCards bench={bench} lang={lang} t={t} />
      <p className="parity-line">
        <Badge tone="good">✓</Badge> {more[lang].parity(identical.length, new Set(identical.map((p) => p.rule)).size)}
      </p>
      <p className="bx-links">
        <Link className="tool-bench-more" to={`${prefix(lang)}/docs/guide/linter/benchmarks`}>
          {more[lang].all}
        </Link>
      </p>
    </section>
  );
}
