import { HomeLayout } from 'fumadocs-ui/layouts/home';
import { Link, useParams } from 'react-router';
import type { Route } from './+types/playground';
import { Band } from '@/components/band';
import { PageShell } from '@/components/page-shell';
import { Platypus } from '@/components/platypus';
import { SiteFooter } from '@/components/site-footer';
import { SiteHeader } from '@/components/site-header';
import { langOf, prefix, type Lang } from '@/lib/i18n';
import { baseOptions } from '@/lib/layout.shared';
import { seo } from '@/lib/seo';
import { button } from '@/lib/skin';

const copy: Record<Lang, { title: string; description: string; lines: [string, string]; lead: string; guide: string; tools: string }> = {
  en: {
    title: 'Playground',
    description: 'Try vxc in the browser. Coming soon.',
    lines: ['The playground is', 'coming soon.'],
    lead: 'Paste Go, run the linter and the formatter, and see the findings without installing anything. Until it ships, the guide has every command.',
    guide: 'Read the guide',
    tools: 'See the tools',
  },
  'pt-br': {
    title: 'Playground',
    description: 'Experimente o vxc no navegador. Em breve.',
    lines: ['O playground', 'chega em breve.'],
    lead: 'Cole Go, rode o linter e o formatador e veja os achados sem instalar nada. Até lá, o guia tem cada comando.',
    guide: 'Ler o guia',
    tools: 'Ver as ferramentas',
  },
};

export function meta({ params }: Route.MetaArgs) {
  const lang: Lang = langOf(params.lang);
  const t = copy[lang];
  return [...seo({ lang, path: '/playground', title: `${t.title} · vxc`, description: t.description }), { name: 'robots', content: 'noindex' }];
}

export default function Playground() {
  const lang = langOf(useParams().lang);
  const t = copy[lang];
  const p = prefix(lang);
  return (
    <HomeLayout {...baseOptions(lang)} slots={{ header: SiteHeader, container: PageShell }} className="landing">
      <main id="main">
        <Band className="page-head">
          <div className="page-copy">
            <Platypus stage={1} className="page-platypus" />
            <h1 className="headline page-title">
              <span className="roman">{t.lines[0]}</span>
              <span className="answer">{t.lines[1]}</span>
            </h1>
            <p className="lead">{t.lead}</p>
            <div className="actions page-actions">
              <Link className={button({ variant: 'primary' })} to={`${p}/docs/guide/getting-started`}>
                {t.guide}
              </Link>
              <Link className={button({ variant: 'secondary' })} to={`${p}/#tools`}>
                {t.tools}
              </Link>
            </div>
          </div>
        </Band>
      </main>
      <SiteFooter lang={lang} />
    </HomeLayout>
  );
}
