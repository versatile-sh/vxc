import { useId, useState } from 'react';
import { speedup, type Bench, type BenchGroup, type BenchRow, type Scenario } from '@/lib/bench-model';
import type { Lang } from '@/lib/i18n';

type Family = 'lint' | 'fmt';
type Tab = Scenario | 'cached';

export type GridCopy = {
  family: { lint: string; fmt: string };
  scenario: Record<Tab, string>;
  scenarioNote: Record<Tab, string>;
  corpus: string;
  cols: { tool: string; work: string; time: string; speedup: string; cpu: string; ram: string; findings: string; cores: string };
  groups: { same: string; other: string; parser: string };
  titles: Record<string, string>;
  notMeasured: string;
  noCache: string;
  baseline: string;
  sameFindings: string;
  killed: string;
  cachedEmpty: string;
  fmtIntro: string;
  fmtPlanned: string;
  fmtWhy: string;
  corpora: Record<string, string>;
  goFiles: string;
  pinned: string;
  machine: string;
};

function seconds(s: number | null, lang: Lang): string | null {
  if (s === null) return null;
  const f = new Intl.NumberFormat(lang === 'en' ? 'en-US' : 'pt-BR', { maximumFractionDigits: s < 1 ? 0 : s < 10 ? 2 : 1, minimumFractionDigits: s < 1 ? 0 : s < 10 ? 2 : 1 });
  return s < 1 ? `${f.format(s * 1000)} ms` : `${f.format(s)} s`;
}

function num(n: number | null, lang: Lang, digits = 0): string | null {
  return n === null ? null : new Intl.NumberFormat(lang === 'en' ? 'en-US' : 'pt-BR', { maximumFractionDigits: digits }).format(n);
}

function ratio(x: number, lang: Lang): string {
  return `${num(x, lang, x >= 100 ? 0 : 1)}×`;
}

function Cell({ value, missing }: { value: string | null; missing: string }) {
  return value === null ? <span className="missing">{missing}</span> : <>{value}</>;
}

function GroupRows({ group, scenario, lang, t, bodyId }: { group: BenchGroup; scenario: Scenario; lang: Lang; t: GridCopy; bodyId: string }) {
  const x = group.kind === 'same' ? speedup(group, scenario) : null;
  const max = Math.max(...group.rows.map((r) => r[scenario].s ?? 0));
  return (
    <tbody id={bodyId} data-kind={group.kind}>
      <tr className="group-head">
        <th colSpan={8} scope="colgroup">
          <span className="group-kind">{t.groups[group.kind]}</span>
          <span className="group-title">{t.titles[group.title] ?? group.title}</span>
        </th>
      </tr>
      {group.rows.map((r: BenchRow, i) => {
        const m = r[scenario];
        const time = r.status === 'killed' && m.s === null ? t.killed : r.ours && scenario === 'cold' && m.s === null ? t.noCache : seconds(m.s, lang);
        return (
          <tr key={`${r.tool}-${i}`} data-ours={r.ours || undefined}>
            <th scope="row" className="tool">
              {r.tool}
            </th>
            <td className="work">{r.work === 'baseline' ? t.baseline : r.work === 'same findings' ? t.sameFindings : r.work}</td>
            <td className="time">
              <span className="bar" style={{ ['--w' as string]: m.s && max ? `${Math.max((m.s / max) * 100, 1)}%` : '0%' }} aria-hidden="true" />
              <Cell value={time} missing={t.notMeasured} />
            </td>
            <td className="speedup">{group.kind === 'same' ? r.ours ? x ? <strong>{ratio(x, lang)}</strong> : <span className="missing">{t.notMeasured}</span> : <span className="missing">{t.baseline}</span> : ''}</td>
            <td className="num">
              <Cell value={m.cpu === null ? null : `${num(m.cpu, lang, m.cpu < 1 ? 2 : 1)} s`} missing="—" />
            </td>
            <td className="num">
              <Cell value={m.rss === null ? null : `${num(m.rss, lang)} MB`} missing="—" />
            </td>
            <td className="num">
              <Cell value={num(r.findings, lang)} missing="—" />
            </td>
            <td className="num">{m.s !== null ? '4' : '—'}</td>
          </tr>
        );
      })}
    </tbody>
  );
}

