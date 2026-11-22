import { isRouteErrorResponse, Links, Meta, Outlet, Scripts, ScrollRestoration, useLocation, useParams } from 'react-router';
import { useLayoutEffect } from 'react';
import { settleIris } from '@/lib/iris';
import { SmoothScroll } from '@/components/motion';
import { RootProvider } from 'fumadocs-ui/provider/react-router';
import { i18nProvider } from 'fumadocs-ui/i18n';
import type { Route } from './+types/root';
import './app.css';
import geistLatin from '@fontsource-variable/geist/files/geist-latin-wght-normal.woff2?url';
import serifLatin from '@fontsource/instrument-serif/files/instrument-serif-latin-400-normal.woff2?url';
import serifLatinItalic from '@fontsource/instrument-serif/files/instrument-serif-latin-400-italic.woff2?url';
import SearchDialog from '@/components/search';
import { searchHotKey } from '@/components/hotkey';
import NotFound from './routes/not-found';
import { hreflang, langOf } from '@/lib/i18n';
import { translations } from '@/lib/layout.shared';

export const links: Route.LinksFunction = () => [
  { rel: 'icon', href: '/favicon.ico', sizes: '16x16 32x32 48x48' },
  { rel: 'icon', href: '/icon-32.png', type: 'image/png', sizes: '32x32' },
  { rel: 'apple-touch-icon', href: '/apple-touch-icon.png', sizes: '180x180' },
  { rel: 'manifest', href: '/site.webmanifest' },
  ...[geistLatin, serifLatin, serifLatinItalic].map((href) => ({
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
        <RootProvider search={{ SearchDialog, hotKey: searchHotKey }} i18n={i18nProvider(translations, lang)}>
          {children}
        </RootProvider>
        <ScrollRestoration />
        <Scripts />
      </body>
    </html>
  );
}

export default function App() {
  const location = useLocation();
  useLayoutEffect(() => settleIris(), [location.key]);
  return (
    <>
      <SmoothScroll />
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
