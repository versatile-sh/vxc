import { useId, useState, useSyncExternalStore, type CSSProperties } from 'react';
import { Coins, Cpu, Hourglass, ListChecks, Timer, Users, Workflow, Zap, type LucideIcon } from 'lucide-react';
import { createCountUp, type CountUp } from '@/lib/count-up';
import { prefix, type Lang } from '@/lib/i18n';
import { defaultTeam, type Measured, type Projection, type Savings, type SavingStep } from '@/lib/race-model';
import { savingsCopy, type GroupId, type TileId } from '@/lib/savings-copy';
import { FIELD_SPECS, hasCpu, heroReserve, num, parseField, secs, stat, teamOf, usd, usdRate, usdYear, viewOf, type FieldId, type RawTeam } from '@/lib/savings-view';
import { repoUrl } from '@/lib/shared';
import { badge } from '@/lib/skin';
import { previewTools } from '../../src/visibility';
import { RunLink, times } from './hero-race';
import { DEFAULT_RUNNER, RUNNERS, RUNNER_SOURCE } from '@/lib/runner-prices';
import { Segmented } from './segmented';
import { Select } from './select';
import { SliderField } from './slider-field';
import { Tooltip } from './tooltip';

const GROUPS: { id: GroupId; Icon: LucideIcon; fields: FieldId[] }[] = [
  { id: 'team', Icon: Users, fields: ['engineers', 'prsPerDay'] },
  { id: 'pipeline', Icon: Workflow, fields: ['runsPerPr', 'deploysPerDay'] },
  { id: 'cost', Icon: Coins, fields: ['days', 'usdPerMinute'] },
];

const TILES: { id: TileId; Icon: LucideIcon; of: (p: Projection) => number }[] = [
  { id: 'ciMinutes', Icon: Timer, of: (p) => p.ciMinutes },
  { id: 'waitHours', Icon: Hourglass, of: (p) => p.waitHours },
  { id: 'cpuHours', Icon: Cpu, of: (p) => p.cpuHours },
  { id: 'kwh', Icon: Zap, of: (p) => p.kwh },
];

const startTeam = (data: Savings): RawTeam => {
  const start = { ...defaultTeam, usdPerMinute: data.usdPerMinute };
  return Object.fromEntries(Object.entries(start).map(([id, value]) => [id, String(value)])) as RawTeam;
};

const firstPicks = (steps: SavingStep[]): Record<string, string> => Object.fromEntries(steps.map((s) => [s.id, s.options[0]!.id]));

const measuredOf = (steps: SavingStep[], picked: Record<string, string>): Measured[] =>
  steps.flatMap((s) => {
    const option = s.options.find((x) => x.id === picked[s.id]) ?? s.options[0];
    return option ? [option.measured] : [];
  });

function HeroNumber({ count, lang, ready }: { count: CountUp; lang: Lang; ready: boolean }) {
  const shown = useSyncExternalStore(count.subscribe, count.get, count.get);
  return (
    <span className="savings-hero-num" aria-hidden="true">
      {ready ? usd(lang, shown) : '—'}
    </span>
  );
}

