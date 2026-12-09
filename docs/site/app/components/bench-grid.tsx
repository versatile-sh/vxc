import { createContext, use, useEffect, useId, useState, type ReactNode } from 'react';
import { ArrowDown, ArrowUp, Check, ChevronsUpDown, Info, Minus, X, Zap } from 'lucide-react';
import type { Bench } from '@/lib/bench-model';
import { viewsCopy } from '@/lib/bench-copy';
import { gridCopy, type GridCopy } from '@/lib/grid-copy';
import {
  defaultSort,
  filterRows,
  firstDirection,
  floorRatio,
  isFastestFirst,
  modes,
  barOrders,
  organize,
  sortKeys,
  takeaway,
  type CaseInfo,
  type Filters,
  type Grid,
  type GridRow,
  type OrderKey,
  type Sort,
  type SortKey,
  type Summary,
} from '@/lib/grid-model';
import { defaultQuery, isDefaultQuery, readQuery, writeQuery, type GridChoices, type GridQuery } from '@/lib/grid-query';
import type { Lang } from '@/lib/i18n';
import { useSearch } from '@/lib/use-search';
import { Segmented } from './segmented';
import { badge, button, iconButton } from '@/lib/skin';
import { CorpusLink } from './corpus-link';
import { repoUrl } from '@/lib/shared';

/** The grid data a docs page was built with, when its source includes BenchGrid. */
export const GridContext = createContext<{ grid: Grid; bench: Bench; lang: Lang } | null>(null);

const locale = (lang: Lang) => (lang === 'en' ? 'en-US' : 'pt-BR');

const num = (v: number, lang: Lang, digits: number) => new Intl.NumberFormat(locale(lang), { minimumFractionDigits: 0, maximumFractionDigits: digits }).format(v);

function seconds(s: number, lang: Lang) {
  if (s < 1) return `${num(s * 1000, lang, s < 0.01 ? 1 : 0)} ms`;
  return `${num(s, lang, s < 10 ? 2 : s < 100 ? 1 : 0)} s`;
}

const times = (x: number, lang: Lang) => `${num(x, lang, x >= 100 ? 0 : 1)}×`;

const percent = (p: number, lang: Lang) => `${num(p, lang, p >= 99.9 ? 2 : 1)}%`;

const usd = (v: number, lang: Lang) => `${num(v, lang, Math.abs(v) < 1 ? 3 : 2)} USD`;

const minutes = (v: number, lang: Lang) => `${num(v, lang, Math.abs(v) < 100 ? 1 : 0)} min`;

const corpusName = (id: string, bench: Bench) => bench.corpora.find((c) => c.id === id)?.name ?? id;

function CorpusName({ id, bench, lang, plain = false }: { id: string; bench: Bench; lang: Lang; plain?: boolean }) {
  const name = corpusName(id, bench);
  return plain ? <>{name}</> : <CorpusLink refs={bench.refs} id={id} lang={lang}>{name}</CorpusLink>;
}

function Tip({ id, children }: { id: string; children: ReactNode }) {
  return (
    <span role="tooltip" id={id} className="grid-tip bubble-word">
      {children}
    </span>
  );
}

function Head({ k, sort, onSort, t, last }: { k: SortKey; sort: Sort; onSort: (k: SortKey) => void; t: GridCopy; last: boolean }) {
  const tip = useId();
  const on = sort.key === k;
  const metric = k === 'latency' || k === 'cpu' || k === 'rss';
  return (
    <th scope="col" data-k={k} data-edge={last || undefined} aria-sort={on ? (sort.dir === 'asc' ? 'ascending' : 'descending') : 'none'}>
      <button type="button" className="grid-sort" aria-describedby={tip} onClick={() => onSort(k)}>
        <span>{t.heads[k].label}</span>
        {on ? sort.dir === 'asc' ? <ArrowUp aria-hidden="true" /> : <ArrowDown aria-hidden="true" /> : <ChevronsUpDown aria-hidden="true" data-idle="" />}
      </button>
      {metric ? (
        <span className="grid-sub" aria-hidden="true">
          <i data-ours="">{t.sub.ours}</i>
          <i>{t.sub.peer}</i>
        </span>
      ) : null}
      <Tip id={tip}>{t.heads[k].tip}</Tip>
    </th>
  );
}

