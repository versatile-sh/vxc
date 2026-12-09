import { useParams } from 'react-router';
import data from '../../../benchmarks/src/oss-ci-month.json';
import { langOf, type Lang } from '@/lib/i18n';
import { shownLine } from '@/lib/ci-month';

type Status = 'measured' | 'pending' | 'blocked' | 'no-scenario';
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

const en = {
  metric: 'October 2026',
  platform: 'CI platform',
  jobMinutes: 'Job minutes (all workflows)',
  billed: 'Billed minutes (each job rounded up)',
  usd: 'USD if the repository were private',
  prRuns: 'PR runs · push/post-merge runs',
  rerun: 'Re-run minutes · retests',
  wall: 'PR wall time to green, median · p90 (min)',
  critical: 'Critical path of green PRs',
  category: 'Category',
  minutes: 'Minutes',
  share: 'Share',
  line: 'Line',
  real: 'Real minutes (share)',
  runs: 'Executions',
  ceiling: 'Ceiling, USD if private',
  saved: 'Saved with vxc',
  savedCols: 'Minutes · dev-wait h · CPU-h · GB·h · USD · kWh',
  none: 're-measuring',
  project: 'Project',
  total: 'Measured lines only',
  status: { measured: 'measured', pending: 're-measuring', blocked: 'blocked: coverage', 'no-scenario': 'no scenario' } as Record<Status, string>,
};

const copy: Record<Lang, typeof en> = {
  en,
  'pt-br': {
    metric: 'Outubro de 2026',
    platform: 'Plataforma de CI',
    jobMinutes: 'Minutos de job (todos os workflows)',
    billed: 'Minutos cobrados (cada job arredondado para cima)',
    usd: 'USD se o repositório fosse privado',
    prRuns: 'Execuções de PR · de push/pós-merge',
    rerun: 'Minutos de reexecução · retests',
    wall: 'Tempo até o PR ficar verde, mediana · p90 (min)',
    critical: 'Caminho crítico dos PRs verdes',
    category: 'Categoria',
    minutes: 'Minutos',
    share: 'Fatia',
    line: 'Linha',
    real: 'Minutos reais (fatia)',
    runs: 'Execuções',
    ceiling: 'Teto, USD se privado',
    saved: 'Poupado com o vxc',
    savedCols: 'Minutos · h de espera · CPU-h · GB·h · USD · kWh',
    none: 'remedindo',
    project: 'Projeto',
    total: 'Só linhas medidas',
    status: { measured: 'medido', pending: 'remedindo', blocked: 'bloqueado: cobertura', 'no-scenario': 'sem cenário' },
  },
};

const categories: Record<Lang, Record<string, string>> = {
  en: {
    test: 'Tests in their own step (go test, mage test, 386, Windows)',
    'unit-bundle': 'Unit-test bundle (make / mage check: style, vet, go test -race)',
    lint: 'Lint (golangci-lint, staticcheck, go vet, govulncheck)',
    fmt: 'Format check',
    setup: 'Setup and teardown (checkout, toolchains, caches)',
    other: 'Other CI steps (build, generate, diff)',
    'other workflows': 'Other workflows (images, CodeQL, bots)',
    'unit test': 'Unit tests (amd64, arm64, 386)',
    'lint+fmt bundle (make verify + make fix)': 'Lint and format bundle (make verify + make fix)',
    build: 'Build',
    'other tests (e2e, integration, robustness, fuzz, coverage)': 'Other tests (e2e, integration, robustness, fuzz, coverage)',
  },
  'pt-br': {
    test: 'Testes em step próprio (go test, mage test, 386, Windows)',
    'unit-bundle': 'Pacote de teste unitário (make / mage check: estilo, vet, go test -race)',
    lint: 'Lint (golangci-lint, staticcheck, go vet, govulncheck)',
    fmt: 'Checagem de formatação',
    setup: 'Preparação e encerramento (checkout, toolchains, caches)',
    other: 'Outros steps de CI (build, generate, diff)',
    'other workflows': 'Outros workflows (imagens, CodeQL, bots)',
    'unit test': 'Testes unitários (amd64, arm64, 386)',
    'lint+fmt bundle (make verify + make fix)': 'Pacote de lint e formatação (make verify + make fix)',
    build: 'Build',
    'other tests (e2e, integration, robustness, fuzz, coverage)': 'Outros testes (e2e, integração, robustez, fuzz, cobertura)',
  },
};

