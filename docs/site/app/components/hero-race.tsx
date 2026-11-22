import { useState, type CSSProperties, type ReactNode } from 'react';
import { Link } from 'react-router';
import { RotateCcw } from 'lucide-react';
import type { Refs } from '@/lib/corpora';
import type { Lang } from '@/lib/i18n';
import { axis, longest, type RaceId, type RaceSide, type RaceTab } from '@/lib/race-model';
import { repoUrl } from '@/lib/shared';
import { CorpusButton, CorpusLink } from './corpus-link';
import { PillTabs } from './pill-tabs';

type Copy = {
  label: string;
  title: Record<RaceId, (corpus: ReactNode) => ReactNode>;
  unit: string;
  modes: Record<string, string>;
  faster: string;
  measuring: string;
  prelim: string;
  runs: (n: string) => string;
  records: string;
  replay: string;
  method: string;
  head: { pair: string; tool: string; version: string; wall: string; cpu: string; runs: string; record: string };
};

const copy: Record<Lang, Copy> = {
  en: {
    label: 'Benchmarks',
    title: {
      test: (c) => <>Testing a change to {c}</>,
      lint: (c) => <>Linting {c}</>,
      fmt: (c) => <>Checking the format of {c}</>,
      load: (c) => <>Loading the packages of {c}</>,
    },
    unit: 'wall time, lower is better',
    modes: { warm: 'warm build cache', cold: 'cold caches', rerun: 'cached rerun' },
    faster: 'faster',
    measuring: 'measuring',
    prelim: 'preliminary',
    runs: (n) => `n=${n} per side`,
    records: 'records',
    replay: 'Replay',
    method: 'How it is measured',
    head: { pair: 'Comparison', tool: 'Tool', version: 'Version', wall: 'Wall time', cpu: 'CPU time', runs: 'Runs', record: 'Record' },
  },
  'pt-br': {
    label: 'Benchmarks',
    title: {
      test: (c) => <>Testando uma mudança no {c}</>,
      lint: (c) => <>Lint do {c}</>,
      fmt: (c) => <>Checando a formatação do {c}</>,
      load: (c) => <>Carregando os pacotes do {c}</>,
    },
    unit: 'tempo de parede, menor é melhor',
    modes: { warm: 'cache de build quente', cold: 'caches frios', rerun: 'reexecução com cache' },
    faster: 'mais rápido',
    measuring: 'medindo',
    prelim: 'preliminar',
    runs: (n) => `n=${n} por lado`,
    records: 'registros',
    replay: 'Repetir',
    method: 'Como é medido',
    head: { pair: 'Comparação', tool: 'Ferramenta', version: 'Versão', wall: 'Tempo de parede', cpu: 'Tempo de CPU', runs: 'Execuções', record: 'Registro' },
  },
};

const format = (lang: Lang) => (v: number, digits: number) => new Intl.NumberFormat(lang === 'en' ? 'en-US' : 'pt-BR', { minimumFractionDigits: digits, maximumFractionDigits: digits }).format(v);

function Row({ side, label, ours, end, index, time, prelim }: { side: RaceSide | null; label: string; ours: boolean; end: number; index: number; time: (s: number) => string; prelim: string }) {
  const style = side ? ({ '--w': `max(2px, ${(side.s / end) * 100}%)`, '--d': `${0.3 + (1.5 * side.s) / end}s`, '--i': index } as CSSProperties) : undefined;
  return (
    <div className="race-row" data-ours={ours || undefined} data-measuring={side ? undefined : true} style={style}>
      <span className="race-name">
        <span className="race-tool">{side?.tool ?? label}</span>
        <span className="race-version">
          {side?.version ?? ''}
          {side?.preliminary ? <span className="race-prelim">{prelim}</span> : null}
        </span>
      </span>
      <span className="race-track">
        <span className="race-fill" />
      </span>
      <span className="race-value">{side ? time(side.s) : ''}</span>
    </div>
  );
}

