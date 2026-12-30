import type { Route } from './+types/docs';
import '@/docs.css';
import { DocsLayout } from 'fumadocs-ui/layouts/notebook';
import { DocsBody, DocsDescription, DocsPage, DocsTitle } from 'fumadocs-ui/layouts/notebook/page';
import { docs, source, updated, type Status } from '@/lib/source';
import { docsOptions } from '@/lib/layout.shared';
import { DocsHeader } from '@/components/docs-header';
import { SiteFooter } from '@/components/site-footer';
import { langOf, prefix } from '@/lib/i18n';
import { docsTree, markPreview } from '@/lib/sections';
import { previewTools } from '../../src/visibility';
import { clearDocsReload, resolveDocsData } from '../../src/docs-data';
import { pageResults } from '../../src/page-data';
import { searchWordsOf } from '../../src/search-words';
import { clayOf } from '@/lib/doc-clay';
import { preloadDocsPath } from '@/lib/docs-preload';
import { results } from 'virtual:vxc-data-pages';
import { seo } from '@/lib/seo';
import { ui } from '@/lib/ui';
import { AgentPromptButton } from '@/components/agent-prompt';
import { agentScopeOf } from '@/lib/agent-prompt';
import { useMDXComponents } from '@/components/mdx';
import { BenchContext } from '@/components/tool-benchmarks';
import { GridContext } from '@/components/grid-context';
import { AcceptanceContext } from '@/components/acceptance-board';
import { Badge, Clay } from '@/kit';
import type { Acceptance } from '@/lib/acceptance-model';
import type { Grid } from '@/lib/grid-model';
import type { Bench } from '@/lib/bench-model';
import { use, useEffect, useMemo } from 'react';

function pageData(params: { '*'?: string; lang?: string }) {
  if (params.lang && params.lang !== 'pt-br') throw new Response('Not found', { status: 404 });
  const lang = langOf(params.lang);
  const slugs = (params['*'] ?? '').split('/').filter((v) => v.length > 0);
  const page = source.getPage(slugs, lang);
  if (!page) throw new Response('Not found', { status: 404 });
  const pathOf = (url: string) => url.slice(prefix(lang).length);
  const crumbs = slugs.flatMap((_, depth) => {
    const step = source.getPage(slugs.slice(0, depth + 1), lang);
    return step ? [{ name: step.data.title, path: pathOf(step.url) }] : [];
  });

  return {
    path: page.path,
    url: pathOf(page.url),
    lang,
    title: page.data.title,
    seoTitle: page.data.seoTitle,
    description: page.data.description ?? '',
    ...searchWordsOf(page.url),
    status: (page.data.status ?? null) as Status | null,
    updated: updated.get(page.path) ?? '',
    crumbs,
  };
}


export function loader({ params }: Route.LoaderArgs) {
  const data = pageData(params);
  return { ...data, ...(pageResults(process.cwd(), data.path) as { bench: Bench | null; grid: Grid | null; acceptance: Acceptance | null }) };
}

const manifestVersion = () => window.__reactRouterManifest?.version ?? 'unknown';

export async function clientLoader({ params, request }: Route.ClientLoaderArgs) {
  const data = pageData(params);
  const load = results[data.path];
  return resolveDocsData({
    url: request.url,
    signal: request.signal,
    version: manifestVersion(),
    pageData: data,
    results: load && (() => load().then((m) => m.default as { bench: Bench | null; grid: Grid | null; acceptance: Acceptance | null })),
    preload: () => docs.getPage(data.path)!.preload(),
  });
}

export function meta({ loaderData: data }: Route.MetaArgs) {
  if (!data) return [{ title: 'vxc' }];
  const { lang, url, title, seoTitle = `${title} · vxc`, description, crumbs, updated: day } = data;
  return seo({ lang, path: url, title: seoTitle, description, crumbs, doc: { headline: title, updated: day } });
}

function useDocsReady(lang: string) {
  useEffect(() => {
    clearDocsReload(manifestVersion());
    const idle = window.requestIdleCallback ?? ((run: () => void) => window.setTimeout(run, 200));
    const cancel = window.cancelIdleCallback ?? window.clearTimeout;
    const id = idle(() => {
      for (const page of source.getPages(lang)) void preloadDocsPath(page.path).catch(() => {});
    });
    return () => cancel(id);
  }, [lang]);
}

function Content({ path, url, description, status, lang, bench, grid, acceptance }: { path: string; url: string; description: string; status: Status | null; lang: 'en' | 'pt-br'; bench: Bench | null; grid: Grid | null; acceptance: Acceptance | null }) {
  const page = docs.getPage(path);
  if (!page) throw new Error(`unknown page: ${path}`);

  const { toc } = use(page.load());
  useDocsReady(lang);
  const Mdx = page.body;
  const agentScope = agentScopeOf(path);
  const piece = clayOf(url);

  return (
    <DocsPage toc={toc} full={page.full} breadcrumb={{ enabled: false }}>
      {piece ? <Clay className="k-doc-clay" piece={piece} first /> : null}
      <DocsTitle id="main">{page.title}</DocsTitle>
      <DocsDescription>{description}</DocsDescription>
      {agentScope ? (
        <div className="agent-prompt-row">
          <AgentPromptButton lang={lang} scope={agentScope} />
        </div>
      ) : null}
      {status === 'preview' ? (
        <p className="page-status">
          <Badge tone="wait">{ui[lang].status.preview}</Badge> {ui[lang].preview}
        </p>
      ) : null}
      <BenchContext value={bench ? { bench, lang } : null}>
        <GridContext value={bench && grid ? { grid, bench, lang } : null}>
          <AcceptanceContext value={acceptance ? { data: acceptance, lang } : null}>
            <DocsBody>
              <Mdx components={useMDXComponents()} />
            </DocsBody>
          </AcceptanceContext>
        </GridContext>
      </BenchContext>
    </DocsPage>
  );
}

export default function Page({ loaderData }: Route.ComponentProps) {
  const { path, lang, status, url, bench, grid, acceptance } = loaderData;
  const pageTree = useMemo(() => markPreview(docsTree(source.getPageTree(lang), prefix(lang), ui[lang].sidebar), previewTools, ui[lang].status.preview), [lang]);

  return (
    <>
      <DocsLayout {...docsOptions(lang)} slots={{ header: DocsHeader }} tabs={false} tree={pageTree}>
        <Content path={path} description={loaderData.description} url={url} status={status} lang={lang} bench={bench} grid={grid} acceptance={acceptance} />
      </DocsLayout>
      <SiteFooter lang={lang} />
    </>
  );
}
