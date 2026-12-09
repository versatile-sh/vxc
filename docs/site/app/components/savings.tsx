import { useId, useState } from 'react';
import type { Lang } from '@/lib/i18n';
import { defaultTeam, project, type Measured, type Savings, type SavingStep, type Team } from '@/lib/race-model';
import { repoUrl } from '@/lib/shared';
import { Field } from './field';
import { RunLink, times } from './hero-race';

type FieldId = keyof Team;

type Copy = {
  inputs: string;
  fields: Record<FieldId, string>;
  steps: string;
  step: Record<SavingStep['id'], string>;
  scenario: string;
  perRun: (peer: string, ours: string, saved: string) => string;
  records: string;
  results: string;
  out: { ciMinutes: string; usd: string; waitHours: string; cpuHours: string; kwh: string };
  pipelines: (n: string, pr: string) => string;
  assumptions: string;
  price: string;
};

const copy: Record<Lang, Copy> = {
  en: {
    inputs: 'Your team',
    fields: { engineers: 'Engineers', prsPerDay: 'Pull requests per engineer per day', runsPerPr: 'CI runs per pull request', deploysPerDay: 'Deploys per day', days: 'Working days per month', usdPerMinute: 'USD per runner minute' },
    steps: 'Pipeline steps, from recorded runs',
    step: { lint: 'Lint', test: 'Test', fmt: 'Format check' },
    scenario: 'Scenario',
    perRun: (peer, ours, saved) => `${peer} → ${ours} per run, ${saved} saved`,
    records: 'records',
    results: 'Saved per month',
    out: { ciMinutes: 'CI runner minutes', usd: 'USD of runner time', waitHours: 'Hours engineers wait on CI', cpuHours: 'CPU-hours', kwh: 'kWh of CPU energy' },
    pipelines: (n, pr) => `${n} pipelines a month, ${pr} of them on pull requests`,
    assumptions:
      'Each pipeline runs lint and format once, one after another, on a 4-core Linux runner; deploys run the same pipeline; the author waits on every pull-request run. The seconds are medians of the recorded runs named on each step, on the repository it names, so a larger codebase saves more. CPU energy is 3.76 W per busy vCPU, as the economics model states.',
    price: 'GitHub Actions price',
  },
  'pt-br': {
    inputs: 'O seu time',
    fields: { engineers: 'Engenheiros', prsPerDay: 'Pull requests por engenheiro por dia', runsPerPr: 'Execuções de CI por pull request', deploysPerDay: 'Deploys por dia', days: 'Dias úteis por mês', usdPerMinute: 'USD por minuto de runner' },
    steps: 'Etapas do pipeline, de execuções registradas',
    step: { lint: 'Lint', test: 'Testes', fmt: 'Checagem de formato' },
    scenario: 'Cenário',
    perRun: (peer, ours, saved) => `${peer} → ${ours} por execução, ${saved} economizados`,
    records: 'registros',
    results: 'Economia por mês',
    out: { ciMinutes: 'Minutos de runner de CI', usd: 'USD de tempo de runner', waitHours: 'Horas de engenheiros esperando o CI', cpuHours: 'Horas de CPU', kwh: 'kWh de energia de CPU' },
    pipelines: (n, pr) => `${n} pipelines por mês, ${pr} deles em pull requests`,
    assumptions:
      'Cada pipeline roda lint e formato uma vez, um depois do outro, num runner Linux de 4 núcleos; os deploys rodam o mesmo pipeline; o autor espera cada execução de pull request. Os segundos são medianas das execuções registradas citadas em cada etapa, no repositório que ela cita, então um código maior economiza mais. A energia de CPU é 3,76 W por vCPU ocupada, como diz o modelo econômico.',
    price: 'Preço do GitHub Actions',
  },
};

const fields: { id: FieldId; step: number; min: number }[] = [
  { id: 'engineers', step: 1, min: 1 },
  { id: 'prsPerDay', step: 0.1, min: 0 },
  { id: 'runsPerPr', step: 1, min: 0 },
  { id: 'deploysPerDay', step: 1, min: 0 },
  { id: 'days', step: 1, min: 1 },
  { id: 'usdPerMinute', step: 0.001, min: 0 },
];

const num = (lang: Lang, v: number, digits = 0) => new Intl.NumberFormat(lang === 'en' ? 'en-US' : 'pt-BR', { minimumFractionDigits: digits, maximumFractionDigits: digits }).format(v);

const secs = (lang: Lang, s: number) => (s < 1 ? `${num(lang, s * 1000)} ms` : `${num(lang, s, s < 10 ? 2 : 1)} s`);

