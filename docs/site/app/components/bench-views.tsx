import { useState } from 'react';
import { Segmented } from '@/kit/segmented';
import type { View, ViewsCopy } from '@/lib/bench-copy';
import type { BenchViewData } from '@/lib/bench-model';
import type { Lang } from '@/lib/i18n';
import { SectionBoundary } from './boundary';
import { CasesView } from './cases-view';
import { OverviewCards } from './bench-overview';
import { Hood, MarketView } from './bench-field';
import { Evolution, Proofs, Results } from './bench-panels';
import { RankedChart } from './ranked-chart';

const views: View[] = ['overview', 'results', 'evolution', 'proofs', 'hood', 'market'];

function Tabs({ bench, lang, t }: { bench: BenchViewData; lang: Lang; t: ViewsCopy }) {
  const [view, setView] = useState<View>('overview');
  return (
    <>
      <div className="bx not-prose">
        <div className="bx-controls">
          <Segmented label={t.views.overview} value={view} choices={views.map((v) => ({ value: v, label: t.views[v] }))} onChange={setView} />
        </div>
      </div>
      <SectionBoundary lang={lang} key={view}>
        <div role="region" aria-label={t.views[view]} className="views-panel not-prose">
          {view === 'overview' ? <OverviewCards bench={bench} lang={lang} t={t} /> : null}
          {view === 'results' ? <Results bench={bench} lang={lang} t={t} /> : null}
          {view === 'evolution' ? <Evolution bench={bench} lang={lang} t={t} /> : null}
          {view === 'proofs' ? <Proofs bench={bench} lang={lang} t={t} /> : null}
          {view === 'hood' ? <Hood bench={bench} t={t} /> : null}
          {view === 'market' ? <MarketView bench={bench} t={t} /> : null}
        </div>
      </SectionBoundary>
    </>
  );
}

/** The benchmark views of vxlint: overview cards, ranked results, evolution, proofs, tactics and the market. */
export function BenchViews({ bench, lang, t }: { bench: BenchViewData; lang: Lang; t: ViewsCopy }) {
  return (
    <div className="bench-views">
      <SectionBoundary lang={lang}>
        <RankedChart bench={bench} lang={lang} />
      </SectionBoundary>
      <SectionBoundary lang={lang}>
        <CasesView bench={bench} lang={lang} />
      </SectionBoundary>
      <Tabs bench={bench} lang={lang} t={t} />
      <p className="machine bx-note">
        {t.machine}: {bench.machine}.
      </p>
    </div>
  );
}
