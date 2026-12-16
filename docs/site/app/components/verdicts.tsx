import type { Range, Verdict } from '@/lib/bench-model';
import type { Lang } from '@/lib/i18n';

const copy: Record<Lang, { title: string; same: string; pending: string; more: string; less: string; warm: string; cold: string; cpu: string; ram: string; targets: string; floor: string; below: (n: number) => string; unmeasured: (n: number) => string; met: string; gap: (x: string) => string; peer: string; faster: string; less_: string; status: Record<Verdict['status'], string>; proof: string; corpora: (n: number) => string; earlier: (date: string) => string; ratio: string }> = {
  en: {
    title: 'Verdicts',
    same: 'same result',
    pending: 'pending measurement',
    more: 'vxc has, the peer lacks',
    less: 'the peer has, vxc lacks',
    warm: 'Warm',
    cold: 'Cold',
    cpu: 'CPU',
    ram: 'RAM',
    targets: 'Targets',
    floor: '10× floor',
    below: (n) => `${n} below 10×`,
    unmeasured: (n) => `${n} unmeasured`,
    met: 'met',
    gap: (x) => `${x} short`,
    peer: 'Peer',
    faster: 'faster',
    less_: 'less',
    status: { measured: 'measured', partial: 'partly measured', 're-measuring': 're-measuring on the current binary', pending: 'pending' },
    proof: 'Proof',
    earlier: (d) => `measured ${d} on an earlier build`,
    ratio: 'peer time ÷ vxc time',
    corpora: (n) => `on ${n} repositories`,
  },
  'pt-br': {
    title: 'Veredictos',
    same: 'mesmo resultado',
    pending: 'medição pendente',
    more: 'o vxc tem, o par não',
    less: 'o par tem, o vxc não',
    warm: 'Quente',
    cold: 'Frio',
    cpu: 'CPU',
    ram: 'RAM',
    targets: 'Metas',
    floor: 'Piso de 10×',
    below: (n) => `${n} abaixo de 10×`,
    unmeasured: (n) => `${n} sem medição`,
    met: 'atingida',
    gap: (x) => `faltam ${x}`,
    peer: 'Par',
    faster: 'mais rápido',
    less_: 'menos',
    status: { measured: 'medido', partial: 'medido em parte', 're-measuring': 'remedindo no binário atual', pending: 'pendente' },
    proof: 'Prova',
    earlier: (d) => `medido em ${d} num build anterior`,
    ratio: 'tempo do par ÷ tempo do vxc',
    corpora: (n) => `em ${n} repositórios`,
  },
};

function x(v: number, lang: Lang) {
  return `${new Intl.NumberFormat(lang === 'en' ? 'en-US' : 'pt-BR', { maximumFractionDigits: v >= 100 ? 0 : 1 }).format(v)}×`;
}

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
  if (!red && !unmeasured) return <span data-floor="met">{t.met}</span>;
  return <span data-floor="below">{[red ? t.below(red) : null, unmeasured ? t.unmeasured(unmeasured) : null].filter(Boolean).join(', ')}</span>;
}

function Same({ v, t }: { v: Verdict; t: (typeof copy)['en'] }) {
  if (!v.sameResult || !v.sameResult.corpora.length) return <span className="missing">{t.pending}</span>;
  return (
    <span className="verdict-same" title={`${t.proof}: ${v.sameResult.proof}`}>
      <span className="ok">✓</span> {t.same} {t.corpora(v.sameResult.corpora.length)}
    </span>
  );
}

function Targets({ v, lang, t }: { v: Verdict; lang: Lang; t: (typeof copy)['en'] }) {
  if (!v.targets.length) return <span className="missing">—</span>;
  return (
    <ul className="verdict-targets">
      {v.targets.map((g) => (
        <li key={g.metric} data-met={g.met || undefined} title={g.why}>
          {g.metric} ≥ {x(g.min, lang)}: {g.met ? t.met : g.gap ? t.gap(x(g.gap, lang)) : t.pending}
        </li>
      ))}
    </ul>
  );
}

