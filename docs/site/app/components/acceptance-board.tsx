import { createContext, use, type ReactNode } from 'react';
import { Link } from '@/components/site-link';
import { Facts, Fold, vars } from '@/kit';
import { copy, times, type ViewKey } from '@/lib/acceptance-copy';
import { aheadOnAll, metrics, phases, type Acceptance, type Metric, type Phase, type Spread, type Verdict } from '@/lib/acceptance-model';
import { fixed } from '@/lib/format';
import { prefix, type Lang } from '@/lib/i18n';
import { repoUrl } from '@/lib/shared';
import { AcceptanceRepos } from './acceptance-repos';
import '../bench.css';

const order: Verdict[] = ['faster', 'tie', 'slower', 'unassessed'];

const viewKeys: readonly ViewKey[] = [...phases, 'mem'];

function SpreadCell({ s, metric, lang }: { s: Spread; metric: Metric; lang: Lang }) {
  const t = copy[lang];
  const total = order.reduce((n, v) => n + s.count[v], 0);
  const words = aheadOnAll(s) && s.count.unassessed === 0
    ? [`${total} ${t.verdict[metric].faster}`, `${s.count.faster} ${t.beyond}`]
    : order.filter((v) => s.count[v] > 0).map((v) => `${s.count[v]} ${t.verdict[metric][v]}`);
  return (
    <td data-ahead={aheadOnAll(s) || undefined} data-label={t.metric[metric]}>
      <span className="acc-median bx-big">{times(lang, s.median)}</span>
      <span className="bx-sub" title={t.range}>
        {times(lang, s.min)} – {times(lang, s.max)}
      </span>
      {s.count.unassessed === total ? null : (
        <>
          <span className="acc-bar" aria-hidden="true">
            {order.map((v) => (s.count[v] ? <span key={v} data-v={v} style={vars({ '--n': s.count[v] / total })} /> : null))}
          </span>
          <span className="bx-sub">{words.join(' · ')}</span>
        </>
      )}
    </td>
  );
}