function Panel({ tab, on, refs, lang }: { tab: RaceTab; on: boolean; refs: Refs; lang: Lang }) {
  const t = copy[lang];
  const nf = format(lang);
  const { end, ticks } = axis(longest(tab));
  const time = (s: number) => (s < 1 ? `${nf(s * 1000, 0)} ms` : `${nf(s, s < 10 ? 2 : 1)} s`);
  const tick = (v: number) => (v === 0 ? '0' : end < 1 ? `${nf(v * 1000, 0)} ms` : `${nf(v, Number.isInteger(v) ? 0 : 1)} s`);
  const measured = tab.pairs.flatMap((p) => (p.measured ? [p.measured] : []));
  const runs = [...new Set(measured.flatMap((m) => [m.ours.runs, m.peer.runs]).filter((n): n is number => n !== null))].join(', ');
  const ids = measured.flatMap((m) => [m.ours.id, m.peer.id]);
  const corpus = <CorpusLink refs={refs} id={tab.corpus} lang={lang} commit={tab.commit} />;
  return (
    <div role="tabpanel" id={`race-panel-${tab.id}`} aria-labelledby={`race-tab-${tab.id}`} className="race-panel" data-on={on || undefined}>
      <div className="race-head">
        <h2 className="race-title">{t.title[tab.id](corpus)}</h2>
        <p className="race-unit">{[tab.mode ? (t.modes[tab.mode] ?? tab.mode) : null, t.unit].filter(Boolean).join(' · ')}</p>
      </div>
      <div className="race-chart" aria-hidden="true">
        {tab.pairs.map((pair, g) => (
          <div className="race-group" key={pair.setup}>
            <p className="race-setup">
              <span>{pair.setup}</span>
              <span className="race-factor">{pair.measured?.ratio ? `${nf(pair.measured.ratio, pair.measured.ratio >= 10 ? 0 : 1)}× ${t.faster}` : pair.measured ? '' : t.measuring}</span>
            </p>
            <Row side={pair.measured?.ours ?? null} label={pair.ours} ours end={end} index={g * 2} time={time} prelim={t.prelim} />
            <Row side={pair.measured?.peer ?? null} label={pair.peer} ours={false} end={end} index={g * 2 + 1} time={time} prelim={t.prelim} />
          </div>
        ))}
        <div className="race-axis">
          <span className="race-ticks">
            {ticks.map((v, i) => (
              <span key={v} className="race-tick" data-odd={i % 2 === 1 || undefined} style={{ '--at': `${(v / end) * 100}%` } as CSSProperties}>
                {tick(v)}
              </span>
            ))}
          </span>
        </div>
      </div>
      <div className="race-foot">
        <p className="race-facts">
          <CorpusButton refs={refs} id={tab.corpus} lang={lang} commit={tab.commit} />
          <span>{[tab.cpu, runs ? t.runs(runs) : null].filter(Boolean).join(' · ')}</span>
          {ids.length ? (
            <span className="race-ids">
              <a href={`${repoUrl}/blob/main/docs/benchmarks/history.jsonl`}>{t.records}</a> <code>{ids.join(' ')}</code>
            </span>
          ) : null}
        </p>
      </div>
      <table className="sr-only">
        <caption>
          {t.title[tab.id](tab.corpus)} · {[tab.mode ? t.modes[tab.mode] : null, t.unit, tab.cpu].filter(Boolean).join(' · ')}
        </caption>
        <thead>
          <tr>
            <th scope="col">{t.head.pair}</th>
            <th scope="col">{t.head.tool}</th>
            <th scope="col">{t.head.version}</th>
            <th scope="col">{t.head.wall}</th>
            <th scope="col">{t.head.cpu}</th>
            <th scope="col">{t.head.runs}</th>
            <th scope="col">{t.head.record}</th>
          </tr>
        </thead>
        <tbody>
          {tab.pairs.flatMap((pair) =>
            pair.measured
              ? [pair.measured.ours, pair.measured.peer].map((s) => (
                  <tr key={s.id}>
                    <td>{pair.setup}</td>
                    <th scope="row">{s.tool}</th>
                    <td>{s.version ?? ''}</td>
                    <td>{time(s.s)}</td>
                    <td>{s.cpu === null ? '' : time(s.cpu)}</td>
                    <td>{s.runs ?? ''}</td>
                    <td>{s.id}</td>
                  </tr>
                ))
              : [
                  <tr key={pair.setup}>
                    <td>{pair.setup}</td>
                    <th scope="row">{pair.ours}</th>
                    <td colSpan={5}>{t.measuring}</td>
                  </tr>,
                ],
          )}
        </tbody>
      </table>
    </div>
  );
}

/** The hero chart: one tab per tool, each a pair or two of published records on one corpus, every panel stacked in one box so a switch never moves the page; bars race in proportion to the measured times. */
export function HeroRace({ tabs, refs, lang, method }: { tabs: RaceTab[]; refs: Refs; lang: Lang; method: string }) {
  const t = copy[lang];
  const [active, setActive] = useState<RaceId>(tabs[0]?.id ?? 'test');
  const [run, setRun] = useState(0);
  const [first, setFirst] = useState(true);
  if (!tabs.length) return null;
  return (
    <div className="race">
      <div className="race-bar">
        <PillTabs
          label={t.label}
          value={active}
          options={tabs.map((x) => x.id)}
          names={Object.fromEntries(tabs.map((x) => [x.id, x.tool]))}
          onChange={(next) => {
            setFirst(false);
            setActive(next);
          }}
          mono
          tabs
          ids="race"
        />
        <span className="race-acts">
          <button
            type="button"
            className="race-replay"
            onClick={() => {
              setFirst(false);
              setRun((n) => n + 1);
            }}
          >
            <RotateCcw aria-hidden="true" />
            {t.replay}
          </button>
          <Link className="race-method" to={method}>
            {t.method}
          </Link>
        </span>
      </div>
      <div className="race-stack" data-first={first || undefined}>
        {tabs.map((tab) => (
          <Panel key={tab.id === active ? `${tab.id}-${run}` : tab.id} tab={tab} on={tab.id === active} refs={refs} lang={lang} />
        ))}
      </div>
    </div>
  );
}
