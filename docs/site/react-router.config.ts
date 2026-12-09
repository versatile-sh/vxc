import type { Config } from '@react-router/dev/config';
import { glob, readFile } from 'node:fs/promises';
import { isHiddenFile } from './src/visibility';
import { createGetUrl, getSlugs } from 'fumadocs-core/source';

const getUrl = createGetUrl('/docs');
const pagePaths = ['/resources', '/sponsor', '/playground'];

export default {
  ssr: false,
  async prerender({ getStaticPaths }) {
    const paths = new Set<string>([...getStaticPaths(), '/pt-br', ...pagePaths.flatMap((path) => [path, `/pt-br${path}`])]);
    for await (const entry of glob('**/*.{md,mdx}', { cwd: 'content/docs' })) {
      if (isHiddenFile(await readFile(`content/docs/${entry.replace(/\.pt-br(\.mdx?)$/, '$1')}`, 'utf8'))) continue;
      const url = getUrl(getSlugs(entry.replace(/\.pt-br(\.mdx?)$/, '$1')));
      paths.add(url);
      paths.add(`/pt-br${url}`);
    }
    return [...paths];
  },
} satisfies Config;