export function BenchGrid({ bench, lang, t }: { bench: Bench; lang: Lang; t: GridCopy }) {
  const [family, setFamily] = useState<Family>('lint');
  const [tab, setTab] = useState<Tab>('warm');
  const [corpusId, setCorpusId] = useState('prometheus');
  const id = useId();
  const corpus = bench.corpora.find((c) => c.id === corpusId) ?? bench.corpora[0]!;
  const scenario: Scenario = tab === 'cold' ? 'cold' : 'warm';
  const groups = corpus.groups.filter((g) => tab !== 'cold' || g.rows.some((r) => r.cold.s !== null || r.status === 'killed'));

  return (
    <div className="grid-shell">
      <div className="grid-controls">
        <div role="group" aria-label={t.family.lint + ' / ' + t.family.fmt} className="segmented">
          {(['lint', 'fmt'] as const).map((f) => (
            <button key={f} type="button" aria-pressed={family === f} onClick={() => setFamily(f)}>
              {t.family[f]}
            </button>
          ))}
        </div>
        {family === 'lint' ? (
          <div role="group" aria-label={t.scenario.warm} className="segmented">
            {(['warm', 'cold', 'cached'] as const).map((s) => (
              <button key={s} type="button" aria-pressed={tab === s} onClick={() => setTab(s)}>
                {t.scenario[s]}
              </button>
            ))}
          </div>
        ) : null}
      </div>

      {family === 'lint' ? (
        <>
          <div role="group" aria-label={t.corpus} className="corpus-pills">
            {bench.corpora.map((c) => (
              <button key={c.id} type="button" aria-pressed={c.id === corpus.id} onClick={() => setCorpusId(c.id)}>
                {c.name}
              </button>
            ))}
          </div>
          <p className="corpus-line">
            <a href={corpus.repo}>{corpus.repo.replace('https://github.com/', '')}</a>
            {' · '}
            {t.corpora[corpus.id]}
            {corpus.size ? ` · ${corpus.size}` : ''}
            {corpus.files ? ` · ${num(corpus.files, lang)} ${t.goFiles}` : ''}
            {corpus.pin ? ` · ${t.pinned} ${corpus.pin}` : ''}
          </p>
          <p className="scenario-note">{t.scenarioNote[tab]}</p>
          {tab === 'cached' ? (
            <p className="empty-state">{t.cachedEmpty}</p>
          ) : (
            <div className="table-scroll" tabIndex={0} role="region" aria-label={`${corpus.name} · ${t.scenario[tab]}`}>
              <table className="bench-table">
                <thead>
                  <tr>
                    <th scope="col">{t.cols.tool}</th>
                    <th scope="col">{t.cols.work}</th>
                    <th scope="col">{t.cols.time}</th>
                    <th scope="col">{t.cols.speedup}</th>
                    <th scope="col">{t.cols.cpu}</th>
                    <th scope="col">{t.cols.ram}</th>
                    <th scope="col">{t.cols.findings}</th>
                    <th scope="col">{t.cols.cores}</th>
                  </tr>
                </thead>
                {groups.map((g, i) => (
                  <GroupRows key={`${g.title}-${i}`} group={g} scenario={scenario} lang={lang} t={t} bodyId={`${id}-${i}`} />
                ))}
              </table>
            </div>
          )}
        </>
      ) : (
        <>
          <p className="scenario-note">{t.fmtIntro}</p>
          <div className="table-scroll" tabIndex={0} role="region" aria-label={t.family.fmt}>
            <table className="bench-table">
              <thead>
                <tr>
                  <th scope="col">{t.cols.tool}</th>
                  <th scope="col">{t.fmtWhy}</th>
                  <th scope="col">{t.cols.time}</th>
                  <th scope="col">{t.cols.cpu}</th>
                  <th scope="col">{t.cols.ram}</th>
                </tr>
              </thead>
              <tbody>
                <tr data-ours>
                  <th scope="row" className="tool">
                    vxfmt
                  </th>
                  <td className="work">{t.fmtPlanned}</td>
                  <td className="time">
                    <span className="missing">{t.notMeasured}</span>
                  </td>
                  <td className="num">—</td>
                  <td className="num">—</td>
                </tr>
                {bench.formatPeers.map((p) => (
                  <tr key={p.tool}>
                    <th scope="row" className="tool">
                      {p.tool}
                    </th>
                    <td className="work">{p.why}</td>
                    <td className="time">
                      <span className="missing">{t.notMeasured}</span>
                    </td>
                    <td className="num">—</td>
                    <td className="num">—</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </>
      )}
      <p className="machine">{t.machine}: {bench.machine}.</p>
    </div>
  );
}
