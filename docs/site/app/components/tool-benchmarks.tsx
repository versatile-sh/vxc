import { createContext, use } from 'react';
import { Link } from 'react-router';
import type { Bench } from '@/lib/bench-model';
import { viewsCopy } from '@/lib/bench-copy';
import { prefix, type Lang } from '@/lib/i18n';
import { BenchViews, OverviewCards } from './bench-views';
import { RankedChart } from './ranked-chart';
import { Verdicts } from './verdicts';

/** The benchmark data a docs page was built with, when its source includes ToolBenchmarks. */
export const BenchContext = createContext<{ bench: Bench; lang: Lang } | null>(null);

const fmtCopy: Record<Lang, { title: string; lead: string; tool: string; why: string; time: string; pending: string }> = {
  en: { title: 'vxfmt benchmarks', lead: 'The formatters vxfmt is measured against. Timings are being taken with the same method as vxlint’s; until they land, every cell says so.', tool: 'Formatter', why: 'Why it is a peer', time: 'Wall time', pending: 'pending measurement' },
  'pt-br': { title: 'Benchmarks do vxfmt', lead: 'Os formatadores contra os quais o vxfmt é medido. As medições seguem o mesmo método do vxlint; até chegarem, cada célula diz isso.', tool: 'Formatador', why: 'Por que é um par', time: 'Tempo de parede', pending: 'medição pendente' },
};

const testCopy: Record<Lang, { title: string; lead: string; tool: string }> = {
  en: { title: 'vxtest benchmarks', lead: 'The test runners vxtest is measured against. Timings are pending measurement; until they land, every cell says so.', tool: 'Test runner' },
  'pt-br': { title: 'Benchmarks do vxtest', lead: 'Os executores de testes contra os quais o vxtest é medido. As medições estão pendentes; até chegarem, cada célula diz isso.', tool: 'Executor de testes' },
};

function PeerBaseline({ tool, peers, lang }: { tool: 'vxfmt' | 'vxtest'; peers: { tool: string; why: string }[]; lang: Lang }) {
  const t = { ...fmtCopy[lang], ...(tool === 'vxtest' ? testCopy[lang] : {}) };
  return (
    <section className="tool-bench" aria-label={t.title}>
      <p className="ranked-note">{t.lead}</p>
      <div className="table-scroll">
        <table className="rank-table text-table">
          <thead>
            <tr>
              <th scope="col">{t.tool}</th>
              <th scope="col">{t.why}</th>
              <th scope="col" className="num">{t.time}</th>
            </tr>
          </thead>
          <tbody>
            <tr data-ours>
              <th scope="row" className="tool">{tool}</th>
              <td />
              <td className="num"><span className="missing">{t.pending}</span></td>
            </tr>
            {peers.map((p) => (
              <tr key={p.tool}>
                <th scope="row" className="tool">{p.tool}</th>
                <td>{p.why}</td>
                <td className="num"><span className="missing">{t.pending}</span></td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </section>
  );
}

const more: Record<Lang, { all: string; parity: (n: number, rules: number) => string }> = {
  en: { all: 'All vxlint benchmarks →', parity: (n, rules) => `Same findings as the reference tool in all ${n} parity runs, across ${rules} rules.` },
  'pt-br': { all: 'Todos os benchmarks do vxlint →', parity: (n, rules) => `Mesmos achados da ferramenta de referência nas ${n} execuções de paridade, em ${rules} regras.` },
};

/** A tool's benchmarks: the full tabbed views, or with compact the cards, the parity line and the top of the ranking. */
export function ToolBenchmarks({ tool, compact = false }: { tool: 'vxlint' | 'vxfmt' | 'vxtest'; compact?: boolean }) {
  const ctx = use(BenchContext);
  if (!ctx) return null;
  const { bench, lang } = ctx;
  if (tool === 'vxfmt')
    return (
      <>
        <Verdicts verdicts={bench.verdicts} lang={lang} tool="vxfmt" compact />
        <PeerBaseline tool="vxfmt" peers={bench.formatPeers} lang={lang} />
      </>
    );
  if (tool === 'vxtest') return <PeerBaseline tool="vxtest" peers={bench.market.vxtest.peers} lang={lang} />;
  const t = viewsCopy[lang];
  if (!compact)
    return (
      <>
        <Verdicts verdicts={bench.verdicts} lang={lang} />
        <BenchViews bench={bench} lang={lang} t={t} />
      </>
    );
  const identical = bench.parity.filter((p) => p.ours === p.theirs);
  return (
    <section className="tool-bench" aria-label={t.views.overview}>
      <Verdicts verdicts={bench.verdicts} lang={lang} tool={tool} compact />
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
