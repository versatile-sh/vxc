import { useState } from 'react';
import { Badge, Count, Fold, KitLink, Part, Swap, vars } from '@/kit';
import { clay } from '@/kit/clay-pieces';
import { Select } from '@/kit/form';
import { Tip } from '@/kit/popups';
import { Segmented } from '@/kit/segmented';
import type { HomeCopy } from '@/lib/home-copy';
import { prefix, type Lang } from '@/lib/i18n';
import { defaultTeam, type Measured, type Projection, type Savings, type SavingStep } from '@/lib/race-model';
import { DEFAULT_RUNNER, RUNNERS, RUNNER_SOURCE } from '@/lib/runner-prices';
import { savingsCopy, type TileId } from '@/lib/savings-copy';
import { FIELD_SPECS, hasCpu, secs, stat, teamOf, usd, usdRate, usdYear, viewOf, type FieldId, type RawTeam } from '@/lib/savings-view';
import { fill, num, repoUrl, times } from '@/lib/shared';
import { previewTools } from '../../src/visibility';
import { Field } from './field';

const PILES = 5;
const HIGH = 10;
const UNITS = [1, 5, 10, 50, 100, 500, 1000, 5000, 10_000, 50_000];
const TILES: { id: TileId; of: (sum: Projection) => number }[] = [
  { id: 'ciMinutes', of: (sum) => sum.ciMinutes },
  { id: 'waitHours', of: (sum) => sum.waitHours },
  { id: 'cpuHours', of: (sum) => sum.cpuHours },
  { id: 'kwh', of: (sum) => sum.kwh },
];

/** How many dollars one coin stands for, so that the piles never grow out of their place. */
const unitOf = (dollars: number) => UNITS.find((unit) => dollars / unit <= PILES * HIGH) ?? UNITS.at(-1)!;

const startTeam = (data: Savings) => Object.fromEntries(Object.entries({ ...defaultTeam, usdPerMinute: data.usdPerMinute }).map(([id, value]) => [id, String(value)])) as RawTeam;

const chosenOf = (step: SavingStep, picked: Record<string, string>) => step.options.find(({ id }) => id === picked[step.id]) ?? step.options[0];

function Piles({ coins }: { coins: number }) {
  return (
    <span className="vxc-piles" aria-hidden="true">
      {Array.from({ length: PILES }, (_, pile) => (
        <span key={pile} className="vxc-pile">
          {Array.from({ length: Math.max(0, Math.min(HIGH, coins - pile * HIGH)) }, (_, at) => (
            <img key={at} src={clay.coin.src} width={clay.coin.width} height={clay.coin.height} alt="" loading="lazy" decoding="async" style={vars({ '--at': at })} />
          ))}
        </span>
      ))}
    </span>
  );
}

