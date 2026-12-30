import { defineI18n } from 'fumadocs-core/i18n';

export const i18n = defineI18n({
  defaultLanguage: 'en',
  languages: ['en', 'pt-br'],
  hideLocale: 'default-locale',
});

export type Lang = (typeof i18n.languages)[number];

export const hreflang: Record<Lang, string> = { en: 'en', 'pt-br': 'pt-BR' };

/** Whether search engines may list the translated pages (issue 789). The robots tag, hreflang and the sitemap follow it. */
export const translationsListed: boolean = false;

export function langOf(param: string | undefined): Lang {
  return param === 'pt-br' ? 'pt-br' : 'en';
}

export function prefix(lang: Lang): string {
  return lang === i18n.defaultLanguage ? '' : `/${lang}`;
}