function Bar({ w, worse, floor }: { w: number; worse: boolean; floor?: number }) {
  return <span className="grid-bar" data-worse={worse || undefined} data-floor={floor === undefined ? undefined : ''} style={{ ['--w' as string]: `max(4px, ${Math.min(100, w)}%)`, ['--floor' as string]: `${Math.min(100, floor ?? 0)}%` }} aria-hidden="true" />;
}

function Pair({ ours, peer }: { ours: string; peer: string }) {
  return (
    <>
      <span className="grid-ours">{ours}</span>
      <span className="grid-peer">{peer}</span>
    </>
  );
}

function Row({ r, bench, lang, t, maxRatio, selectedId, onSelect, dock }: { r: GridRow; bench: Bench; lang: Lang; t: GridCopy; maxRatio: number; selectedId: string | null; onSelect: (id: string | null) => void; dock: string }) {
  const selected = selectedId === r.id;
  const toggle = () => onSelect(selected ? null : r.id);
  const shown = r.ratio !== null && r.pct_better !== null && r.equal_output !== false;
  const worse = r.ratio !== null && r.ratio < 1;
  const logw = r.ratio === null ? 0 : (Math.abs(Math.log10(r.ratio)) / Math.max(Math.log10(maxRatio), 1)) * 100;
  const eq = r.equal_output === true ? t.equal.yes : r.equal_output === false ? t.equal.no : t.equal.unknown;
  const mode = t.modes[r.mode].name;
  const where = [r.scope, mode].filter(Boolean).join(' · ');
  const none = (why: string) => (
    <span className="grid-none" title={why}>
      —
    </span>
  );
  return (
    <tr data-selected={selected || undefined} data-worse={worse || undefined} onClick={(e) => !(e.target as HTMLElement).closest('a') && toggle()}>
      <th scope="row" className="grid-repo">
        <span className="grid-name">
          <CorpusName id={r.corpus} bench={bench} lang={lang} />
        </span>
        <span className="grid-peer" title={where}>
          {where}
        </span>
      </th>
      <td className="grid-who">
        <span className="grid-name">{r.peer}</span>
        <span className="grid-peer">{r.peer_version ?? ''}</span>
      </td>
      <td className="num">
        <Pair ours={seconds(r.wall_s.ours, lang)} peer={seconds(r.wall_s.peer, lang)} />
      </td>
      <td className="num">
        <Pair ours={seconds(r.cpu_s.ours, lang)} peer={seconds(r.cpu_s.peer, lang)} />
      </td>
      <td className="num">
        <Pair ours={`${num(r.rss_mb.ours, lang, 0)} MB`} peer={`${num(r.rss_mb.peer, lang, 0)} MB`} />
      </td>
      <td className="num">
        {shown ? (
          <>
            <span className="grid-ours" data-floor={r.ratio! >= floorRatio ? 'met' : 'below'}>{times(r.ratio!, lang)}</span>
            <Bar w={logw} worse={worse} floor={(Math.log10(floorRatio) / Math.max(Math.log10(maxRatio), 1)) * 100} />
          </>
        ) : (
          none(r.equal_output === false ? t.equal.no : t.noRatio)
        )}
      </td>
      <td className="num">
        {shown ? (
          <>
            <span className="grid-ours">{percent(r.pct_better!, lang)}</span>
            <Bar w={Math.abs(r.pct_better!)} worse={worse} />
          </>
        ) : (
          none(r.equal_output === false ? t.equal.no : t.noRatio)
        )}
      </td>
      <td className="grid-rank">
        <span className={badge('outline')} data-first={r.rank.place === 1 || undefined}>
          {r.rank.place}/{r.rank.of}
        </span>
      </td>
      <td className="num">{num(r.n, lang, 0)}</td>
      <td className="grid-eq" data-equal={String(r.equal_output)}>
        {r.equal_output === true ? <Check aria-hidden="true" /> : r.equal_output === false ? <X aria-hidden="true" /> : <Minus aria-hidden="true" />}
        <span className="sr-only">{eq}</span>
        {r.prelim ? (
          <span className={`${badge('planned')} grid-chip`} title={t.prelimHelp}>
            {t.prelim}
          </span>
        ) : null}
      </td>
      <td className="num">{r.economics ? <Pair ours={usd(r.economics.usd_saved_1k, lang)} peer={minutes(r.economics.ci_min_saved_1k, lang)} /> : none(t.heads.saved.tip)}</td>
      <td className="grid-record" data-backing={r.backing}>
        <span className={`${badge('outline')} grid-backing`} title={t.backing[r.backing].help}>
          {t.backing[r.backing].label}
        </span>
        <button
          type="button"
          className={iconButton({ size: 'xs' })}
          aria-expanded={selected}
          aria-controls={dock}
          aria-label={`${t.method.open}: ${corpusName(r.corpus, bench)}, ${r.peer}, ${where}`}
          onClick={(e) => {
            e.stopPropagation();
            toggle();
          }}
        >
          <Info aria-hidden="true" />
        </button>
      </td>
    </tr>
  );
}