/** The 100-repository run of vxlint against golangci-lint: the median ratio of each phase and metric, then every comparable repository under the phase the reader picks, the noise bands, and the repositories with no ratio and why. */
export function AcceptanceBoard({ data, lang, method }: { data: Acceptance; lang: Lang; method: string }) {
  const t = copy[lang];
  const judged = data.toolchains.judged.length > 0 && phases.some((p) => metrics.some((m) => data.bands[p][m] != null));
  const band = (p: Phase, m: Metric) => {
    const value = data.bands[p][m];
    return judged && value != null ? `±${fixed(lang, value * 100, 0)}%` : null;
  };
  const cpus = data.run.cpus.length;
  const waves = String(data.run.waves);
  return (
    <div className="acc bx not-prose" id="acceptance-board" data-vxc-data="">
      <table className="acc-summary bx-table bx-stack">
        <caption>{t.caption}</caption>
        <thead>
          <tr>
            <td />
            {metrics.map((m) => (
              <th key={m} scope="col">
                {t.metric[m]}
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {phases.map((p) => (
            <tr key={p}>
              <th scope="row">
                <span className="acc-phase">{t.phase[p].name}</span>
                <span className="bx-sub">{t.phase[p].what}</span>
              </th>
              {metrics.map((m) => (
                <SpreadCell key={m} s={data.spread[p][m]} metric={m} lang={lang} />
              ))}
            </tr>
          ))}
        </tbody>
      </table>
      <p className="acc-note bx-note">
        {judged ? (
          <>
            {data.toolchains.unjudged.length ? `${t.unjudged(data.toolchains.unjudged.join(', '), data.toolchains.judged.join(', '))} ` : null}
            {t.bands}: {phases.map((p) => `${t.phase[p].name} ${metrics.map((m) => band(p, m) ?? '—').join(' / ')}`).join(' · ')}. {t.legend}
          </>
        ) : t.noJudgments}
      </p>

      <AcceptanceRepos rows={data.rows} lang={lang} />

      <div>
        <Fold title={t.meaning}>
          <Facts
            items={[
              ...([['repo', t.repo], ['goFiles', t.goFiles], ['peerCold', 'golangci-lint'], ['oursCold', 'vxlint']] as const).map(([k, label]): [string, string] => [label, t.tip[k](waves, null)]),
              ...viewKeys.map((v): [string, ReactNode] => [t.views[v], <span data-tip={v}>{t.tip[v](waves, band(v === 'mem' ? 'cold' : v, v === 'mem' ? 'mem' : 'wall'))}</span>]),
            ]}
          />
        </Fold>
        <Fold title={<span className="acc-out">{t.notTimed(String(data.total - data.comparable), String(data.total))}</span>}>
          <p className="bx-muted">{t.notTimedWhy}</p>
          <Facts items={data.notTimed.map((g) => [`${g.repos.length} · ${t.reason[g.reason]}`, g.repos.join(', ')])} />
        </Fold>
      </div>

      <p className="acc-facts bx-links">
        <span>
          <a href={`${repoUrl}/blob/main/${data.run.data}`}>{t.facts.run}</a> <code>{data.run.id}</code> · {data.run.date}
        </span>
        <span>
          {t.facts.commit} <code>{data.run.vxc.slice(0, 9)}</code> · golangci-lint {data.run.peer} · Go {data.run.go}
        </span>
        <span>{t.facts.runner(String(data.run.vcpus), String(cpus))}</span>
        <span>{t.facts.runs(String(data.run.waves))}</span>
        <Link to={method}>{t.facts.method}</Link>
      </p>
    </div>
  );
}

/** The parity headline of the acceptance run: per vxc path, how many repositories gave identical findings, matched through a documented difference, differed or failed. */
export function AcceptanceParity({ data, lang }: { data: Acceptance; lang: Lang }) {
  const t = copy[lang].parity;
  const kinds = ['identical', 'known', 'different', 'failed'] as const;
  return (
    <div className="acc-parity bx not-prose">
      <p className="bx-muted">{t.caption}</p>
      <ul className="bx-bars">
        {data.parity.paths.map((p) => {
          const total = kinds.reduce((n, k) => n + p[k], 0);
          return (
            <li key={p.path}>
              <span className="bx-who">
                <b>{t.path[p.path].name}</b>
                <span className="bx-muted">{t.path[p.path].what}</span>
              </span>
              <span className="acc-bar" aria-hidden="true">
                {kinds.map((k) => (p[k] ? <span key={k} data-v={k === 'identical' ? 'faster' : k === 'known' ? 'tie' : 'slower'} style={vars({ '--n': p[k] / total })} /> : null))}
              </span>
              <span className="bx-aside">
                {kinds.map((k) => (
                  <span key={k} data-kind={k}>
                    {p[k]} {t[k]}
                  </span>
                ))}
              </span>
            </li>
          );
        })}
      </ul>
      <p className="bx-links">
        <span>
          <a href={`${repoUrl}/blob/main/${data.parity.data}`}>{t.data}</a> <code>{data.parity.run}</code>
        </span>
        <span>{t.count(String(data.parity.repos), String(data.parity.excluded))}</span>
        <span>
          {t.again} <code>mise run accept:one -- prometheus/prometheus</code>
        </span>
      </p>
    </div>
  );
}

/** The acceptance run a docs page was built with, when its source includes AcceptanceRun. */
export const AcceptanceContext = createContext<{ data: Acceptance; lang: Lang } | null>(null);

/** The 100-repository board inside a docs page, from the run its loader read. */
export function AcceptanceRun() {
  const ctx = use(AcceptanceContext);
  if (!ctx) return null;
  return <AcceptanceBoard data={ctx.data} lang={ctx.lang} method={`${prefix(ctx.lang)}/docs/learn/benchmark-methodology#the-100-repository-run-what-it-covers`} />;
}

/** The parity headline of the acceptance run inside a docs page. */
export function AcceptanceParityRun() {
  const ctx = use(AcceptanceContext);
  return ctx ? <AcceptanceParity data={ctx.data} lang={ctx.lang} /> : null;
}
