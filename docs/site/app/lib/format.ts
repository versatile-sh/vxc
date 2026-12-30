import type { Lang } from './i18n';

/** The locale numbers are written in for a language of the site. */
export const localeOf = (lang: Lang) => (lang === 'en' ? 'en-US' : 'pt-BR');

/** A number with at most `digits` decimals, so a round value shows none. */
export const upTo = (lang: Lang, value: number, digits: number) => new Intl.NumberFormat(localeOf(lang), { maximumFractionDigits: digits }).format(value);

/** A number with exactly `digits` decimals. */
export const fixed = (lang: Lang, value: number, digits: number) => new Intl.NumberFormat(localeOf(lang), { minimumFractionDigits: digits, maximumFractionDigits: digits }).format(value);

/** A duration in milliseconds under a second and in seconds from there. */
export const duration = (lang: Lang, s: number) => (s < 1 ? `${upTo(lang, s * 1000, 0)} ms` : `${upTo(lang, s, s < 10 ? 2 : 1)} s`);
