import { results } from 'virtual:vxc-data-pages';
import { docs, source } from '@/lib/source';
import { docsRoute } from '@/lib/shared';
import { langOf, prefix } from '@/lib/i18n';

function pageOf(href: string) {
  const full = new URL(href, window.location.href).pathname;
  const lang = langOf(full.split('/')[1]);
  const pathname = full.slice(prefix(lang).length);
  if (pathname !== docsRoute && !pathname.startsWith(`${docsRoute}/`)) return undefined;
  const slugs = pathname.slice(docsRoute.length).split('/').filter((s) => s.length > 0);
  return source.getPage(slugs, lang);
}

/** Loads the code of a docs page and the results it shows. */
export function preloadDocsPath(path: string): Promise<unknown> {
  return Promise.all([docs.getPage(path)?.preload(), results[path]?.()]);
}

/** Loads the code and results of the docs page a link points to, so following it needs no network. */
export function preloadDocsPage(href: string): void {
  const page = pageOf(href);
  if (page) void preloadDocsPath(page.path).catch(() => {});
}
