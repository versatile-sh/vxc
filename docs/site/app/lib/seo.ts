import type { MetaDescriptor } from 'react-router';
import { member, type Tongue } from '../../src/family';
import { article, breadcrumbs, headTags, languagesOf, software } from '../../src/find';
import { hreflang, prefix, translationsListed, type Lang } from './i18n';
import { repoUrl } from './shared';

const { id, name, url: origin } = member('vxc');
const locales = { en: 'en_US', 'pt-br': 'pt_BR' } as const satisfies Record<Lang, string>;
const tongues = { en: 'en', 'pt-br': 'pt' } as const satisfies Record<Lang, Tongue>;
const pictureOf = (lang: Lang) => `${origin}/og/${lang}.png`;

/** The canonical address of a page in a language. */
export const addressOf = (lang: Lang, path = '') => new URL(`${prefix(lang)}${path}`, origin).href;

/** The address of a page in every language that search engines may list, and none while that is English alone. */
export const languagesAt = (path: string) => (translationsListed ? languagesOf((tongue) => addressOf(tongue === 'en' ? 'en' : 'pt-br', path)) : {});

type Crumb = { name: string; path: string };

type PageSeo = {
  lang: Lang;
  path: string;
  title: string;
  description: string;
  crumbs?: Crumb[];
  doc?: { headline: string; updated: string };
  extra?: readonly object[];
};

/** The head of a page. */
export function seo({ lang, path, title, description, crumbs = [], doc, extra = [] }: PageSeo): MetaDescriptor[] {
  const url = addressOf(lang, path);
  const image = pictureOf(lang);
  const text = doc && article({ id, headline: doc.headline, description, url, language: hreflang[lang], updated: doc.updated, image });
  const steps = [{ name, path: '' }, ...crumbs].map((step) => ({ name: step.name, url: addressOf(lang, step.path) }));
  return headTags({
    id,
    title,
    description,
    url,
    locale: locales[lang],
    image,
    imageAlt: 'vxc: high-performance Go tools, by versatile.sh',
    languages: languagesAt(path),
    hidden: lang !== 'en' && !translationsListed,
    ...(doc ? { markdown: `${url}.md`, article: { updated: doc.updated } } : {}),
    graph: [...extra, ...(text ? [text] : []), ...(crumbs.length ? [breadcrumbs(steps)] : [])],
  });
}

/** The product as structured data, with the names of its two tools and its page in the Go package index. */
export function softwareApplication(lang: Lang) {
  const product = software({ id, tongue: tongues[lang], repo: repoUrl, systems: 'Linux, macOS', language: 'Go', image: pictureOf(lang) });
  return { ...product, alternateName: ['vxlint', 'vxfmt'], sameAs: [...product.sameAs, 'https://pkg.go.dev/vxc.versatile.sh/cmd/vxc'] };
}
