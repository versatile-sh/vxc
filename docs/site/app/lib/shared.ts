import type { Lang } from './i18n';

export const appName = 'vxc';
export const docsRoute = '/docs';
export const siteUrl = 'https://vxc.versatile.sh';
export const repoUrl = 'https://github.com/versatile-sh/vxc';
export const repoName = 'versatile-sh/vxc';
export const org = {
  url: 'https://versatile.sh',
  github: 'https://github.com/versatile-sh',
  discord: 'https://discord.gg/h92jrzRK2H',
  x: 'https://x.com/versatile_sh',
  bluesky: 'https://bsky.app/profile/versatile.sh',
};

/** Where a person or a team sponsors vxc. */
export const sponsorUrl = 'https://ko-fi.com/versatile_sh';

/** The oldest Go that installs vxc, which fetches the toolchain it is built with when yours is older; the code a tool checks may target any Go version. */
export const goMin = '1.21';

/** The install command of the vxc entry binary, served through the vanity import path of this site. */
export const installCommand = 'go install vxc.versatile.sh/cmd/vxc@latest';

/** Puts the minimum Go version into a sentence of the copy. */
export const withGo = (text: string) => text.replaceAll('{go}', goMin);

/** Fills each {name} of text from tokens; an unknown name stays as written, so a test can find it. */
export const fill = (text: string, tokens: Record<string, string>) => text.replace(/\{(\w+)\}/g, (all, key: string) => tokens[key] ?? all);

const locale = (lang: Lang) => (lang === 'en' ? 'en-US' : 'pt-BR');

const formats = new Map<string, Intl.NumberFormat>();

/** The number format of a language, made once for each set of options. */
export function format(lang: Lang, options: Intl.NumberFormatOptions): Intl.NumberFormat {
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

/** How many times faster, such as 6.6×: one decimal below a hundred, whole above. */
export const times = (lang: Lang, ratio: number) => `${num(lang, ratio, ratio < 100 ? 1 : 0)}×`;
