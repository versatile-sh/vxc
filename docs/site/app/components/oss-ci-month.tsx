import { useParams } from 'react-router';
import { Badge, type Tone } from '@/kit';
import data from '../../../benchmarks/src/oss-ci-month.json';
import { langOf, type Lang } from '@/lib/i18n';
import { shownLine } from '@/lib/ci-month';
import { fixed } from '@/lib/format';
import { BarLine } from './bar-line';
import { categories, copy, type Status } from '@/lib/ci-month-copy';
import '../bench.css';

type Result = {
  job_minutes_saved: number;
  dev_wait_hours_saved: number;
  cpu_hours_saved: number;
  gb_hours_saved: number;
  usd_if_private_saved: number;
  kwh_saved: number;
};
type Line = {
  id: string;
  project: string;
  what: string;
  what_pt: string;
  why_pt: string;
  status: Status;
  why: string;
  scenario: string[] | null;
  executions: number;
  job_minutes: number;
  share_of_all_minutes: number | null;
  ceiling_usd_if_private: number;
  prs_where_line_is_critical_path: number;
  result: Result | null;
};
type Wall = { n: number; median: number | null; p90: number | null; critical_path: Record<string, number> };
type Project = {
  platform: string;
  job_minutes: number;
  billed_minutes: number;
  usd_if_private: number;
  categories: Record<string, number>;
  pr_wall_to_green_min: Wall;
  ci_runs?: { pull_request: number; push: number; reattempted: number };
  events?: Record<string, number>;
  reattempt_minutes?: number;
  retests?: number;
};
type Data = { window: string[]; generated: string; projects: Record<string, Project>; lines: Line[]; saved_totals_measured_lines_only: Record<string, Result> };

const raw = data as unknown as Data;
const d: Data = { ...raw, lines: raw.lines.map(shownLine) };
const order = ['etcd', 'prometheus', 'hugo'].filter((k) => d.projects[k]?.job_minutes != null);

function pct(v: number, lang: Lang) {
  return `${fixed(lang, v * 100, 1)}%`;
}

