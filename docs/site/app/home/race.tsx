import { useRef, useState } from 'react';
import { Clay, Count, playAgain, RoundButton, Swap, vars, type ClayPiece } from '@/kit';
import { clay } from '@/kit/clay-pieces';
import { Segmented } from '@/kit/segmented';
import type { HeroTab } from '@/lib/hero-card';
import type { HomeCopy } from '@/lib/home-copy';
import { prefix, type Lang } from '@/lib/i18n';
import { fill, num, repoUrl, times } from '@/lib/shared';
import { wearsHat } from './wears-hat';

/** Seconds as a person says them: 127 ms, 29.2 s, 9 min 34 s. */
export function spoken(lang: Lang, s: number): string {
  if (s < 1) return `${num(lang, s * 1000)} ms`;
  if (s < 60) return `${num(lang, s, 1)} s`;
  const whole = Math.round(s);
  return `${Math.floor(whole / 60)} min ${whole % 60} s`;
}

const MARKS: Record<string, ClayPiece> = { vxlint: clay.magnifierTiny, vxfmt: clay.rollingPinTiny, vxtest: clay.kettlebellTiny };

function Taken({ race, lang, words }: { race: HeroTab; lang: Lang; words: HomeCopy['race'] }) {
  const { setup, summary } = race;
  const record = setup.data ? `${repoUrl}/blob/main/${setup.data}` : setup.url;
  const taken = [setup.vcpus ? `${setup.vcpus} vCPU` : setup.machine?.split(',')[0], setup.runs ? `${setup.runs} ${words.taken.runs[setup.runs === 1 ? 0 : 1]}` : null, setup.date].filter(Boolean).join(', ');
  return (
    <p>
      {summary.repos > 1 ? fill(words.median, { n: String(summary.repos), median: times(lang, summary.median), lo: times(lang, summary.lo), hi: times(lang, summary.hi) }) : null}
      {race.tool === 'vxtest' ? words.preview : null} {taken}.{' '}
      {record ? (
        <>
          <a href={record}>{words.taken.record}</a>{' · '}
        </>
      ) : null}
      <a href={`${prefix(lang)}/docs/learn/benchmark-methodology`}>{words.how}</a>
    </p>
  );
}

/** Two tools on the same job, told with clay: each bar grows at the pace that was measured, and the platypus waits for the slower one. */
export function Race({ races, lang, words }: { races: HeroTab[]; lang: Lang; words: HomeCopy['race'] }) {
  const [id, setId] = useState(races[0]?.id ?? '');
  const scene = useRef<HTMLDivElement>(null);
  const race = races.find((one) => one.id === id) ?? races[0];
  if (!race) return null;
  const ours = race.bars.find((bar) => bar.ours);
  const again = () => playAgain(scene.current);
  const pick = (next: string) => {
    setId(next);
    requestAnimationFrame(again);
  };
  return (
    <section className="vxc-race" aria-labelledby="speed">
      <h2 id="speed" className="k-hidden">
        {words.title}
      </h2>
      <div className="vxc-pick">
          <Segmented
            label={words.pick}
            value={race.id}
            onChange={pick}
            choices={races.map((one) => ({
              value: one.id,
              label: (
                <>
                  {MARKS[one.tool] ? <Clay piece={MARKS[one.tool]!} size="1.5rem" lies first /> : null}
                  {words.jobs[one.tool] ?? one.tool}
                </>
              ),
            }))}
          />
          <RoundButton icon="arrows-clockwise" label={words.again} onClick={again} />
        </div>
      <div className="k-stage vxc-track" ref={scene} style={vars({ '--share': ours?.real ?? 0, '--letters': Math.max(...races.map((one) => times(lang, one.ratio).length)) })}>
        <span className="vxc-runner" aria-hidden="true" ref={wearsHat}>
          <span className="k-clay vxc-rides" data-lies>
            <span>
              <Clay piece={clay.platypus} shown="8.5rem" first lies />
            </span>
          </span>
          <span className="k-clay vxc-waits" data-lies>
            <span>
              <Clay piece={clay.platypusWaits} shown="8.5rem" first lies />
            </span>
          </span>
        </span>
        <div className="vxc-ratio">
          <b>
            <Count>{times(lang, race.ratio)}</Count>
          </b>
          <div>
            {words.faster}
            <Swap value={race.id} of={races.map((one) => ({ value: one.id, show: <small>{fill(words.on, { repo: one.subject.split('/')[0] ?? '', when: words.when[one.scenario] ?? '' })}</small> }))} />
          </div>
        </div>
        <dl className="vxc-lanes">
          {race.bars.map((bar) => (
            <div key={bar.ours ? 'ours' : 'peer'} data-ours={bar.ours || undefined} style={vars({ '--share': bar.real })}>
              <dt>{bar.tool}</dt>
              <dd>
                <span className="k-groove" aria-hidden="true">
                  <span className="k-roll" data-tone={bar.ours ? 'pigment' : undefined} data-short={bar.real < 0.09 || undefined} />
                </span>
                <Count>{spoken(lang, bar.seconds)}</Count>
              </dd>
            </div>
          ))}
        </dl>
        <span className="vxc-dial" aria-hidden="true">
          <Clay piece={clay.dial} size="100%" shown="4.25rem" first />
          <i />
        </span>
      </div>
      <Swap className="vxc-taken" value={race.id} of={races.map((one) => ({ value: one.id, show: <Taken race={one} lang={lang} words={words} /> }))} />
    </section>
  );
}
