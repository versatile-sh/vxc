import { HomeLayout } from 'fumadocs-ui/layouts/home';
import type { ReactNode } from 'react';
import { ExternalLink } from 'lucide-react';
import { useParams } from 'react-router';
import { Link } from '@/components/site-link';
import type { Route } from './+types/resources';
import { Band } from '@/components/band';
import { PageHead, PageShell } from '@/components/page-shell';
import { SiteFooter } from '@/components/site-footer';
import { SiteHeader } from '@/components/site-header';
import { corpora } from '@/lib/corpora';
import { langOf, prefix, type Lang } from '@/lib/i18n';
import { baseOptions } from '@/lib/layout.shared';
import { seo } from '@/lib/seo';
import { ui } from '@/lib/ui';

export function meta({ params }: Route.MetaArgs) {
  const lang: Lang = langOf(params.lang);
  const t = ui[lang].resources;
  return seo({ lang, path: '/resources', title: `${t.title} · vxc`, description: t.description, crumbs: [{ name: t.title, path: '/resources' }] });
}

function Anchor({ href, lang, children }: { href: string; lang: Lang; children: ReactNode }) {
  const t = ui[lang].resources;
  if (href.startsWith('http')) {
    return (
      <a href={href} target="_blank" rel="noopener noreferrer">
        {children}
        <ExternalLink aria-hidden="true" className="resource-out" />
        <span className="sr-only"> ({t.external})</span>
      </a>
    );
  }
  return <Link to={`${prefix(lang)}${href}`}>{children}</Link>;
}

export default function Resources() {
  const lang = langOf(useParams().lang);
  const t = ui[lang].resources;
  return (
    <HomeLayout {...baseOptions(lang)} slots={{ header: SiteHeader, container: PageShell }} className="landing">
      <main id="main">
        <PageHead lines={t.lines} lead={t.lead} />
        <Band id="links" labelledBy="links-title">
          <h2 id="links-title" className="sr-only">
            {t.title}
          </h2>
          <ul className="cells resource-cells">
            {t.groups.map((group) => (
              <li key={group.title} className="cell resource-cell">
                <h3>{group.title}</h3>
                <ul className="resource-list">
                  {group.items.map((item) => (
                    <li key={item.href}>
                      <Anchor href={item.href} lang={lang}>
                        {item.name}
                      </Anchor>
                      <span>{item.what}</span>
                    </li>
                  ))}
                </ul>
              </li>
            ))}
            <li className="cell resource-cell">
              <h3>{t.repositories.title}</h3>
              <p className="resource-note">{t.repositories.what}</p>
              <ul className="resource-list">
                {corpora.map((corpus) => (
                  <li key={corpus.id}>
                    <Anchor href={corpus.repo} lang={lang}>
                      {corpus.name}
                    </Anchor>
                    <span>{corpus.description[lang]}</span>
                  </li>
                ))}
              </ul>
            </li>
          </ul>
        </Band>
      </main>
      <SiteFooter lang={lang} />
    </HomeLayout>
  );
}