function num(v: number, lang: Lang, digits = 0) {
  return new Intl.NumberFormat(lang === 'en' ? 'en-US' : 'pt-BR', { maximumFractionDigits: digits, minimumFractionDigits: digits }).format(v);
}

function pct(v: number, lang: Lang) {
  return `${num(v * 100, lang, 1)}%`;
}

function Summary({ lang }: { lang: Lang }) {
  const t = copy[lang];
  const p = order.map((k) => d.projects[k]);
  const rows: [string, (x: Project) => string][] = [
    [t.platform, (x) => x.platform],
    [t.jobMinutes, (x) => num(x.job_minutes, lang)],
    [t.billed, (x) => num(x.billed_minutes, lang)],
    [t.usd, (x) => `$${num(x.usd_if_private, lang, 2)}`],
    [t.prRuns, (x) => (x.ci_runs ? `${num(x.ci_runs.pull_request, lang)} · ${num(x.ci_runs.push, lang)}` : `${num(x.events?.presubmits ?? 0, lang)} · ${num(x.events?.postsubmits ?? 0, lang)}`)],
    [t.rerun, (x) => (x.reattempt_minutes != null ? num(x.reattempt_minutes, lang) : `${num(x.retests ?? 0, lang)} retests`)],
    [t.wall, (x) => (x.pr_wall_to_green_min.median != null ? `${num(x.pr_wall_to_green_min.median, lang, 1)} · ${num(x.pr_wall_to_green_min.p90 ?? 0, lang, 1)} (n=${x.pr_wall_to_green_min.n})` : '–')],
    [t.critical, (x) => Object.entries(x.pr_wall_to_green_min.critical_path).map(([k, v]) => `${k} ${v}`).join(', ')],
  ];
  return (
    <div className="table-scroll bubble">
      <table className="oss-month">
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
                <td key={order[i]}>{f(x)}</td>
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
  return (
    <div className="table-scroll bubble">
      <table className="oss-month">
        <thead>
          <tr>
            <th scope="col">
              {t.category} · {project}
            </th>
            <th scope="col">{t.minutes}</th>
            <th scope="col">{t.share}</th>
          </tr>
        </thead>
        <tbody>
          {Object.entries(x.categories).map(([k, v]) => (
            <tr key={k}>
              <th scope="row">{categories[lang][k] ?? k}</th>
              <td>{num(v, lang)}</td>
              <td>{pct(v / x.job_minutes, lang)}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}

function saved(r: Result, lang: Lang) {
  return [num(r.job_minutes_saved, lang), num(r.dev_wait_hours_saved, lang, 1), num(r.cpu_hours_saved, lang, 1), num(r.gb_hours_saved, lang, 1), `$${num(r.usd_if_private_saved, lang, 2)}`, num(r.kwh_saved, lang, 2)].join(' · ');
}

function Lines({ lang }: { lang: Lang }) {
  const t = copy[lang];
  return (
    <div className="table-scroll bubble">
      <table className="oss-month">
        <thead>
          <tr>
            <th scope="col">{t.line}</th>
            <th scope="col">{t.real}</th>
            <th scope="col">{t.runs}</th>
            <th scope="col">{t.ceiling}</th>
            <th scope="col">
              {t.saved}
              <span className="oss-month-sub">{t.savedCols}</span>
            </th>
          </tr>
        </thead>
        <tbody>
          {order.flatMap((p) =>
            d.lines
              .filter((l) => l.project === p)
              .map((l) => (
                <tr key={l.id}>
                  <th scope="row">
                    <span className="oss-month-project">{l.project}</span> {lang === 'en' ? l.what : l.what_pt}
                    <span className="oss-month-sub">{lang === 'en' ? l.why : l.why_pt}</span>
                    {l.scenario ? <code className="oss-month-sub">{l.scenario[1]}</code> : null}
                  </th>
                  <td>
                    {num(l.job_minutes, lang)} ({pct(l.share_of_all_minutes ?? 0, lang)})
                  </td>
                  <td>{num(l.executions, lang)}</td>
                  <td>${num(l.ceiling_usd_if_private, lang, 2)}</td>
                  <td>{l.result ? saved(l.result, lang) : <span className="oss-month-status" data-status={l.status}>{t.status[l.status]}</span>}</td>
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
    <div className="table-scroll bubble">
      <table className="oss-month">
        <thead>
          <tr>
            <th scope="col">{t.project}</th>
            <th scope="col">
              {t.saved} ({t.total})<span className="oss-month-sub">{t.savedCols}</span>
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
                <td>{measured ? saved(r, lang) : <span className="oss-month-status" data-status="pending">{t.none}</span>}</td>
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
