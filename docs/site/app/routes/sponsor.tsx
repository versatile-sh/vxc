import { HomeLayout } from 'fumadocs-ui/layouts/home';
import { ExternalLink } from 'lucide-react';
import { useParams } from 'react-router';
import type { Route } from './+types/sponsor';
import { Band } from '@/components/band';
import { PageHead, PageShell } from '@/components/page-shell';
import { SiteFooter } from '@/components/site-footer';
import { SiteHeader } from '@/components/site-header';
import { langOf, type Lang } from '@/lib/i18n';
import { baseOptions } from '@/lib/layout.shared';
import { seo } from '@/lib/seo';
import { repoUrl } from '@/lib/shared';
import { button } from '@/lib/skin';
import { ui } from '@/lib/ui';

const sponsorIssue = `${repoUrl}/issues/new?title=Sponsor`;
const SLOTS = 5;

export function meta({ params }: Route.MetaArgs) {
  const lang: Lang = langOf(params.lang);
  const t = ui[lang].sponsor;
  return seo({ lang, path: '/sponsor', title: `${t.title} · vxc`, description: t.description, crumbs: [{ name: t.title, path: '/sponsor' }] });
}

export default function Sponsor() {
  const lang = langOf(useParams().lang);
  const t = ui[lang].sponsor;
  return (
    <HomeLayout {...baseOptions(lang)} slots={{ header: SiteHeader, container: PageShell }} className="landing">
      <main id="main">
        <PageHead lines={t.lines} lead={t.lead} mark={t.mark}>
          <div className="actions page-actions">
            <a className={button({ variant: 'accent' })} href={sponsorIssue} target="_blank" rel="noopener noreferrer">
              {t.ask}
              <ExternalLink aria-hidden="true" />
              <span className="sr-only"> ({ui[lang].resources.external})</span>
            </a>
          </div>
        </PageHead>
        <Band id="why">
          <ul className="cells sponsor-why">
            {t.why.map((item) => (
              <li key={item.title} className="cell">
                <h2>{item.title}</h2>
                <p>{item.text}</p>
              </li>
            ))}
          </ul>
        </Band>
        <Band id="wall" labelledBy="wall-title">
          <div className="band-head">
            <h2 id="wall-title" className="headline">
              {t.wall}
            </h2>
            <p className="lead">{t.empty}</p>
          </div>
          <ul className="cells sponsor-wall">
            {Array.from({ length: SLOTS }, (_, index) => (
              <li key={index} className="cell">
                <a className="sponsor-slot" href={sponsorIssue} target="_blank" rel="noopener noreferrer">
                  <strong aria-hidden="true">?</strong>
                  <span>{t.slot}</span>
                  <span className="sr-only"> ({ui[lang].resources.external})</span>
                </a>
              </li>
            ))}
          </ul>
        </Band>
      </main>
      <SiteFooter lang={lang} />
    </HomeLayout>
  );
}