/** The monthly savings of a team, from the recorded per-run savings of lint, test and format: every assumption is an input (a slider and a stepper that are one value), the result is the dollars of runner time saved with their year, a before and after bar of runner minutes and four stat tiles, and every step names its records and repository. */
export function SavingsCalculator({ data, lang }: { data: Savings; lang: Lang }) {
  const t = savingsCopy[lang];
  const uid = useId();
  const steps = data.steps.filter((s) => s.options.length);
  const usdOf = (team: RawTeam, picks: Record<string, string>) => viewOf(teamOf(team), measuredOf(steps, picks), data.wattsPerCpu).projection.usd;
  const [raw, setRaw] = useState<RawTeam>(() => startTeam(data));
  const [picked, setPicked] = useState<Record<string, string>>(() => firstPicks(steps));
  const [pricing, setPricing] = useState<'github' | 'custom'>('github');
  const [runner, setRunner] = useState(DEFAULT_RUNNER);
  const [count] = useState(() => createCountUp(usdOf(startTeam(data), firstPicks(steps))));
  const commit = (team: RawTeam, picks: Record<string, string>) => {
    setRaw(team);
    setPicked(picks);
    count.to(usdOf(team, picks));
  };
  const pickRunner = (id: string) => {
    setRunner(id);
    const found = RUNNERS.find((r) => r.id === id);
    if (found) commit({ ...raw, usdPerMinute: String(found.usd) }, picked);
  };
  const chosen = measuredOf(steps, picked);
  const ready = chosen.length > 0;
  const view = viewOf(teamOf(raw), chosen, data.wattsPerCpu);
  const p = view.projection;
  const heroText = ready ? usd(lang, p.usd) : '—';
  const yearText = ready ? t.year(usdYear(lang, view.yearUsd)) : '—';
  const reserve = Math.max(6, heroReserve(lang, steps, data.wattsPerCpu));
  const bars = [
    { side: 'before', label: t.bars.before, minutes: view.beforeMinutes, share: view.beforeShare },
    { side: 'after', label: t.bars.after, minutes: view.afterMinutes, share: view.afterShare },
  ] as const;
  return (
    <div className="savings">
      <div className="savings-layout">
        <form className="savings-inputs bubble" onSubmit={(e) => e.preventDefault()} aria-labelledby={`${uid}-inputs`}>
          <h3 id={`${uid}-inputs`} className="savings-title">
            {t.inputs}
          </h3>
          <div className="savings-groups">
            {GROUPS.map(({ id, Icon, fields }) => (
              <fieldset key={id} className="savings-group">
                <legend className="savings-legend">
                  <Icon aria-hidden="true" />
                  {t.groups[id]}
                </legend>
                <div className="savings-fields">
                  {id === 'cost' ? (
                    <div className="savings-pricing">
                      <Segmented
                        label={t.pricing.label}
                        value={pricing}
                        options={['github', 'custom'] as const}
                        names={t.pricing.names}
                        onChange={(next) => {
                          setPricing(next);
                          if (next === 'github') pickRunner(runner);
                        }}
                      />
                      {pricing === 'github' ? (
                        <Select label={t.pricing.runner} hideLabel value={runner} options={RUNNERS.map((r) => ({ value: r.id, short: r.short, label: r.name, detail: `${usdRate(lang, r.usd)}/min` }))} onChange={pickRunner} />
                      ) : null}
                    </div>
                  ) : null}
                  {fields
                    .filter((field) => !(field === 'usdPerMinute' && pricing === 'github'))
                    .map((field) => (
                    <SliderField
                      key={field}
                      label={t.fields[field]}
                      text={raw[field]}
                      spec={FIELD_SPECS[field]}
                      invalid={parseField(raw[field]) === null}
                      hint={t.invalid}
                      decrease={t.decrease(t.fields[field])}
                      increase={t.increase(t.fields[field])}
                      valueText={field === 'usdPerMinute' ? (value) => usdRate(lang, value) : undefined}
                      onChange={(text) => commit({ ...raw, [field]: text }, picked)}
                    />
                  ))}
                </div>
                {id === 'cost' ? (
                  <p className="savings-source">
                    <a href={RUNNER_SOURCE.url} target="_blank" rel="noopener noreferrer">
                      {t.price}
                    </a>
                  </p>
                ) : null}
              </fieldset>
            ))}
          </div>
        </form>

        <section className="savings-result bubble" aria-labelledby={`${uid}-results`}>
          <h3 id={`${uid}-results`} className="savings-title">
            {t.results}
          </h3>
          <div className="savings-hero" style={{ '--hero-ch': reserve } as CSSProperties} aria-live="polite" aria-atomic="true">
            <span className="sr-only">{`${heroText} ${t.heroUnit}. ${yearText}`}</span>
            <HeroNumber count={count} lang={lang} ready={ready} />
            <span className="savings-hero-unit" aria-hidden="true">
              {t.heroUnit}
            </span>
            <span className="savings-year" aria-hidden="true">
              {yearText}
            </span>
          </div>
          <figure className="savings-bars" aria-labelledby={`${uid}-bars`}>
            <figcaption id={`${uid}-bars`} className="savings-bars-title">
              {t.bars.title}
            </figcaption>
            {bars.map((bar) => (
              <div key={bar.side} className="savings-bar" data-side={bar.side}>
                <span className="savings-bar-label">{bar.label}</span>
                <span className="savings-bar-value">{ready ? `${stat(lang, bar.minutes)} ${t.bars.unit}` : '—'}</span>
                <span className="savings-bar-rail round" aria-hidden="true">
                  <span className="savings-bar-fill" style={{ '--share': bar.share } as CSSProperties} />
                </span>
              </div>
            ))}
          </figure>
          <ul className="savings-tiles">
            {TILES.map(({ id, Icon, of }) => (
              <li key={id}>
                <Tooltip text={id === 'kwh' ? t.tips.kwh(num(lang, data.wattsPerCpu, 2)) : t.tips[id]}>
                  {(describedBy) => (
                    <div className="savings-tile bubble" data-key={id} tabIndex={0} role="group" aria-labelledby={`${uid}-${id}-value ${uid}-${id}-label`} aria-describedby={describedBy}>
                      <Icon aria-hidden="true" />
                      <span id={`${uid}-${id}-value`} className="savings-tile-value">
                        {ready ? stat(lang, of(p)) : '—'}
                      </span>
                      <span id={`${uid}-${id}-label`} className="savings-tile-label">
                        {t.out[id]}
                      </span>
                    </div>
                  )}
                </Tooltip>
              </li>
            ))}
          </ul>
          <p className="savings-note">{t.pipelines(num(lang, p.pipelines), num(lang, p.prRuns))}</p>
          <details className="acc-out savings-assumptions">
            <summary>{t.assumptionsTitle}</summary>
            <p>{t.assumptions}</p>
            <a href={`${prefix(lang)}/docs/learn/benchmark-methodology`}>{t.method}</a>
          </details>
        </section>

        <section className="savings-steps bubble" aria-labelledby={`${uid}-steps`}>
          <h3 id={`${uid}-steps`} className="savings-title">
            <ListChecks aria-hidden="true" />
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
                      {s.tool} vs {o?.measured.peer.tool ?? s.peer}
                      {o ? ` · ${o.corpus}` : ''}
                    </span>
                    {previewTools.includes(s.tool) ? <span className={badge('planned')}>{t.preview}</span> : null}
                    {o?.measured.ratio ? <span className="race-factor">{times(lang, o.measured.ratio)}</span> : null}
                  </div>
                  {o ? (
                    <>
                      <Select label={`${t.step[s.id]}: ${t.scenario}`} hideLabel value={o.id} options={s.options.map((x) => ({ value: x.id, short: x.label }))} onChange={(next) => commit(raw, { ...picked, [s.id]: next })} />
                      <div className="savings-step-source">
                        <p className="savings-run">{t.perRun(secs(lang, o.measured.peer.s), secs(lang, o.measured.ours.s), secs(lang, Math.max(0, o.measured.peer.s - o.measured.ours.s)))}</p>
                        <p className="savings-ids">
                          {o.cpu} · {t.runs(o.measured.ours.runs ?? 0)} ·{' '}
                          {o.measured.source ? (
                            <RunLink source={o.measured.source} lang={lang} />
                          ) : (
                            <>
                              <a href={`${repoUrl}/blob/main/docs/benchmarks/history.jsonl`}>{t.records}</a> <code>{`${o.measured.ours.id} ${o.measured.peer.id}`}</code>
                            </>
                          )}
                        </p>
                        {hasCpu(o.measured) ? null : <p className="savings-foot">{t.noCpu}</p>}
                        {previewTools.includes(s.tool) ? <p className="savings-foot">{t.previewNote}</p> : null}
                      </div>
                    </>
                  ) : null}
                </li>
              );
            })}
          </ul>
        </section>
      </div>
    </div>
  );
}
