import { useState, type CSSProperties, type ReactNode } from 'react';
import { Link } from '@/components/site-link';
import { RotateCcw } from 'lucide-react';
import type { Refs } from '@/lib/corpora';
import type { Lang } from '@/lib/i18n';
import type { Measured, RaceId, RaceSide, RaceTab, RunSource } from '@/lib/race-model';
import { repoUrl } from '@/lib/shared';
import { CorpusButton } from './corpus-link';
import { Segmented } from './segmented';
import { badge, button } from '@/lib/skin';

type Copy = {
  label: string;
  title: Record<RaceId, string>;
  unit: string;
  scale: string;
  modes: Record<string, string>;
  faster: string;
  prelim: string;
  runs: (n: string) => string;
  records: string;
  run: string;
  legacy: string;
  replay: string;
  method: string;
  grid: string;
  head: { pair: string; corpus: string; mode: string; tool: string; version: string; wall: string; cpu: string; runs: string; record: string };
};

const copy: Record<Lang, Copy> = {
  en: {
    label: 'Benchmarks',
    title: { lint: 'Linting in CI and in the editor', fmt: 'Formatting, run after run', test: 'Testing a pull request', load: 'Loading the packages of a module' },
    unit: 'wall time, lower is better',
    scale: 'each comparison on its own scale',
    modes: { warm: 'warm', cold: 'empty caches', edit: 'after an edit', rerun: 'second run' },
    faster: 'faster',
    prelim: 'preliminary',
    runs: (n) => `n=${n} per side`,
    records: 'records',
    run: 'CI run',
    legacy: 'legacy format',
    replay: 'Replay',
    method: 'How it is measured',
    grid: 'Every comparison',
    head: { pair: 'Comparison', corpus: 'Repository', mode: 'Caches', tool: 'Tool', version: 'Version', wall: 'Wall time', cpu: 'CPU time', runs: 'Runs', record: 'Record' },
  },
  'pt-br': {
    label: 'Benchmarks',
    title: { lint: 'Lint no CI e no editor', fmt: 'Formatação, execução após execução', test: 'Testando um pull request', load: 'Carregando os pacotes de um módulo' },
    unit: 'tempo de parede, menor é melhor',
    scale: 'cada comparação na sua própria escala',
    modes: { warm: 'quente', cold: 'caches vazios', edit: 'após uma edição', rerun: 'segunda execução' },
    faster: 'mais rápido',
    prelim: 'preliminar',
    runs: (n) => `n=${n} por lado`,
    records: 'registros',
    run: 'execução de CI',
    legacy: 'formato antigo',
    replay: 'Repetir',
    method: 'Como é medido',
    grid: 'Todas as comparações',
    head: { pair: 'Comparação', corpus: 'Repositório', mode: 'Caches', tool: 'Ferramenta', version: 'Versão', wall: 'Tempo de parede', cpu: 'Tempo de CPU', runs: 'Execuções', record: 'Registro' },
  },
};

const format = (lang: Lang) => (v: number, digits: number) => new Intl.NumberFormat(lang === 'en' ? 'en-US' : 'pt-BR', { minimumFractionDigits: digits, maximumFractionDigits: digits }).format(v);

const seconds = (lang: Lang) => {
  const nf = format(lang);
  return (s: number) => (s < 1 ? `${nf(s * 1000, 0)} ms` : `${nf(s, s < 10 ? 2 : 1)} s`);
};

/** The link to the committed data of a published CI run: the run id, pointing at the file that holds every number of the run. */
export function RunLink({ source, lang }: { source: RunSource; lang: Lang }) {
  return (
    <span className="race-ids">
      <a href={`${repoUrl}/blob/main/${source.data}`}>{copy[lang].run}</a> <code>{source.run}</code>
    </span>
  );
}

/** A ratio as the chart prints it: whole above ten, one decimal below. */
export const times = (lang: Lang, x: number) => `${format(lang)(x, x >= 10 ? 0 : 1)}×`;

type Metric = 's' | 'cpu';

function Row({ side, ours, metric, end, index, time, prelim }: { side: RaceSide; ours: boolean; metric: Metric; end: number; index: number; time: (s: number) => string; prelim: string }) {
  const value = side[metric];
  const share = value !== null && end > 0 ? value / end : 0;
  const style = { '--w': `max(2px, ${share * 100}%)`, '--d': `${0.3 + 1.5 * share}s`, '--i': index } as CSSProperties;
  return (
    <div className="race-row" data-ours={ours || undefined} style={style}>
      <span className="race-name">
        <span className="race-tool">{side.tool}</span>
        <span className="race-version">
          {side.version ?? ''}
          {side.preliminary ? <span className={`${badge('planned')} race-prelim`}>{prelim}</span> : null}
        </span>
      </span>
      <span className="race-track">
        <span className="race-fill" />
      </span>
      <span className="race-value">{value === null ? '' : time(value)}</span>
    </div>
  );
}

/** The bars of one tab for wall time or CPU time; each comparison is a vxc record and its peer's, on its own scale. Only wall time prints a factor: it is the record's own ratio. */
export function RaceChart({ tab, metric, lang }: { tab: RaceTab; metric: Metric; lang: Lang }) {
  const t = copy[lang];
  const time = seconds(lang);
  const factor = (m: Measured) => (metric === 's' && m.ratio ? `${times(lang, m.ratio)} ${t.faster}` : '');
  return (
    <div className="race-chart" aria-hidden="true">
      {tab.pairs.flatMap((pair) => (pair.measured ? [{ pair, m: pair.measured }] : [])).flatMap(({ pair, m }, g) => {
        const end = Math.max(m.ours[metric] ?? 0, m.peer[metric] ?? 0);
        return [
          <div className="race-group" key={pair.setup}>
            <p className="race-setup">
              <span>{pair.setup}</span>
              <span className="race-factor">{factor(m)}</span>
            </p>
            <Row side={m.ours} ours metric={metric} end={end} index={g * 2} time={time} prelim={t.prelim} />
            <Row side={m.peer} ours={false} metric={metric} end={end} index={g * 2 + 1} time={time} prelim={t.prelim} />
          </div>,
        ];
      })}
    </div>
  );
}

