import { Fragment, use } from 'react';
import { Badge, Facts, Fold } from '@/kit';
import { proven, type Range, type Verdict } from '@/lib/bench-model';
import { upTo } from '@/lib/format';
import type { Lang } from '@/lib/i18n';
import { BenchTitle } from './bench-title';
import { CorpusLink } from './corpus-link';
import { BenchContext } from './tool-benchmarks';
import { copy } from '@/lib/verdicts-copy';
import '../bench.css';

const x = (v: number, lang: Lang) => `${upTo(lang, v, v >= 100 ? 0 : 1)}×`;

function range(r: Range, lang: Lang, pending: string, floor?: number) {
  if (!r) return <span className="missing">{pending}</span>;
  return <strong data-floor={floor === undefined ? undefined : r.lo >= floor ? 'met' : 'below'}>{r.lo === r.hi ? x(r.lo, lang) : `${x(r.lo, lang)}–${x(r.hi, lang)}`}</strong>;
}

type Shown = { warm: Range; cold: Range; cpu: Range; ram: Range; date: string | null };

/** The ranges a verdict shows: the current binary's when recorded, else the latest recorded session with its date. */
function shown(v: Verdict): Shown | null {
  if (v.speed?.warm) return { warm: v.speed.warm, cold: v.speed.cold, cpu: v.cpu, ram: v.ram, date: null };
  const e = v.earlier;
  return e?.warm ? { warm: e.warm, cold: e.cold, cpu: e.cpu, ram: e.ram, date: e.date } : null;
}

function Floor({ v, t }: { v: Verdict; t: (typeof copy)['en'] }) {
  if (!v.floor) return <span className="missing">—</span>;
  const { red, unmeasured } = v.floor;
  if (!red && !unmeasured) return <Badge tone="good">{t.met}</Badge>;
  return <Badge tone="wait">{[red ? t.below(red) : null, unmeasured ? t.unmeasured(unmeasured) : null].filter(Boolean).join(', ')}</Badge>;
}

function Same({ v, t }: { v: Verdict; t: (typeof copy)['en'] }) {
  if (!v.sameResult || !v.sameResult.corpora.length) return <Badge tone="wait">{t.pending}</Badge>;
  return (
    <span className="verdict-same" title={`${t.proof}: ${v.sameResult.proof}`}>
      <Badge tone="good">
        ✓ {t.same} {t.corpora(v.sameResult.corpora.length)}
      </Badge>
    </span>
  );
}

function Targets({ v, lang, t }: { v: Verdict; lang: Lang; t: (typeof copy)['en'] }) {
  if (!v.targets.length) return <span className="missing">—</span>;
  return (
    <ul className="verdict-targets">
      {v.targets.map((g) => (
        <li key={g.metric} data-met={g.met || undefined} title={g.why}>
          {g.metric} ≥ {x(g.min, lang)}: <Badge tone={g.met ? 'good' : 'wait'}>{g.met ? t.met : g.gap ? t.gap(x(g.gap, lang)) : t.pending}</Badge>
        </li>
      ))}
    </ul>
  );
}

function Speed({ v, lang, t }: { v: Verdict; lang: Lang; t: (typeof copy)['en'] }) {
  const sh = shown(v)!;
  return (
    <span className="verdict-speed">
      {range(sh.warm, lang, t.pending, sh.date ? undefined : v.floor?.min)} {sh.warm!.lo >= 1 ? t.faster : t.ratio} ({t.warm.toLowerCase()})
      {sh.date ? <span className="bx-muted"> · {t.earlier(sh.date)}</span> : null}
    </span>
  );
}

