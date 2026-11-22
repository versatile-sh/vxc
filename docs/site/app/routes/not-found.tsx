import { HomeLayout } from 'fumadocs-ui/layouts/home';
import { Link, useParams } from 'react-router';
import { baseOptions } from '@/lib/layout.shared';
import { SiteHeader } from '@/components/site-header';
import { langOf, prefix } from '@/lib/i18n';
import { ui } from '@/lib/ui';

export function meta() {
  return [{ title: 'Page not found · vxc' }, { name: 'robots', content: 'noindex' }];
}

export default function NotFound() {
  const lang = langOf(useParams().lang);
  const t = ui[lang].notFound;
  return (
    <HomeLayout {...baseOptions(lang)} slots={{ header: SiteHeader }}>
      <main className="not-found">
        <img src="/mascot/hat-01.png" alt="" width={160} height={138} />
        <h1>{t.title}</h1>
        <Link className="button primary" to={`${prefix(lang)}/docs/guide`}>
          {t.back}
        </Link>
      </main>
    </HomeLayout>
  );
}