function Summary({ lang }: { lang: Lang }) {
  const t = copy[lang];
  const p = order.map((k) => d.projects[k]);
  const rows: [string, (x: Project) => string][] = [
    [t.platform, (x) => x.platform],
    [t.jobMinutes, (x) => fixed(lang, x.job_minutes, 0)],
    [t.billed, (x) => fixed(lang, x.billed_minutes, 0)],
    [t.usd, (x) => `$${fixed(lang, x.usd_if_private, 2)}`],
    [t.prRuns, (x) => (x.ci_runs ? `${fixed(lang, x.ci_runs.pull_request, 0)} · ${fixed(lang, x.ci_runs.push, 0)}` : `${fixed(lang, x.events?.presubmits ?? 0, 0)} · ${fixed(lang, x.events?.postsubmits ?? 0, 0)}`)],
    [t.rerun, (x) => (x.reattempt_minutes != null ? fixed(lang, x.reattempt_minutes, 0) : `${fixed(lang, x.retests ?? 0, 0)} retests`)],
    [t.wall, (x) => (x.pr_wall_to_green_min.median != null ? `${fixed(lang, x.pr_wall_to_green_min.median, 1)} · ${fixed(lang, x.pr_wall_to_green_min.p90 ?? 0, 1)} (n=${x.pr_wall_to_green_min.n})` : '–')],
    [t.critical, (x) => Object.entries(x.pr_wall_to_green_min.critical_path).map(([k, v]) => `${k} ${v}`).join(', ')],
  ];
  return (
    <div className="bx not-prose">
      <table className="oss-month bx-table bx-stack">
        <thead>
          <tr>
            <th scope="col">{t.metric}</th>
            {order.map((k) => (
              <th key={k} scope="col">
                {k}
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {rows.map(([label, f]) => (
            <tr key={label}>
              <th scope="row">{label}</th>
              {p.map((x, i) => (
                <td key={order[i]} data-label={order[i]}>{f(x)}</td>
              ))}
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}

function Categories({ lang, project }: { lang: Lang; project: string }) {
  const t = copy[lang];
  const x = d.projects[project];
  const max = Math.max(...Object.values(x.categories));
  return (
    <div className="bx not-prose">
      <h3>{project}</h3>
      <ul className="oss-month bx-bars" aria-label={`${t.category} · ${project}`}>
        {Object.entries(x.categories).map(([k, v]) => (
          <li key={k}>
            <span className="bx-who">
              <b>{categories[lang][k] ?? k}</b>
            </span>
            <BarLine share={(v / max) * 100}>{pct(v / x.job_minutes, lang)}</BarLine>
            <span className="bx-aside">
              {fixed(lang, v, 0)} {t.minutes.toLowerCase()}
            </span>
          </li>
        ))}
      </ul>
    </div>
  );
}

function Saved({ r, lang }: { r: Result; lang: Lang }) {
  const t = copy[lang];
  const values = [fixed(lang, r.job_minutes_saved, 0), fixed(lang, r.dev_wait_hours_saved, 1), fixed(lang, r.cpu_hours_saved, 1), fixed(lang, r.gb_hours_saved, 1), `$${fixed(lang, r.usd_if_private_saved, 2)}`, fixed(lang, r.kwh_saved, 2)];
  return (
    <span className="bx-scope">
      {t.savedCols.map((label, i) => (
        <span key={label}>
          <b>{values[i]}</b> <span className="bx-muted">{label}</span>
        </span>
      ))}
    </span>
  );
}

const tones: Record<Status, Tone> = { measured: 'good', pending: 'wait', blocked: 'bad', 'no-scenario': 'plain' };

function State({ status, children }: { status: Status; children: string }) {
  return (
    <span className="oss-month-status" data-status={status}>
      <Badge tone={tones[status]}>{children}</Badge>
    </span>
  );
}

function Lines({ lang }: { lang: Lang }) {
  const t = copy[lang];
  return (
    <div className="bx not-prose">
      <table className="oss-month bx-table bx-stack">
        <thead>
          <tr>
            <th scope="col">{t.line}</th>
            <th scope="col" className="bx-num">{t.real}</th>
            <th scope="col" className="bx-num">{t.ceiling}</th>
            <th scope="col">{t.saved}</th>
          </tr>
        </thead>
        <tbody>
          {order.flatMap((p) =>
            d.lines
              .filter((l) => l.project === p)
              .map((l) => (
                <tr key={l.id}>
                  <th scope="row">
                    <span className="oss-month-project bx-sub">{l.project}</span>
                    {lang === 'en' ? l.what : l.what_pt}
                    <span className="bx-sub">{lang === 'en' ? l.why : l.why_pt}</span>
                    {l.scenario ? <code className="bx-sub">{l.scenario[1]}</code> : null}
                  </th>
                  <td className="bx-num" data-label={t.real}>
                    {fixed(lang, l.job_minutes, 0)}
                    <span className="bx-sub">{pct(l.share_of_all_minutes ?? 0, lang)}</span>
                    <span className="bx-sub">
                      {t.runs}: {fixed(lang, l.executions, 0)}
                    </span>
                  </td>
                  <td className="bx-num" data-label={t.ceiling}>${fixed(lang, l.ceiling_usd_if_private, 2)}</td>
                  <td data-label={t.saved}>{l.result ? <Saved r={l.result} lang={lang} /> : <State status={l.status}>{t.status[l.status]}</State>}</td>
                </tr>
              )),
          )}
        </tbody>
      </table>
    </div>
  );
}

function Totals({ lang }: { lang: Lang }) {
  const t = copy[lang];
  return (
    <div className="bx not-prose">
      <table className="oss-month bx-table bx-stack">
        <thead>
          <tr>
            <th scope="col">{t.project}</th>
            <th scope="col">
              {t.saved} ({t.total})
            </th>
          </tr>
        </thead>
        <tbody>
          {order.map((p) => {
            const r = d.saved_totals_measured_lines_only[p];
            const measured = d.lines.some((l) => l.project === p && l.result);
            return (
              <tr key={p}>
                <th scope="row">{p}</th>
                <td data-label={t.saved}>{measured ? <Saved r={r} lang={lang} /> : <State status="pending">{t.none}</State>}</td>
              </tr>
            );
          })}
        </tbody>
      </table>
    </div>
  );
}

/** One part of the OSS CI month case study, read from docs/benchmarks/src/oss-ci-month.json. */
export function OssCiMonth({ part, project }: { part: 'summary' | 'categories' | 'lines' | 'totals'; project?: string }) {
  const lang = langOf(useParams().lang);
  if (part === 'summary') return <Summary lang={lang} />;
  if (part === 'categories' && project && !order.includes(project)) return null;
  if (part === 'categories' && project) return <Categories lang={lang} project={project} />;
  if (part === 'lines') return <Lines lang={lang} />;
  return <Totals lang={lang} />;
}
