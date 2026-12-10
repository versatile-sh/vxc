import { HomeLayout } from 'fumadocs-ui/layouts/home';
import { useParams } from 'react-router';
import type { Route } from './+types/playground';
import { PageHead, PageShell } from '@/components/page-shell';
import Playground from '@/components/playground/playground';
import { SiteFooter } from '@/components/site-footer';
import { SiteHeader } from '@/components/site-header';
import { langOf, type Lang } from '@/lib/i18n';
import { baseOptions } from '@/lib/layout.shared';
import { seo } from '@/lib/seo';
import { ui } from '@/lib/ui';

export function meta({ params }: Route.MetaArgs) {
  const lang: Lang = langOf(params.lang);
  const t = ui[lang].playground;
  return seo({ lang, path: '/playground', title: `${t.title} · vxc`, description: t.description, crumbs: [{ name: t.title, path: '/playground' }] });
}

export default function PlaygroundRoute() {
  const lang = langOf(useParams().lang);
  const t = ui[lang].playground;
  return (
    <HomeLayout {...baseOptions(lang)} slots={{ header: SiteHeader, container: PageShell }} className="landing">
      <main id="main">
        <PageHead lines={t.lines} lead={t.lead} />
        <Playground lang={lang} />
      </main>
      <SiteFooter lang={lang} />
    </HomeLayout>
  );
}
