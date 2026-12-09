import { lazy, Suspense } from 'react';
import { HomeLayout } from 'fumadocs-ui/layouts/home';
import { useParams } from 'react-router';
import type { Route } from './+types/playground';
import { baseOptions } from '@/lib/layout.shared';
import { SiteHeader } from '@/components/site-header';
import { copy } from '@/components/playground/copy';
import { langOf } from '@/lib/i18n';
import { seo } from '@/lib/seo';
import '@/components/playground/playground.css';

const Playground = lazy(() => import('@/components/playground/playground'));

export function loader({ params }: Route.LoaderArgs) {
  if (params.lang && params.lang !== 'pt-br') throw new Response('Not found', { status: 404 });
  return { lang: langOf(params.lang) };
}

export async function clientLoader({ params, serverLoader }: Route.ClientLoaderArgs) {
  if (params.lang && params.lang !== 'pt-br') throw new Response('Not found', { status: 404 });
  return serverLoader();
}

export function meta({ loaderData: data }: Route.MetaArgs) {
  const lang = data?.lang ?? 'en';
  return seo({ lang, path: '/playground', title: copy[lang].meta.title, description: copy[lang].meta.description });
}

export default function PlaygroundRoute() {
  const lang = langOf(useParams().lang);
  const t = copy[lang];
  return (
    <HomeLayout {...baseOptions(lang)} slots={{ header: SiteHeader }}>
      <main className="pg-page">
        <header>
          <h1>{t.title}</h1>
          <p>{t.lead}</p>
        </header>
        <Suspense fallback={null}>
          <Playground lang={lang} />
        </Suspense>
      </main>
    </HomeLayout>
  );
}
