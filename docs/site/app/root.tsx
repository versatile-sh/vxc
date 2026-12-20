import { isRouteErrorResponse, Links, Meta, Outlet, Scripts, ScrollRestoration, useParams } from 'react-router';
import { InputModality, LightSwitch, PageLight, AnchorScroll } from '@/components/motion';
import { RootProvider } from 'fumadocs-ui/provider/react-router';
import { i18nProvider } from 'fumadocs-ui/i18n';
import type { Route } from './+types/root';
import './app.css';
import displayLatin from '@fontsource/space-grotesk/files/space-grotesk-latin-700-normal.woff2?url';
import bodyLatin from '@fontsource/noto-sans/files/noto-sans-latin-400-normal.woff2?url';
import bodyBoldLatin from '@fontsource/noto-sans/files/noto-sans-latin-600-normal.woff2?url';
import { PrefetchLink } from '@/components/prefetch-link';
import { SkipLink } from '@/components/skip-link';
import SearchDialog from '@/components/search-gate';
import { searchHotKey } from '@/components/hotkey';
import NotFound, { NotFoundMeta } from './routes/not-found';
import { hreflang, langOf } from '@/lib/i18n';
import { translations } from '@/lib/layout.shared';

export const links: Route.LinksFunction = () => [
  { rel: 'icon', href: '/favicon.ico', sizes: '16x16 32x32 48x48' },
  { rel: 'icon', href: '/icon-32.png', type: 'image/png', sizes: '32x32' },
  { rel: 'apple-touch-icon', href: '/apple-touch-icon.png', sizes: '180x180' },
  { rel: 'manifest', href: '/site.webmanifest' },
  ...[displayLatin, bodyLatin, bodyBoldLatin].map((href) => ({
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
        <meta name="theme-color" media="(prefers-color-scheme: dark)" content="#0e1116" />
        <meta name="theme-color" media="(prefers-color-scheme: light)" content="#f5f5f2" />
        <link rel="alternate" type="text/plain" title="llms.txt" href="/llms.txt" />
        <script src="/platform.js" />
        <Meta />
        <Links />
      </head>
      <body className="flex flex-col min-h-screen">
        <SkipLink />
        <PageLight />
        <RootProvider components={{ Link: PrefetchLink }} search={{ SearchDialog, hotKey: searchHotKey }} i18n={i18nProvider(translations, lang)}>
          {children}
        </RootProvider>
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
      <InputModality />
      <LightSwitch />
      <Outlet />
    </>
  );
}

export function ErrorBoundary({ error }: Route.ErrorBoundaryProps) {
  if (isRouteErrorResponse(error) && error.status === 404) return <NotFound />;
  const details = isRouteErrorResponse(error) ? error.statusText : import.meta.env.DEV && error instanceof Error ? error.message : 'An unexpected error occurred.';
  return (
    <main className="pt-16 p-4 w-full max-w-[1400px] mx-auto">
      <h1>Error</h1>
      <p>{details}</p>
    </main>
  );
}
