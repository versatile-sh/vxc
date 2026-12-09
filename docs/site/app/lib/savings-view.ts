import type { Lang } from './i18n';
import { project, type Measured, type Projection, type SavingStep, type Team } from './race-model';

export type FieldId = keyof Team;

/** The range a slider draws for one input, and the step of the slider and of the plus and minus buttons. Typed values may leave the range; only the slider clamps. */
export type FieldSpec = { min: number; max: number; step: number };

export const FIELD_SPECS: Record<FieldId, FieldSpec> = {
  engineers: { min: 1, max: 500, step: 1 },
  prsPerDay: { min: 0, max: 10, step: 0.1 },
  runsPerPr: { min: 0, max: 20, step: 1 },
  deploysPerDay: { min: 0, max: 100, step: 1 },
  days: { min: 1, max: 31, step: 1 },
  usdPerMinute: { min: 0, max: 0.2, step: 0.001 },
};

export type RawTeam = Record<FieldId, string>;

/** The number a text field holds, or null when it is empty, not a number or negative. */
export function parseField(text: string): number | null {
  if (text.trim() === '') return null;
  const value = Number(text);
  return Number.isFinite(value) && value >= 0 ? value : null;
}

/** The team the maths runs on: a field that is invalid counts as 0. */
export function teamOf(raw: RawTeam): Team {
  const value = (id: FieldId) => parseField(raw[id]) ?? 0;
  return { engineers: value('engineers'), prsPerDay: value('prsPerDay'), runsPerPr: value('runsPerPr'), deploysPerDay: value('deploysPerDay'), days: value('days'), usdPerMinute: value('usdPerMinute') };
}

const decimalsOf = (text: string) => text.split('.')[1]?.length ?? 0;

/** The text a plus or minus press leaves in a field: one step from the value, never below the minimum, with no float drift; an invalid text becomes the minimum. */
export function stepText(text: string, spec: FieldSpec, direction: 1 | -1): string {
  const base = parseField(text);
  if (base === null) return String(spec.min);
  const digits = Math.max(decimalsOf(String(spec.step)), decimalsOf(String(base)));
  return String(Number(Math.max(spec.min, base + direction * spec.step).toFixed(digits)));
}

/** Where the slider thumb sits, from 0 to 1: typed values beyond the range park it at an end. */
export function sliderShare(text: string, spec: FieldSpec): number {
  const value = parseField(text);
  if (value === null) return 0;
  return Math.min(1, Math.max(0, (value - spec.min) / (spec.max - spec.min)));
}

/** The value the native range input holds: the number clamped to its range. */
export function sliderValue(text: string, spec: FieldSpec): string {
  return String(Math.min(spec.max, Math.max(spec.min, parseField(text) ?? spec.min)));
}

/** What the calculator draws from one team and the chosen scenarios: the projection, the runner minutes a month before (the peers) and after (vxc), each bar's share of the longer one and the saving over a year. */
export type SavingsView = { projection: Projection; beforeMinutes: number; afterMinutes: number; beforeShare: number; afterShare: number; yearUsd: number };

/** Whether both sides of a record have CPU seconds; a pair missing either counts nothing toward CPU-hours and kWh. */
export const hasCpu = (m: Measured): boolean => m.ours.cpu !== null && m.peer.cpu !== null;

const cpuCounted = (m: Measured): Measured => (hasCpu(m) ? m : { ...m, ours: { ...m.ours, cpu: null }, peer: { ...m.peer, cpu: null } });

/** Costs a month of the team's pipelines: before is every step at its peer's seconds, after every step at the lower of the two, so before minus after is exactly the projection's saved minutes. */
export function viewOf(team: Team, chosen: Measured[], wattsPerCpu: number): SavingsView {
  const projection = project(team, chosen.map(cpuCounted), wattsPerCpu);
  const beforeMinutes = (projection.pipelines * chosen.reduce((sum, m) => sum + m.peer.s, 0)) / 60;
  const afterMinutes = (projection.pipelines * chosen.reduce((sum, m) => sum + Math.min(m.ours.s, m.peer.s), 0)) / 60;
  return { projection, beforeMinutes, afterMinutes, beforeShare: beforeMinutes > 0 ? 1 : 0, afterShare: beforeMinutes > 0 ? afterMinutes / beforeMinutes : 0, yearUsd: projection.usd * 12 };
}

const locale = (lang: Lang) => (lang === 'en' ? 'en-US' : 'pt-BR');

const formats = new Map<string, Intl.NumberFormat>();

function format(lang: Lang, options: Intl.NumberFormatOptions): Intl.NumberFormat {
  const key = `${lang}:${JSON.stringify(options)}`;
  let known = formats.get(key);
  if (!known) {
    known = new Intl.NumberFormat(locale(lang), options);
    formats.set(key, known);
  }
  return known;
}

/** A number with a fixed count of decimals, in the language's separators. */
export const num = (lang: Lang, value: number, digits = 0) => format(lang, { minimumFractionDigits: digits, maximumFractionDigits: digits }).format(value);

/** A figure of a stat tile: one decimal below ten, whole above. */
export const stat = (lang: Lang, value: number) => num(lang, value, value < 10 ? 1 : 0);

/** US dollars, whole, with the symbol of the language. */
export const usd = (lang: Lang, value: number) => format(lang, { style: 'currency', currency: 'USD', maximumFractionDigits: 0 }).format(value);

/** US dollars for the per-year line: whole below a thousand, compact with one decimal from there, such as $10.4K or US$ 10,4 mil. */
export const usdYear = (lang: Lang, value: number) => (value < 1000 ? usd(lang, value) : format(lang, { style: 'currency', currency: 'USD', notation: 'compact', maximumFractionDigits: 1 }).format(value));

/** A price per minute, to the thousandth, for a slider's spoken value. */
export const usdRate = (lang: Lang, value: number) => format(lang, { style: 'currency', currency: 'USD', minimumFractionDigits: 3, maximumFractionDigits: 3 }).format(value);

/** Seconds as the recorded runs print them: milliseconds below one second. */
export const secs = (lang: Lang, s: number) => (s < 1 ? `${num(lang, s * 1000)} ms` : `${num(lang, s, s < 10 ? 2 : 1)} s`);

/** How many characters the hero number can need: the longest US dollar figure the sliders can reach with the most saving scenario of every step, so its slot keeps one width whatever is typed or chosen. */
export function heroReserve(lang: Lang, steps: SavingStep[], wattsPerCpu: number): number {
  const top = Object.fromEntries(Object.entries(FIELD_SPECS).map(([id, spec]) => [id, spec.max])) as Team;
  const saved = (m: Measured) => Math.max(0, m.peer.s - m.ours.s);
  const best = steps.flatMap((step) => {
    const winner = step.options.reduce<SavingStep['options'][number] | null>((top2, option) => (top2 && saved(top2.measured) >= saved(option.measured) ? top2 : option), null);
    return winner ? [winner.measured] : [];
  });
  return usd(lang, viewOf(top, best, wattsPerCpu).projection.usd).length;
}