/** The monthly savings of a team, from the recorded per-run savings of lint, test and format: every assumption is an input, every step names its records and repository. */
export function SavingsCalculator({ data, lang }: { data: Savings; lang: Lang }) {
  const t = copy[lang];
  const uid = useId();
  const [raw, setRaw] = useState<Record<FieldId, string>>(() => {
    const start: Team = { ...defaultTeam, usdPerMinute: data.usdPerMinute };
    return Object.fromEntries(fields.map((f) => [f.id, String(start[f.id])])) as Record<FieldId, string>;
  });
  const steps = data.steps.filter((s) => s.options.length);
  const [picked, setPicked] = useState<Record<string, string>>(() => Object.fromEntries(steps.map((s) => [s.id, s.options[0]!.id])));
  const value = (f: FieldId) => {
    const v = Number(raw[f]);
    return Number.isFinite(v) && v >= 0 ? v : 0;
  };
  const team = Object.fromEntries(fields.map((f) => [f.id, value(f.id)])) as Team;
  const chosen = steps.flatMap((s) => {
    const o = s.options.find((x) => x.id === picked[s.id]) ?? s.options[0];
    return o ? [{ step: s, option: o }] : [];
  });
  const p = project(team, chosen.map((c) => c.option.measured), data.wattsPerCpu);
  const saved = (m: Measured) => Math.max(0, m.peer.s - m.ours.s);
  const outputs: [keyof Copy['out'], string][] = [
    ['usd', num(lang, p.usd)],
    ['ciMinutes', num(lang, p.ciMinutes)],
    ['waitHours', num(lang, p.waitHours)],
    ['cpuHours', num(lang, p.cpuHours)],
    ['kwh', num(lang, p.kwh)],
  ];
  return (
    <div className="savings">
      <form className="savings-inputs bubble" onSubmit={(e) => e.preventDefault()} aria-labelledby={`${uid}-inputs`}>
        <h3 id={`${uid}-inputs`} className="savings-title">
          {t.inputs}
        </h3>
        <div className="savings-fields">
          {fields.map((f) => (
            <Field
              key={f.id}
              inline
              label={t.fields[f.id]}
              invalid={!(Number(raw[f.id]) >= 0) || raw[f.id].trim() === ''}
              hint={
                f.id === 'usdPerMinute' ? (
                  <a href={data.priceSource} target="_blank" rel="noopener noreferrer">
                    {t.price}
                  </a>
                ) : undefined
              }
            >
              {(control) => <input {...control} type="number" inputMode="decimal" min={f.min} step={f.step} value={raw[f.id]} onChange={(e) => setRaw((r) => ({ ...r, [f.id]: e.target.value }))} />}
            </Field>
          ))}
        </div>
      </form>
      <section className="savings-results bubble" aria-labelledby={`${uid}-results`}>
        <h3 id={`${uid}-results`} className="savings-title">
          {t.results}
        </h3>
        <dl className="savings-out">
          {outputs.map(([k, v]) => (
            <div key={k} data-key={k}>
              <dt>{t.out[k]}</dt>
              <dd>{chosen.length ? v : '—'}</dd>
            </div>
          ))}
        </dl>
        <p className="savings-note">{t.pipelines(num(lang, p.pipelines), num(lang, p.prRuns))}</p>
      </section>
      <section className="savings-steps bubble" aria-labelledby={`${uid}-steps`}>
        <h3 id={`${uid}-steps`} className="savings-title">
          {t.steps}
        </h3>
        <ul>
          {steps.map((s) => {
            const o = s.options.find((x) => x.id === picked[s.id]) ?? s.options[0];
            return (
              <li key={s.id} className="savings-step">
                <div className="savings-step-head">
                  <strong>{t.step[s.id]}</strong>
                  <span className="savings-pair">
                    {s.tool} vs {s.peer}
                    {o ? ` · ${o.corpus}` : ''}
                  </span>
                  {o?.measured.ratio ? <span className="race-factor">{times(lang, o.measured.ratio)}</span> : null}
                </div>
                {o ? (
                  <>
                    <Field label={`${t.step[s.id]}: ${t.scenario}`} hideLabel chevron>
                      {(control) => (
                        <select {...control} value={o.id} onChange={(e) => setPicked((x) => ({ ...x, [s.id]: e.target.value }))}>
                          {s.options.map((x) => (
                            <option key={x.id} value={x.id}>
                              {x.label}
                            </option>
                          ))}
                        </select>
                      )}
                    </Field>
                    <div className="savings-step-source">
                      <p className="savings-run">{t.perRun(secs(lang, o.measured.peer.s), secs(lang, o.measured.ours.s), secs(lang, saved(o.measured)))}</p>
                      <p className="savings-ids">
                        {o.cpu} ·{' '}
                        {o.measured.source ? (
                          <RunLink source={o.measured.source} lang={lang} />
                        ) : (
                          <>
                            <a href={`${repoUrl}/blob/main/docs/benchmarks/history.jsonl`}>{t.records}</a> <code>{`${o.measured.ours.id} ${o.measured.peer.id}`}</code>
                          </>
                        )}
                      </p>
                    </div>
                  </>
                ) : null}
              </li>
            );
          })}
        </ul>
      </section>
      <p className="savings-note savings-assumptions">{t.assumptions}</p>
    </div>
  );
}
