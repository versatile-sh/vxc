import { Suspense, type ReactNode } from 'react';
import { useParams } from 'react-router';
import { SiteFooter } from '@/components/site-footer';
import { SiteHeader } from '@/components/site-header';
import { langOf } from '@/lib/i18n';

/** A page outside the docs: the header, its content as the main landmark, and what stands at its foot. */
export function PageShell({ children, foot }: { children: ReactNode; foot?: ReactNode }) {
  const lang = langOf(useParams().lang);
  return (
    <div className="site">
      <SiteHeader />
      <main id="main">{children}</main>
      <Suspense>{foot === undefined ? <SiteFooter lang={lang} /> : foot}</Suspense>
    </div>
  );
}