function CaseTable({ id, rows, sort, onSort, ...row }: { id: string; rows: GridRow[]; sort: Sort; onSort: (k: SortKey) => void } & Omit<Parameters<typeof Row>[0], 'r'>) {
  return (
    <div className="grid-frame">
      <div className="grid-scroll" role="region" aria-labelledby={id} tabIndex={0}>
        <table className="grid-table">
          <colgroup>
            {sortKeys.map((k) => (
              <col key={k} data-k={k} />
            ))}
          </colgroup>
          <thead>
            <tr>
              {sortKeys.map((k, i) => (
                <Head key={k} k={k} sort={sort} onSort={onSort} t={row.t} last={i >= sortKeys.length - 4} />
              ))}
            </tr>
          </thead>
          <tbody>
            {rows.map((r) => (
              <Row key={r.id} r={r} {...row} />
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}

function Card({ id, info, rows, bench, lang, t }: { id: string; info: CaseInfo | undefined; rows: GridRow[]; bench: Bench; lang: Lang; t: GridCopy }) {
  const k = takeaway(rows);
  const range = (r: [number, number] | null) => (r ? (r[0] === r[1] ? times(r[0], lang) : `${num(r[0], lang, r[0] >= 100 ? 0 : 1)}–${times(r[1], lang)}`) : null);
  const line = info?.takeaway?.[lang] ?? t.takeaway({ tool: k.tools.join(', '), peer: k.peers.join(', '), faster: range(k.faster), cpu: range(k.cpu), rss: range(k.rss), differ: k.differ, unchecked: k.unchecked });
  const modes = [...new Set(rows.map((r) => r.mode))];
  const corpora = [...new Set(rows.map((r) => r.corpus))];
  const counts = [...new Map(rows.filter((r) => r.findings !== null).map((r) => [r.corpus, r.findings!])).entries()];
  const facts = (cid: string) => {
    const c = bench.corpora.find((x) => x.id === cid);
    return [c?.size, c?.files ? `${num(c.files, lang, 0)} ${viewsCopy[lang].goFiles}` : null, c?.pin ? `${viewsCopy[lang].commit} ${c.pin}` : null].filter(Boolean).join(' · ');
  };
  return (
    <article className="grid-card" aria-labelledby={id}>
      <h3 id={id}>{info?.title[lang] ?? rows[0]?.case}</h3>
      {info ? (
        <>
          <p className="grid-about">{info.about[lang]}</p>
          <div className="grid-card-cols">
            <section>
              <h4>{t.card.finds}</h4>
              <p>{info.finds[lang]}</p>
              <figure>
                <figcaption>{t.card.example}</figcaption>
                <pre className="bubble">
                  {info.example.map((e) => (
                    <code key={e.rule}>
                      <span>{e.code}</span>
                      <b>{e.rule}</b>
                    </code>
                  ))}
                </pre>
              </figure>
            </section>
            <section>
              <h4>{t.card.peer}</h4>
              <p>{info.peer[lang]}</p>
            </section>
            <section>
              <h4>{t.card.identical}</h4>
              <p>{info.identical[lang]}</p>
              {counts.length ? (
                <p className="grid-counts">
                  <span>{t.card.findings}:</span>{' '}
                  {counts.map(([c, n]) => (
                    <span key={c} className="mono">
                      <CorpusName id={c} bench={bench} lang={lang} plain /> {num(n, lang, 0)}
                    </span>
                  ))}
                </p>
              ) : null}
            </section>
          </div>
        </>
      ) : null}
      <dl className="grid-card-facts">
        <div>
          <dt>{t.card.run}</dt>
          <dd>
            <ul>
              {modes.map((m) => (
                <li key={m}>
                  <b>{t.modes[m].name}</b>: {t.modes[m].help}
                </li>
              ))}
            </ul>
          </dd>
        </div>
        <div>
          <dt>{t.card.repos}</dt>
          <dd>
            <ul>
              {corpora.map((c) => (
                <li key={c}>
                  <b>
                    <CorpusName id={c} bench={bench} lang={lang} />
                  </b>
                  : {viewsCopy[lang].corpora[c] ?? ''}
                  <span className="grid-peer"> · {facts(c)}</span>
                </li>
              ))}
            </ul>
          </dd>
        </div>
      </dl>
      <p className="grid-takeaway">
        <b>{t.card.takeaway}</b> {line}
      </p>
    </article>
  );
}

function Strip({ s, t, lang, price }: { s: Summary; t: GridCopy; lang: Lang; price: Grid['prices'] }) {
  const note = useId();
  const m = s.method;
  const how = [`${m.n} ${t.method.runs.toLowerCase()}`, m.cache, `${t.method.load}: ${m.load ?? t.method.notRecorded}`, m.binary_commit ? `${t.method.binary} ${m.binary_commit}` : null, m.corpus_commit ? `${t.method.corpus} ${m.corpus_commit}` : null, m.session].filter(Boolean).join(' · ');
  const cells: { key: string; label: string; saved: string; from: string; to: string }[] = [
    { key: 'cpu', label: t.strip.cpu, saved: seconds(s.cpu_s_per_run.peer - s.cpu_s_per_run.ours, lang), from: seconds(s.cpu_s_per_run.peer, lang), to: seconds(s.cpu_s_per_run.ours, lang) },
    { key: 'ci', label: t.strip.ci, saved: minutes(s.ci_min_per_month.peer - s.ci_min_per_month.ours, lang), from: minutes(s.ci_min_per_month.peer, lang), to: minutes(s.ci_min_per_month.ours, lang) },
    { key: 'usd', label: t.strip.usd, saved: usd(s.usd_per_month.peer - s.usd_per_month.ours, lang), from: usd(s.usd_per_month.peer, lang), to: usd(s.usd_per_month.ours, lang) },
  ];
  return (
    <section className="grid-strip bubble" aria-label={t.strip.title}>
      <h2>
        {t.strip.title}
        {s.unbacked ? (
          <span className={`${badge('planned')} grid-chip`} title={s.unbacked}>
            {t.backing.unbacked.label}
          </span>
        ) : null}
      </h2>
      <p className="grid-scope">{s.scope[lang]}</p>
      <dl>
        {cells.map((c) => (
          <div key={c.key} data-k={c.key}>
            <dt>{c.label}</dt>
            <dd>
              <span className="grid-fn" tabIndex={0} aria-describedby={`${note}-${c.key}`}>
                <b>{c.saved}</b>
                <sup aria-hidden="true">1</sup> <span className="grid-peer">{t.strip.saved}</span>
              </span>
              <Tip id={`${note}-${c.key}`}>{how}</Tip>
              <span className="grid-peer">
                {t.strip.peers} {c.from} → {t.strip.sdk} {c.to}
              </span>
            </dd>
          </div>
        ))}
      </dl>
      <p className="grid-note">
        <span>{t.strip.covers}: {s.covers.join(', ')}.</span> {s.missing.length ? <span>{t.strip.missing}: {s.missing.join(', ')}.</span> : null}
      </p>
      <p id={note} className="grid-note">
        <sup>1</sup> {t.strip.footnote}: {how}. {t.strip.projection(`${price.usd_per_ci_minute} USD`, price.accessed)}
        {s.unbacked ? ` ${t.strip.unbacked}: ${s.unbacked}.` : ''}
      </p>
    </section>
  );
}

function Dock({ id, r, bench, lang, t, price, onClose }: { id: string; r: GridRow | undefined; bench: Bench; lang: Lang; t: GridCopy; price: Grid['prices']; onClose: () => void }) {
  const items: [string, string | null][] = r
    ? [
        [t.method.peer, `${r.peer}${r.peer_version ? ` ${r.peer_version}` : ''}`],
        [t.method.runs, String(r.n)],
        [t.method.mode, `${t.modes[r.mode].name}: ${t.modes[r.mode].help}`],
        [t.method.format, t.backing[r.backing].help],
        [t.method.records, [r.records.ours && `${r.tool} ${r.records.ours}`, r.records.peer && `${r.peer} ${r.records.peer}`].filter(Boolean).join(' · ') || null],
        [t.method.unbacked, r.unbacked],
        [t.method.cache, r.cache],
        [t.method.load, r.load ?? t.method.notRecorded],
        [t.method.binary, r.binary_commit],
        [t.method.binaryHash, r.binary_sha256],
        [t.method.peerBinary, r.peer_sha256],
        [t.method.corpus, r.corpus_commit],
        [t.method.findings, r.findings === null ? null : num(r.findings, lang, 0)],
        [t.method.price, `${price.usd_per_ci_minute} USD / min, ${price.accessed}`],
      ]
    : [];
  return (
    <div className="grid-dock">
      <aside id={id} className="grid-method bubble-sent" data-open={r ? '' : undefined} inert={!r} aria-label={t.method.title}>
        {r ? (
          <>
            <div className="grid-method-head">
              <strong>
                <CorpusName id={r.corpus} bench={bench} lang={lang} plain /> · {[r.scope, t.modes[r.mode].name].filter(Boolean).join(' · ')}
              </strong>
              <button type="button" className={iconButton({ size: 'xs' })} onClick={onClose} aria-label={t.method.close}>
                <X aria-hidden="true" />
              </button>
            </div>
            <dl>
              {items
                .filter(([, v]) => v !== null)
                .map(([k, v]) => (
                  <div key={k}>
                    <dt>{k}</dt>
                    <dd>{v}</dd>
                  </div>
                ))}
            </dl>
            <p className="grid-note">
              {t.method.projection} <a href={`${repoUrl}/blob/main/docs/benchmarks/history.jsonl`}>{t.method.history}</a>
            </p>
          </>
        ) : null}
      </aside>
    </div>
  );
}

function Filter({ name, label, value, options, names, onChange, mono }: { name: string; label: string; value: string; options: string[]; names: Record<string, string>; onChange: (v: string) => void; mono?: boolean }) {
  if (options.length < 3) return null;
  return (
    <div className="grid-filter" data-group={name}>
      <span className="grid-filter-label">{label}</span>
      <Segmented label={label} value={value} options={options} names={names} onChange={onChange} mono={mono} />
    </div>
  );
}

/** The benchmark grid: filters, the savings strip, then each tier group with one explanation card and one sortable table per case. */
export function BenchGrid() {
  const ctx = use(GridContext);
  const dock = useId();
  const [search, setSearch] = useSearch();
  const [selected, setSelected] = useState<string | null>(null);
  const [ready, setReady] = useState(false);
  useEffect(() => setReady(true), []);
  if (!ctx) return null;
  const { grid, bench, lang } = ctx;
  const t = gridCopy[lang];
  if (!grid.rows.length) return grid.remeasuring ? <p className="grid-empty not-prose">{t.remeasuring(grid.remeasuring)}</p> : null;
  const distinct = (pick: (r: GridRow) => string) => ['all', ...new Set(grid.rows.map(pick))];
  const names = (values: string[], f: (v: string) => string) => ({ ...Object.fromEntries(values.map((v) => [v, f(v)])), all: t.filters.all });
  const tools = distinct((r) => r.tool);
  const tierOptions = distinct((r) => r.tier);
  const useCases = distinct((r) => r.use_case);
  const corpora = distinct((r) => r.corpus);
  const scenarios = ['all', ...modes.filter((m) => grid.rows.some((r) => r.mode === m))];
  const choices: GridChoices = { tool: tools, tier: tierOptions, useCase: useCases, corpus: corpora, mode: scenarios };
  const { filters, sort } = readQuery(search, choices);
  const maxRatio = Math.max(10, ...grid.rows.flatMap((r) => (r.ratio === null ? [] : [r.ratio])));
  const visible = filterRows(grid.rows, filters);
  const blocks = organize(visible, sort);
  const update = (next: Partial<GridQuery>) => setSearch(writeQuery(search, { filters, sort, ...next }));
  const set = (key: keyof Filters) => (v: string) => update({ filters: { ...filters, [key]: v } });
  const order = (next: Sort) => update({ sort: next });
  const onSort = (key: SortKey) => order(sort.key === key ? { key, dir: sort.dir === 'asc' ? 'desc' : 'asc' } : { key, dir: firstDirection[key] });
  const fastest = isFastestFirst(sort);
  const orders: OrderKey[] = [...barOrders, ...((barOrders as readonly OrderKey[]).includes(sort.key) ? [] : [sort.key])];
  const orderNames: Record<string, string> = { ...Object.fromEntries(sortKeys.map((k) => [k, t.heads[k].label])), ratio: t.sort.speedup, tool: t.sort.tool, scenario: t.sort.scenario };
  const filtered = !isDefaultQuery({ filters, sort: defaultSort });
  const current = grid.rows.find((r) => r.id === selected);
  return (
    <section className="bench-grid not-prose" aria-label={t.label} data-ready={ready || undefined} onKeyDown={(e) => e.key === 'Escape' && setSelected(null)}>
      {grid.summary ? <Strip s={grid.summary} t={t} lang={lang} price={grid.prices} /> : null}
      <div className="grid-filters">
        <Filter name="tool" label={t.filters.tool} value={filters.tool} options={tools} names={names(tools, (v) => v)} onChange={set('tool')} mono />
        <Filter name="tier" label={t.filters.tier} value={filters.tier} options={tierOptions} names={names(tierOptions, (v) => t.filters.tierName[v] ?? v)} onChange={set('tier')} />
        <Filter name="use-case" label={t.filters.useCase} value={filters.useCase} options={useCases} names={names(useCases, (v) => t.filters.useCases[v] ?? v)} onChange={set('useCase')} />
        <Filter name="corpus" label={t.filters.corpus} value={filters.corpus} options={corpora} names={names(corpora, (v) => bench.corpora.find((c) => c.id === v)?.name ?? v)} onChange={set('corpus')} mono />
        <Filter name="scenario" label={t.filters.mode} value={filters.mode} options={scenarios} names={names(scenarios, (v) => t.modes[v as keyof typeof t.modes]?.name ?? v)} onChange={set('mode')} />
      </div>
      <div className="grid-sortbar">
        <div className="grid-filter" data-group="sort">
          <span className="grid-filter-label">{t.sort.label}</span>
          <Segmented label={t.sort.label} value={sort.key} options={orders} names={orderNames} onChange={(key) => order({ key, dir: firstDirection[key] })} />
        </div>
        <button type="button" className={`${button({ variant: 'secondary', size: 'md' })} grid-fastest`} aria-pressed={fastest} onClick={() => order(fastest ? { key: defaultSort.key, dir: 'asc' } : defaultSort)}>
          {fastest ? <Check aria-hidden="true" /> : <Zap aria-hidden="true" />}
          {t.sort.fastest}
        </button>
        <p className="grid-count" role="status">
          {t.sort.count(visible.length, grid.rows.length)}
        </p>
      </div>
      {blocks.length === 0 ? (
        <p className="grid-empty">
          {t.empty}
          {filtered ? (
            <button type="button" className={`${button({ variant: 'quiet', size: 'sm' })} grid-reset`} onClick={() => update({ filters: defaultQuery.filters })}>
              {t.sort.reset}
            </button>
          ) : null}
        </p>
      ) : null}
      {blocks.map((b) => (
        <section key={b.group} className="grid-group" data-group-kind={b.group} aria-labelledby={`${dock}-${b.group}`}>
          <h2 id={`${dock}-${b.group}`}>{t.groups[b.group].title}</h2>
          <p className="grid-group-note">{t.groups[b.group].note}</p>
          {b.cases.map((c) => (
            <section key={c.id} className="grid-case" data-case={c.id}>
              <Card id={`${dock}-${b.group}-${c.id}`} info={grid.cases[c.id]} rows={c.rows} bench={bench} lang={lang} t={t} />
              <CaseTable id={`${dock}-${b.group}-${c.id}`} rows={c.rows} sort={sort} onSort={onSort} bench={bench} lang={lang} t={t} maxRatio={maxRatio} selectedId={selected} onSelect={setSelected} dock={dock} />
            </section>
          ))}
        </section>
      ))}
      <Dock id={dock} r={current} bench={bench} lang={lang} t={t} price={grid.prices} onClose={() => setSelected(null)} />
    </section>
  );
}
