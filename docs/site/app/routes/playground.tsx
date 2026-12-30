import { useParams } from 'react-router';
import type { Route } from './+types/playground';
import { PageShell } from '@/components/page-shell';
import Playground from '@/components/playground/playground';
import { PageHead } from '@/kit';
import { langOf, type Lang } from '@/lib/i18n';
import { seo } from '@/lib/seo';
import { ui } from '@/lib/ui';

export function meta({ params }: Route.MetaArgs) {
  const lang: Lang = langOf(params.lang);
  const t = ui[lang].playground;
  return seo({ lang, path: '/playground', title: t.seoTitle, description: t.description, crumbs: [{ name: t.title, path: '/playground' }] });
}

export default function PlaygroundRoute() {
  const lang = langOf(useParams().lang);
  const t = ui[lang].playground;
  return (
    <PageShell>
      <div className="k-wide">
        <PageHead name={t.lines.join(' ')} say={t.lead} />
        <Playground lang={lang} />
      </div>
    </PageShell>
  );
}
