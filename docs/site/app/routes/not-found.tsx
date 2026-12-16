import { HomeLayout } from 'fumadocs-ui/layouts/home';
import { useParams } from 'react-router';
import { Link } from '@/components/site-link';
import { baseOptions } from '@/lib/layout.shared';
import { SiteHeader } from '@/components/site-header';
import { SiteFooter } from '@/components/site-footer';
import { PageShell } from '@/components/page-shell';
import { Platypus } from '@/components/platypus';
import { langOf, prefix } from '@/lib/i18n';
import { button } from '@/lib/skin';
import { ui } from '@/lib/ui';

/** Search metadata shared by the SPA fallback and every rendered 404. */
export function NotFoundMeta() {
  return (
    <>
      <title>Page not found · vxc</title>
      <meta name="robots" content="noindex" />
    </>
  );
}

export default function NotFound() {
  const lang = langOf(useParams().lang);
  const t = ui[lang].notFound;
  return (
    <HomeLayout {...baseOptions(lang)} slots={{ header: SiteHeader, container: PageShell }}>
      <NotFoundMeta />
      <main id="main" className="not-found">
        <Platypus stage={1} className="not-found-platypus" />
        <h1>{t.title}</h1>
        <Link className={button({ variant: 'primary' })} to={`${prefix(lang)}/docs/guide`}>
          {t.back}
        </Link>
      </main>
      <SiteFooter lang={lang} />
    </HomeLayout>
  );
}
