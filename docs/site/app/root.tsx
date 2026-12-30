import { isRouteErrorResponse, Links, Meta, Outlet, Scripts, ScrollRestoration, useParams } from 'react-router';
import { RootProvider } from 'fumadocs-ui/provider/react-router';
import { i18nProvider } from 'fumadocs-ui/i18n';
import type { Route } from './+types/root';
import './app.css';
import skin from '@/kit/matter/skin.webp?url';
import textFont from '@/kit/fonts/noto-sans-400.woff2?url';
import titleFont from '@/kit/fonts/space-grotesk.woff2?url';
import { AnchorScroll } from '@/components/motion';
import { PageShell } from '@/components/page-shell';
import { PrefetchLink } from '@/components/prefetch-link';
import { SkipLink } from '@/components/skip-link';
import SearchDialog from '@/components/search-gate';
import { searchHotKey } from '@/components/hotkey';
import { LinkProvider, themeScript } from '@/kit';
import { clay } from '@/kit/clay-pieces';
import { Problem } from '@/components/problem';
import NotFound, { NotFoundMeta } from './routes/not-found';
import { hreflang, langOf } from '@/lib/i18n';
import { translations } from '@/lib/layout.shared';

const platformScript =
  '(()=>{const n=navigator,p=n.userAgentData?.platform||n.platform||n.userAgent,d=document.documentElement.dataset;d.platform=/mac|iphone|ipad/i.test(p)?"mac":"other";if(location.search.length>1)d.query=""})()';

export const links: Route.LinksFunction = () => [
  { rel: 'icon', href: '/favicon.ico', sizes: '16x16 32x32 48x48' },
  { rel: 'icon', href: '/icon-32.png', type: 'image/png', sizes: '32x32' },
  { rel: 'apple-touch-icon', href: '/apple-touch-icon.png', sizes: '180x180' },
  { rel: 'manifest', href: '/site.webmanifest' },
  { rel: 'preload', href: skin, as: 'image', type: 'image/webp', fetchPriority: 'high' },
  ...[titleFont, textFont].map((href) => ({
    rel: 'preload',
    href,
    as: 'font',
    type: 'font/woff2',
    crossOrigin: 'anonymous' as const,
  })),
];

export function Layout({ children }: { children: React.ReactNode }) {
  const lang = langOf(useParams().lang);

  return (
    <html lang={hreflang[lang]} suppressHydrationWarning>
      <head>
        <meta charSet="utf-8" />
        <meta name="viewport" content="width=device-width, initial-scale=1" />
        <meta name="theme-color" content="#f8f8f9" suppressHydrationWarning />
        <script dangerouslySetInnerHTML={{ __html: themeScript + ';' + platformScript }} />
        <link rel="alternate" type="text/plain" title="llms.txt" href="/llms.txt" />
        <Meta />
        <Links />
      </head>
      <body>
        <SkipLink />
        <LinkProvider link={PrefetchLink}>
          <RootProvider theme={{ enabled: false }} components={{ Link: PrefetchLink }} search={{ SearchDialog, hotKey: searchHotKey }} i18n={i18nProvider(translations, lang)}>
            {children}
          </RootProvider>
        </LinkProvider>
        <ScrollRestoration />
        <Scripts />
      </body>
    </html>
  );
}

/** Keeps the SPA fallback out of search results while the router loads. */
export function HydrateFallback() {
  return <NotFoundMeta />;
}

export default function App() {
  return (
    <>
      <AnchorScroll />
      <Outlet />
    </>
  );
}

export function ErrorBoundary({ error }: Route.ErrorBoundaryProps) {
  if (isRouteErrorResponse(error) && error.status === 404) return <NotFound />;
  const details = isRouteErrorResponse(error) ? error.statusText : import.meta.env.DEV && error instanceof Error ? error.message : 'An unexpected error occurred.';
  return (
    <PageShell foot={null}>
      <Problem piece={clay.cone} name="Error" say={details} />
    </PageShell>
  );
}