/** The records of one tab as a table for screen readers: every side with its repository, caches, wall time, CPU time, runs and record id. */
export function RaceTable({ tab, caption, lang }: { tab: RaceTab; caption: ReactNode; lang: Lang }) {
  const t = copy[lang];
  const time = seconds(lang);
  return (
    <table className="sr-only">
      <caption>{caption}</caption>
      <thead>
        <tr>
          {[t.head.pair, t.head.corpus, t.head.mode, t.head.tool, t.head.version, t.head.wall, t.head.cpu, t.head.runs, t.head.record].map((h) => (
            <th key={h} scope="col">
              {h}
            </th>
          ))}
        </tr>
      </thead>
      <tbody>
        {tab.pairs.flatMap((pair) => {
          const m = pair.measured;
          return m
            ? [m.ours, m.peer].map((s) => (
                <tr key={s.id}>
                  <td>{pair.setup}</td>
                  <td>{pair.corpus ?? ''}</td>
                  <td>{m.mode ? (t.modes[m.mode] ?? m.mode) : ''}</td>
                  <th scope="row">{s.tool}</th>
                  <td>{s.version ?? ''}</td>
                  <td>{time(s.s)}</td>
                  <td>{s.cpu === null ? '' : time(s.cpu)}</td>
                  <td>{s.runs ?? ''}</td>
                  <td>{s.id}</td>
                </tr>
              ))
            : [];
        })}
      </tbody>
    </table>
  );
}

function Panel({ tab, on, refs, lang, grid }: { tab: RaceTab; on: boolean; refs: Refs; lang: Lang; grid: string }) {
  const t = copy[lang];
  const measured = tab.pairs.flatMap((p) => (p.measured && p.corpus ? [{ corpus: p.corpus, cpu: p.cpu, m: p.measured }] : []));
  const corpora = [...new Map(measured.map((x) => [`${x.corpus}@${x.m.commit}`, x])).values()];
  const runs = [...new Set(measured.flatMap((x) => [x.m.ours.runs, x.m.peer.runs]).filter((n): n is number => n !== null))].join(', ');
  const cpu = [...new Set(measured.map((x) => x.cpu))].join(' · ');
  const ids = measured.filter((x) => !x.m.source).flatMap((x) => [x.m.ours.id, x.m.peer.id]);
  const sources = [...new Map(measured.flatMap((x) => (x.m.source ? [[x.m.source.run, x.m.source] as const] : []))).values()];
  const legacy = measured.some((x) => x.m.ours.legacy || x.m.peer.legacy);
  return (
    <div role="tabpanel" id={`race-panel-${tab.id}`} aria-labelledby={`race-tab-${tab.id}`} className="race-panel" data-on={on || undefined}>
      <div className="race-head">
        <h2 className="race-title">{t.title[tab.id]}</h2>
        <p className="race-unit">
          {t.unit} · {t.scale}
        </p>
      </div>
      <RaceChart tab={tab} metric="s" lang={lang} />
      <div className="race-foot">
        <p className="race-facts">
          {corpora.map((x) => (
            <CorpusButton key={`${x.corpus}@${x.m.commit}`} refs={refs} id={x.corpus} lang={lang} commit={x.m.commit} />
          ))}
          <span>{[cpu, runs ? t.runs(runs) : null].filter(Boolean).join(' · ')}</span>
          {ids.length ? (
            <span className="race-ids">
              <a href={`${repoUrl}/blob/main/docs/benchmarks/history.jsonl`}>{t.records}</a>
              {legacy ? ` (${t.legacy})` : ''} <code>{ids.join(' ')}</code>
            </span>
          ) : null}
          {sources.map((source) => (
            <RunLink key={source.run} source={source} lang={lang} />
          ))}
          <Link className="race-grid" to={grid}>
            {t.grid}
          </Link>
        </p>
      </div>
      <RaceTable tab={tab} lang={lang} caption={`${t.title[tab.id]} · ${t.unit}`} />
    </div>
  );
}

/** The hero chart: one tab per tool with a measured comparison, each its daily-use headline comparisons against the most used peers, every panel stacked in one box so a switch never moves the page; bars race in proportion to the measured times. */
export function HeroRace({ tabs: all, refs, lang, method, grid }: { tabs: RaceTab[]; refs: Refs; lang: Lang; method: string; grid: string }) {
  const t = copy[lang];
  const tabs = all.filter((tab) => tab.pairs.some((p) => p.measured));
  const [active, setActive] = useState<RaceId>(tabs[0]?.id ?? 'lint');
  const [run, setRun] = useState(0);
  const [first, setFirst] = useState(true);
  if (!tabs.length) return null;
  return (
    <div className="race bubble">
      <div className="race-bar">
        <Segmented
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
            className={`${button({ variant: 'quiet', size: 'sm' })} race-replay`}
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
          <Panel key={tab.id === active ? `${tab.id}-${run}` : tab.id} tab={tab} on={tab.id === active} refs={refs} lang={lang} grid={grid} />
        ))}
      </div>
    </div>
  );
}
