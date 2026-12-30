import { globSync, readFileSync } from 'node:fs';
import { join } from 'node:path';
import { frontmatter } from 'fumadocs-core/content/md/frontmatter';
import { createGetUrl, getSlugs } from 'fumadocs-core/source';
import { readDates } from './dates.ts';
import { needsData } from './docs-data.ts';
import { isHiddenFile } from './visibility.ts';

const getUrl = createGetUrl('/docs');

/** Visible page paths, addresses and sources, with visibility inherited from the English page. */
export function* docsFiles(root: string) {
  const cwd = join(root, 'content/docs');
  for (const file of globSync('**/*.{md,mdx}', { cwd }).sort()) {
    const path = file.replaceAll('\\', '/');
    const english = path.replace(/\.pt-br(\.mdx?)$/, '$1');
    const source = readFileSync(join(cwd, english), 'utf8');
    if (isHiddenFile(source)) continue;
    const url = `${path === english ? '' : '/pt-br'}${getUrl(getSlugs(english))}`;
    yield { path, english, url, text: path === english ? source : readFileSync(join(cwd, path), 'utf8') };
  }
}

/** Fumadocs paths whose MDX needs results from the server loader. */
export function dataPages(root: string): string[] {
  const paths: string[] = [];
  for (const { path, text } of docsFiles(root)) if (needsData(text)) paths.push(path);
  return paths;
}

/** The visible pages and the folder metas the browser builds its page tree from: fumadocs-mdx ships an empty source there. */
export function sourceFiles(root: string) {
  const cwd = join(root, 'content/docs');
  const dates = readDates(root);
  const pages = [...docsFiles(root)].map(({ path, url, text }) => {
    const { title, description, seoTitle, status } = frontmatter(text).data as Record<string, string | undefined>;
    return { type: 'page' as const, path, data: { title, description, seoTitle, status, updated: dates[url]?.updated } };
  });
  const metas = globSync('**/meta{,.pt-br}.json', { cwd }).sort().map((file) => ({
    type: 'meta' as const,
    path: file.replaceAll('\\', '/'),
    data: JSON.parse(readFileSync(join(cwd, file), 'utf8')),
  }));
  return [...pages, ...metas];
}
