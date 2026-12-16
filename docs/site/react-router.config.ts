import type { Config } from '@react-router/dev/config';
import { docsFiles } from './src/data-pages';
import { createGetUrl, getSlugs } from 'fumadocs-core/source';

const getUrl = createGetUrl('/docs');
const pagePaths = ['/resources', '/sponsor', '/playground'];

export default {
  ssr: false,
  prerender({ getStaticPaths }) {
    const paths = new Set<string>([...getStaticPaths(), '/pt-br', ...pagePaths.flatMap((path) => [path, `/pt-br${path}`])]);
    for (const { english } of docsFiles(process.cwd())) {
      const url = getUrl(getSlugs(english));
      paths.add(url);
      paths.add(`/pt-br${url}`);
    }
    return [...paths];
  },
} satisfies Config;