/** Each peer of a tool: the same result and its proof, what each side has, the speed, CPU and memory ranges, and the targets. Folded to one line for each peer. */
export function Verdicts({ verdicts, lang, tool, compact = false }: { verdicts: Verdict[]; lang: Lang; tool?: string; compact?: boolean }) {
  const t = copy[lang];
  const list = (tool ? verdicts.filter((v) => v.tool === tool) : verdicts).filter((v) => shown(v));
  if (!list.length) return null;
  if (compact)
    return (
      <section className="verdicts-compact bx not-prose" aria-label={t.title}>
        <ul className="bx-bars">
          {list.map((v) => (
            <li key={`${v.tool}-${v.peer}`}>
              <span className="bx-who">
                <b>vs {v.peer}</b>
                {v.peerVersion ? <span className="bx-muted">{v.peerVersion}</span> : null}
              </span>
              <Speed v={v} lang={lang} t={t} />
              <span className="bx-aside">
                <Same v={v} t={t} />
              </span>
            </li>
          ))}
        </ul>
      </section>
    );
  return (
    <section className="verdicts-full bx not-prose" data-vxc-data="" aria-label={t.title}>
      <BenchTitle>{t.title}</BenchTitle>
      <div>
        {list.map((v) => {
          const sh = shown(v)!;
          const floor = sh.date ? undefined : v.floor?.min;
          return (
            <Fold
              key={`${v.tool}-${v.peer}`}
              title={
                <span className="bx-sum">
                  <span>
                    {v.tool} vs {v.peer}
                  </span>
                  <span className="bx-muted">
                    <Speed v={v} lang={lang} t={t} />
                  </span>
                </span>
              }
            >
              <p className="bx-muted">
                {v.peerVersion ? `${v.peerVersion} · ` : ''}
                {t.status[v.status]}
              </p>
              <Facts
                items={[
                  [t.warm, range(sh.warm, lang, t.pending, floor)],
                  [t.cold, range(sh.cold, lang, t.pending, floor)],
                  [t.cpu, range(sh.cpu, lang, t.pending, floor)],
                  [t.ram, range(sh.ram, lang, t.pending, floor)],
                  [t.same, <Same v={v} t={t} />],
                  [t.more, v.more.length ? <ul className="verdict-list">{v.more.map((m) => <li key={m}>{m}</li>)}</ul> : '—'],
                  [t.less, v.less.length ? <ul className="verdict-list">{v.less.map((m) => <li key={m}>{m}</li>)}</ul> : '—'],
                  [t.targets, <Targets v={v} lang={lang} t={t} />],
                  [t.floor, <Floor v={v} t={t} />],
                ]}
              />
            </Fold>
          );
        })}
      </div>
    </section>
  );
}

const pairs: Record<Lang, { tool: string; on: string; proof: string; partial: string }> = {
  en: { tool: 'Tool and peer', on: 'Same result on', proof: 'Run it again', partial: 'partial' },
  'pt-br': { tool: 'Ferramenta e par', on: 'Mesmo resultado em', proof: 'Rodar de novo', partial: 'parcial' },
};

/** Each tool against the peers whose output it matches: only pairs whose same result is proven, with the repositories and the command that proves it. */
export function ProvenPairs() {
  const ctx = use(BenchContext);
  if (!ctx) return null;
  const { bench, lang } = ctx;
  const t = pairs[lang];
  const rows = bench.verdicts.filter((v) => proven(v) && v.sameResult!.corpora.length > 0);
  if (!rows.length) return null;
  return (
    <div className="proven-pairs bx not-prose" data-vxc-data="">
      <table className="bx-table bx-stack">
        <thead>
          <tr>
            <th scope="col">{t.tool}</th>
            <th scope="col">{t.on}</th>
            <th scope="col">{t.proof}</th>
          </tr>
        </thead>
        <tbody>
          {rows.map((v) => (
            <tr key={`${v.tool}-${v.peer}`}>
              <th scope="row">
                {v.tool} vs {v.peer}
                <span className="bx-sub">{v.peerVersion}</span>
                {v.status === 'partial' ? <Badge tone="wait">{t.partial}</Badge> : null}
              </th>
              <td data-label={t.on}>
                {v.sameResult!.corpora.map((c, i) => (
                  <Fragment key={c}>
                    {i > 0 ? ', ' : null}
                    <CorpusLink refs={bench.refs} id={c} lang={lang} />
                  </Fragment>
                ))}
              </td>
              <td data-label={t.proof}>
                <code>{v.sameResult!.proof}</code>
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
