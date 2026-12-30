import { useParams } from 'react-router';
import type { Route } from './+types/sponsor';
import { PageShell } from '@/components/page-shell';
import { Button, Clay, PageHead } from '@/kit';
import { clay } from '@/kit/clay-pieces';
import { langOf, type Lang } from '@/lib/i18n';
import { seo } from '@/lib/seo';
import { sponsorUrl } from '@/lib/shared';
import { ui } from '@/lib/ui';

export function meta({ params }: Route.MetaArgs) {
  const lang: Lang = langOf(params.lang);
  const t = ui[lang].sponsor;
  return seo({ lang, path: '/sponsor', title: t.seoTitle, description: t.description, crumbs: [{ name: t.title, path: '/sponsor' }] });
}

export default function Sponsor() {
  const lang = langOf(useParams().lang);
  const t = ui[lang].sponsor;
  return (
    <PageShell>
      <div className="k-wide vxc-lost">
        <Clay piece={clay.coins} size="clamp(9rem, 18vw, 13rem)" first arrives />
        <PageHead name={t.lines.join(' ')} say={t.lead}>
          <Button main size="large" href={sponsorUrl}>
            {t.ask}
          </Button>
        </PageHead>
      </div>
      <div className="k-page">
        <ul className="vxc-why">
          {t.why.map(({ title, text }) => (
            <li key={title}>
              <h2>{title}</h2>
              <p>{text}</p>
            </li>
          ))}
        </ul>
      </div>
    </PageShell>
  );
}