/** Each peer of a tool: the same result and its proof, what each side has, the speed, CPU and memory ranges, and the targets. */
export function Verdicts({ verdicts, lang, tool, compact = false }: { verdicts: Verdict[]; lang: Lang; tool?: string; compact?: boolean }) {
  const t = copy[lang];
  const list = (tool ? verdicts.filter((v) => v.tool === tool) : verdicts).filter((v) => shown(v));
  if (!list.length) return null;
  if (compact)
    return (
      <section className="verdicts-compact" aria-label={t.title}>
        <p className="metric-name">{t.title}</p>
        <ul>
          {list.map((v) => (
            <li key={`${v.tool}-${v.peer}`} className="bubble">
              <span className="verdict-peer">
                vs <b>{v.peer}</b> {v.peerVersion ? <span className="ranked-setup">{v.peerVersion}</span> : null}
              </span>
              <Same v={v} t={t} />
              <span className="verdict-speed">
                {(() => {
                  const sh = shown(v)!;
                  return (
                    <>
                      {range(sh.warm, lang, t.pending, sh.date ? undefined : v.floor?.min)} {sh.warm!.lo >= 1 ? t.faster : t.ratio} ({t.warm.toLowerCase()})
                      {sh.date ? <span className="ranked-setup"> · {t.earlier(sh.date)}</span> : null}
                    </>
                  );
                })()}
              </span>
            </li>
          ))}
        </ul>
      </section>
    );
  return (
    <section className="verdicts-full" data-vxc-data="" aria-label={t.title}>
      <h3 className="ranked-title">{t.title}</h3>
      <div className="table-scroll bubble">
        <table className="rank-table text-table verdict-table">
          <thead>
            <tr>
              <th scope="col">{t.peer}</th>
              <th scope="col">{t.same}</th>
              <th scope="col">{t.more}</th>
              <th scope="col">{t.less}</th>
              <th scope="col" className="num">{t.warm}</th>
              <th scope="col" className="num">{t.cold}</th>
              <th scope="col" className="num">{t.cpu}</th>
              <th scope="col" className="num">{t.ram}</th>
              <th scope="col">{t.targets}</th>
              <th scope="col">{t.floor}</th>
            </tr>
          </thead>
          <tbody>
            {list.map((v) => (
              <tr key={`${v.tool}-${v.peer}`}>
                <th scope="row">
                  <span className="mono">
                    {v.tool} vs {v.peer}
                  </span>
                  <span className="metric-repo">
                    {v.peerVersion ? `${v.peerVersion} · ` : ''}
                    {t.status[v.status]}
                    {shown(v)!.date ? ` · ${t.earlier(shown(v)!.date!)}` : ''}
                  </span>
                </th>
                <td>
                  <Same v={v} t={t} />
                </td>
                <td>{v.more.length ? <ul className="verdict-list">{v.more.map((m) => <li key={m}>{m}</li>)}</ul> : '—'}</td>
                <td>{v.less.length ? <ul className="verdict-list">{v.less.map((m) => <li key={m}>{m}</li>)}</ul> : '—'}</td>
                <td className="num">{range(shown(v)!.warm, lang, t.pending, shown(v)!.date ? undefined : v.floor?.min)}</td>
                <td className="num">{range(shown(v)!.cold, lang, t.pending, shown(v)!.date ? undefined : v.floor?.min)}</td>
                <td className="num">{range(shown(v)!.cpu, lang, t.pending, shown(v)!.date ? undefined : v.floor?.min)}</td>
                <td className="num">{range(shown(v)!.ram, lang, t.pending, shown(v)!.date ? undefined : v.floor?.min)}</td>
                <td>
                  <Targets v={v} lang={lang} t={t} />
                </td>
                <td>
                  <Floor v={v} t={t} />
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </section>
  );
}
