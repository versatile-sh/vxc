import type { MetaDescriptor } from 'react-router';
import { hreflang, i18n, prefix, type Lang } from './i18n';
import { docsRoute, org, repoUrl, siteUrl } from './shared';
import { ui } from './ui';

type Crumb = { name: string; path: string };

type PageSeo = {
  lang: Lang;
  path: string;
  title: string;
  description: string;
  crumbs?: Crumb[];
  extra?: Record<string, unknown>[];
};

export const organization = {
  '@type': 'Organization',
  '@id': `${org.url}/#organization`,
  name: org.name,
  url: org.url,
  email: org.email,
  sameAs: [org.github, org.discord, org.x, org.bluesky],
};

/** The site name search engines show for this subdomain; it belongs on the home page only. */
export const website = {
  '@type': 'WebSite',
  '@id': `${siteUrl}/#website`,
  name: 'vxc',
  alternateName: ['vxc by Versatile', 'Versatile vxc', 'vxc.versatile.sh'],
  url: siteUrl,
  publisher: { '@id': organization['@id'] },
};

export function seo({ lang, path, title, description, crumbs, extra = [] }: PageSeo): MetaDescriptor[] {
  const url = `${siteUrl}${prefix(lang)}${path}`;
  const image = `${siteUrl}/og/${lang}.png`;
  const graph: Record<string, unknown>[] = [organization, ...extra];
  if (path.startsWith(`${docsRoute}/`)) {
    graph.push({
      '@type': 'TechArticle',
      headline: title,
      description,
      url,
      inLanguage: hreflang[lang],
      publisher: { '@id': organization['@id'] },
    });
  }
  if (crumbs?.length) {
    graph.push({
      '@type': 'BreadcrumbList',
      itemListElement: crumbs.map((c, i) => ({ '@type': 'ListItem', position: i + 1, name: c.name, item: `${siteUrl}${prefix(lang)}${c.path}` })),
    });
  }
  return [
    { title },
    { name: 'description', content: description },
    { tagName: 'link', rel: 'canonical', href: url },
    ...i18n.languages.map((l) => ({ tagName: 'link', rel: 'alternate', hrefLang: hreflang[l], href: `${siteUrl}${prefix(l)}${path}` })),
    { tagName: 'link', rel: 'alternate', hrefLang: 'x-default', href: `${siteUrl}${path}` },
    { property: 'og:type', content: path === '' ? 'website' : 'article' },
    { property: 'og:site_name', content: 'vxc' },
    { property: 'og:title', content: title },
    { property: 'og:description', content: description },
    { property: 'og:url', content: url },
    { property: 'og:locale', content: lang === 'en' ? 'en_US' : 'pt_BR' },
    { property: 'og:image', content: image },
    { property: 'og:image:width', content: '1200' },
    { property: 'og:image:height', content: '630' },
    { property: 'og:image:alt', content: 'vxc: high-performance Go tools, by versatile.sh' },
    { name: 'twitter:card', content: 'summary_large_image' },
    { name: 'twitter:title', content: title },
    { name: 'twitter:description', content: description },
    { name: 'twitter:image', content: image },
    { 'script:ld+json': { '@context': 'https://schema.org', '@graph': graph } },
  ];
}

export function softwareApplication(lang: Lang) {
  return {
    '@type': 'SoftwareApplication',
    '@id': `${siteUrl}/#software`,
    name: 'vxc',
    alternateName: ['vxlint', 'vxfmt'],
    description: ui[lang].meta.description,
    applicationCategory: 'DeveloperApplication',
    operatingSystem: 'Linux, macOS',
    url: `${siteUrl}${prefix(lang)}`,
    sameAs: [repoUrl, 'https://pkg.go.dev/vxc.versatile.sh/cmd/vxc'],
    license: 'https://opensource.org/licenses/MIT',
    programmingLanguage: 'Go',
    author: { '@id': organization['@id'] },
    offers: { '@type': 'Offer', price: '0', priceCurrency: 'USD' },
  };
}
