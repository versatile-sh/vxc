import { globSync, readFileSync } from 'node:fs';
import { join } from 'node:path';
import { needsData } from './docs-data.ts';
import { isHiddenFile } from './visibility.ts';

/** Visible page paths and sources, with visibility inherited from the English page. */
export function* docsFiles(root: string) {
  const cwd = join(root, 'content/docs');
  for (const file of globSync('**/*.{md,mdx}', { cwd }).sort()) {
    const path = file.replaceAll('\\', '/');
    const english = path.replace(/\.pt-br(\.mdx?)$/, '$1');
    const source = readFileSync(join(cwd, english), 'utf8');
    if (isHiddenFile(source)) continue;
    yield { path, english, text: path === english ? source : readFileSync(join(cwd, path), 'utf8') };
  }
}

/** Fumadocs paths whose MDX needs results from the server loader. */
export function dataPages(root: string): string[] {
  const paths: string[] = [];
  for (const { path, text } of docsFiles(root)) if (needsData(text)) paths.push(path);
  return paths;
}