/** What a team waits and pays in a month, from the recorded seconds of each step: every assumption is an input, and every step names its record. */
export function MonthOfWaiting({ data, lang, words }: { data: Savings; lang: Lang; words: HomeCopy['savings'] }) {
  const t = savingsCopy[lang];
  const steps = data.steps.filter(({ options }) => options.length);
  const [raw, setRaw] = useState(() => startTeam(data));
  const [picked, setPicked] = useState<Record<string, string>>({});
  const [pricing, setPricing] = useState<'github' | 'custom'>('github');
  const [runner, setRunner] = useState(DEFAULT_RUNNER);
  const chosen = steps.flatMap((step): Measured[] => {
    const one = chosenOf(step, picked);
    return one ? [one.measured] : [];
  });
  const view = viewOf(teamOf(raw), chosen, data.wattsPerCpu);
  const { projection: sum } = view;
  const unit = unitOf(sum.usd);
  const set = (id: FieldId, text: string) => setRaw((now) => ({ ...now, [id]: text }));
  const hire = (id: string) => {
    const found = RUNNERS.find((one) => one.id === id);
    setRunner(id);
    if (found) set('usdPerMinute', String(found.usd));
  };
  const field = (id: FieldId) => (
    <Field
      key={id}
      label={t.fields[id]}
      text={raw[id]}
      spec={FIELD_SPECS[id]}
      hint={t.invalid}
      less={t.decrease(t.fields[id])}
      more={t.increase(t.fields[id])}
      say={id === 'usdPerMinute' ? (value) => usdRate(lang, value) : undefined}
      onChange={(text) => set(id, text)}
    />
  );
  const lanes = [
    { side: 'before', label: t.bars.before, minutes: view.beforeMinutes, share: view.beforeShare },
    { side: 'after', label: t.bars.after, minutes: view.afterMinutes, share: view.afterShare },
  ];
  return (
    <Part id="savings" title={words.title} say={words.say}>
      <div className="k-stage vxc-month">
        <form className="k-card vxc-team" aria-label={t.inputs} onSubmit={(event) => event.preventDefault()}>
          {(['engineers', 'prsPerDay', 'runsPerPr', 'deploysPerDay', 'days'] as const).map(field)}
          <div className="vxc-price">
            <Segmented
              label={t.pricing.label}
              value={pricing}
              fill
              onChange={(next) => {
                setPricing(next);
                if (next === 'github') hire(runner);
              }}
              choices={(['github', 'custom'] as const).map((value) => ({ value, label: t.pricing.names[value] }))}
            />
            <Swap
              value={pricing}
              of={[
                {
                  value: 'github',
                  show: (
                    <>
                      <Select label={t.pricing.runner} value={runner} onChange={hire} items={RUNNERS.map(({ id, name, usd: price }) => ({ value: id, label: `${name}, ${usdRate(lang, price)}/min` }))} />
                      <a href={RUNNER_SOURCE.url} target="_blank" rel="noopener noreferrer">
                        {t.price}
                      </a>
                    </>
                  ),
                },
                { value: 'custom', show: field('usdPerMinute') },
              ]}
            />
          </div>
        </form>

        <section className="vxc-sum" aria-label={t.results}>
          <p className="vxc-saved" aria-live="polite">
            <b>
              <Count>{usd(lang, sum.usd)}</Count>
            </b>
            <span>
              {t.heroUnit} <small>{t.year(usdYear(lang, view.yearUsd))}</small>
            </span>
          </p>
          <div className="vxc-coins">
            <Piles coins={Math.max(1, Math.round(sum.usd / unit))} />
            <small>{fill(words.coin, { sum: usd(lang, unit) })}</small>
          </div>
          <dl className="vxc-minutes" aria-label={t.bars.title}>
            {lanes.map(({ side, label, minutes, share }) => (
              <div key={side} style={vars({ '--share': share })}>
                <dt>{label}</dt>
                <dd>
                  <span className="k-groove" aria-hidden="true">
                    <span className="k-roll" data-tone={side === 'after' ? 'pigment' : undefined} />
                  </span>
                  <span>
                    <Count>{stat(lang, minutes)}</Count> {t.bars.unit}
                  </span>
                </dd>
              </div>
            ))}
          </dl>
          <ul className="vxc-tiles">
            {TILES.map(({ id, of }) => (
              <li key={id}>
                <Tip words={id === 'kwh' ? t.tips.kwh(num(lang, data.wattsPerCpu, 2)) : t.tips[id]}>
                  <span className="k-slab" tabIndex={0} role="group">
                    <b>
                      <Count>{stat(lang, of(sum))}</Count>
                    </b>
                    <span>{t.out[id]}</span>
                  </span>
                </Tip>
              </li>
            ))}
          </ul>
          <p className="vxc-pipelines">{t.pipelines(num(lang, sum.pipelines), num(lang, sum.prRuns))}</p>
        </section>

        <ul className="vxc-steps" aria-label={t.steps}>
          {steps.map((step) => {
            const one = chosenOf(step, picked);
            if (!one) return null;
            const { measured } = one;
            const early = previewTools.includes(step.tool);
            return (
              <li key={step.id} className="k-card">
                <p className="vxc-step-name">
                  <b>{t.step[step.id]}</b>
                  <span>
                    {step.tool} vs {measured.peer.tool}, {one.corpus}
                  </span>
                  {early ? <Badge tone="wait">{t.preview}</Badge> : null}
                </p>
                <p className="vxc-step-ratio">{measured.ratio ? <Count>{times(lang, measured.ratio)}</Count> : null}</p>
                <Select label={t.scenario} value={one.id} onChange={(next) => setPicked((now) => ({ ...now, [step.id]: next }))} items={step.options.map(({ id, label }) => ({ value: id, label }))} />
                <p className="vxc-step-run">
                  {t.perRun(secs(lang, measured.peer.s), secs(lang, measured.ours.s), secs(lang, Math.max(0, measured.peer.s - measured.ours.s)))}
                  <small>
                    {one.cpu} · {t.runs(measured.ours.runs ?? 0)} · <a href={`${repoUrl}/blob/main/${measured.source?.data ?? 'docs/benchmarks/history.jsonl'}`}>{t.records}</a>{' '}
                    <code>{measured.source?.run ?? `${measured.ours.id} ${measured.peer.id}`}</code>
                    {hasCpu(measured) ? null : ` ${t.noCpu}`}
                    {early ? ` ${t.previewNote}` : null}
                  </small>
                </p>
              </li>
            );
          })}
        </ul>
      </div>
      <Fold title={t.assumptionsTitle}>
        <p>
          {t.assumptions} {steps.some(({ id }) => id === 'lint') ? null : words.again}
        </p>
        <p>
          <KitLink href={`${prefix(lang)}/docs/learn/benchmark-methodology`}>{t.method}</KitLink>
        </p>
      </Fold>
    </Part>
  );
}
