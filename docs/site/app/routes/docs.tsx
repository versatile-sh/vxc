import type { Route } from './+types/docs';
import { DocsLayout } from 'fumadocs-ui/layouts/notebook';
import { DocsBody, DocsDescription, DocsPage, DocsTitle } from 'fumadocs-ui/layouts/notebook/page';
import { getBreadcrumbItems } from 'fumadocs-core/breadcrumb';
import { docs, source, type Status } from '@/lib/source';
import { baseOptions } from '@/lib/layout.shared';
import { DocsHeader } from '@/components/site-header';
import { SiteFooter } from '@/components/site-footer';
import { langOf, prefix } from '@/lib/i18n';
import { docsTree, markPreview } from '@/lib/sections';
import { previewTools } from '../../src/visibility';
import { clearDocsReload, needsData, resolveDocsData } from '../../src/docs-data';
import dataPages from 'virtual:vxc-data-pages';
import { seo } from '@/lib/seo';
import { ui } from '@/lib/ui';
import { badge } from '@/lib/skin';
import { AgentPromptButton } from '@/components/agent-prompt';
import { agentScopeOf } from '@/lib/agent-prompt';
import { useMDXComponents } from '@/components/mdx';
import { BenchContext } from '@/components/tool-benchmarks';
import { GridContext } from '@/components/bench-grid';
import { AcceptanceContext } from '@/components/acceptance-board';
import { readAcceptance } from '@/lib/acceptance';
import type { Acceptance } from '@/lib/acceptance-model';
import { readFileSync } from 'node:fs';
import { join } from 'node:path';
import { buildBench } from '@/lib/bench';
import { loadGrid } from '@/lib/grid';
import type { Grid } from '@/lib/grid-model';
import type { Bench } from '@/lib/bench-model';
import { use, useEffect, useMemo } from 'react';

function pageData(params: { '*'?: string; lang?: string }) {
  if (params.lang && params.lang !== 'pt-br') throw new Response('Not found', { status: 404 });
  const lang = langOf(params.lang);
  const slugs = (params['*'] ?? '').split('/').filter((v) => v.length > 0);
  const page = source.getPage(slugs, lang);
  if (!page) throw new Response('Not found', { status: 404 });
  const tree = source.getPageTree(lang);
  const crumbs = getBreadcrumbItems(page.url, tree, { includePage: true, includeRoot: true })
    .filter((c) => typeof c.name === 'string' && c.url)
    .map((c) => ({ name: c.name as string, path: c.url!.slice(prefix(lang).length) }));

  return {
    path: page.path,
    url: page.url.slice(prefix(lang).length),
    lang,
    title: page.data.title,
    seoTitle: page.data.seoTitle,
    description: page.data.description ?? '',
    status: (page.data.status ?? null) as Status | null,
    crumbs,
  };
}


export function loader({ params }: Route.LoaderArgs) {
  const data = pageData(params);
  const text = readFileSync(join(process.cwd(), 'content/docs', data.path), 'utf8');
  const grid = needsData(text, 'grid');
  const bench = needsData(text, 'bench') ? buildBench(undefined, data.lang) : null;
  const acceptance = needsData(text, 'acceptance') ? readAcceptance() : null;
  return { ...data, bench, grid: bench && grid ? loadGrid(bench) : null, acceptance };
}

const manifestVersion = () => window.__reactRouterManifest?.version ?? 'unknown';

export async function clientLoader({ params, request, serverLoader }: Route.ClientLoaderArgs) {
  const data = pageData(params);
  return resolveDocsData({
    path: data.path,
    url: request.url,
    signal: request.signal,
    version: manifestVersion(),
    dataPages,
    pageData: data,
    serverLoader,
    preload: () => docs.getPage(data.path)!.preload(),
  });
}

export function meta({ loaderData: data }: Route.MetaArgs) {
  if (!data) return [{ title: 'vxc' }];
  return seo({ lang: data.lang, path: data.url, title: data.seoTitle ?? `${data.title} · vxc`, description: data.description, crumbs: data.crumbs });
}

function useDocsReady(lang: string) {
  useEffect(() => {
    clearDocsReload(manifestVersion());
    const idle = window.requestIdleCallback ?? ((run: () => void) => window.setTimeout(run, 200));
    const cancel = window.cancelIdleCallback ?? window.clearTimeout;
    const id = idle(() => {
      for (const page of source.getPages(lang)) void docs.getPage(page.path)?.preload().catch(() => {});
    });
    return () => cancel(id);
  }, [lang]);
}

function Content({ path, status, lang, bench, grid, acceptance }: { path: string; status: Status | null; lang: 'en' | 'pt-br'; bench: Bench | null; grid: Grid | null; acceptance: Acceptance | null }) {
  const page = docs.getPage(path);
  if (!page) throw new Error(`unknown page: ${path}`);

  const { toc } = use(page.load());
  useDocsReady(lang);
  const Mdx = page.body;
  const agentScope = agentScopeOf(path);

  return (
    <DocsPage toc={toc} full={page.full}>
      <DocsTitle>{page.title}</DocsTitle>
      <DocsDescription>{page.description}</DocsDescription>
      {agentScope ? (
        <div className="agent-prompt-row">
          <AgentPromptButton lang={lang} scope={agentScope} />
        </div>
      ) : null}
      {status === 'preview' ? (
        <p className="page-status">
          <span className={`${badge('planned')} status-badge`}>{ui[lang].status.preview}</span>
          {ui[lang].preview}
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
  const base = baseOptions(lang);

  return (
    <>
      <DocsLayout {...base} nav={{ ...base.nav, mode: 'top' }} slots={{ header: DocsHeader }} tabs={false} tree={pageTree}>
        <Content path={path} status={status} lang={lang} bench={bench} grid={grid} acceptance={acceptance} />
      </DocsLayout>
      <SiteFooter lang={lang} />
    </>
  );
}
