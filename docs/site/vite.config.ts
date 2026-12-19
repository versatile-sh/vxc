import { readFileSync } from 'node:fs';
import { platformScript } from './src/platform.ts';
import { dataPages, sourceFiles } from './src/data-pages.ts';
import { pageResults } from './src/page-data.ts';
import { reactRouter } from '@react-router/dev/vite';
import tailwindcss from '@tailwindcss/vite';
import { defineConfig, normalizePath } from 'vite';
import { fumadocsMdx } from 'fumadocs-mdx/vite';

const dataPagesId = '\0virtual:vxc-data-pages';
const resultsPrefix = 'virtual:vxc-page-results/';
const stem = (path: string) => path.replace(/\.mdx?$/, '');

export default defineConfig({
  plugins: [
    fumadocsMdx(), tailwindcss(), reactRouter(),
    {
      name: 'vxc-data-pages',
      resolveId(id) {
        if (id === 'virtual:vxc-data-pages') return dataPagesId;
        if (id.startsWith(resultsPrefix)) return `\0${id}`;
      },
      load(id) {
        if (id === dataPagesId) {
          const paths = dataPages(process.cwd());
          const results = paths.map((path) => `${JSON.stringify(path)}: () => import(${JSON.stringify(resultsPrefix + stem(path))})`);
          return `export default ${JSON.stringify(paths)};\nexport const files = ${JSON.stringify(sourceFiles(process.cwd()))};\nexport const results = {${results.join(', ')}};`;
        }
        if (id.startsWith(`\0${resultsPrefix}`)) {
          const path = dataPages(process.cwd()).find((p) => stem(p) === id.slice(resultsPrefix.length + 1));
          if (!path) throw new Error(`no docs page with results for ${id.slice(1)}`);
          return `export default ${JSON.stringify(pageResults(process.cwd(), path))};`;
        }
      },
      hotUpdate({ file, modules }) {
        const path = normalizePath(file);
        const root = this.environment.config.root;
        if (!path.startsWith(`${root}/content/docs/`) && !path.startsWith(normalizePath(`${root}/../benchmarks/`))) return;
        const graph = this.environment.moduleGraph;
        const stale = [...graph.idToModuleMap].filter(([id]) => id === dataPagesId || id.startsWith(`\0${resultsPrefix}`)).map(([, mod]) => mod);
        for (const mod of stale) graph.invalidateModule(mod);
        return [...modules, ...stale];
      },
    },
    {
      name: 'vxc-platform',
      configureServer(server) {
        if (!process.env.VXC_CHRISTMAS) return;
        server.middlewares.use('/platform.js', (_req, res) => {
          res.setHeader('Content-Type', 'text/javascript; charset=utf-8');
          res.setHeader('Cache-Control', 'no-cache');
          res.end(platformScript(readFileSync('public/platform.js', 'utf8'), process.env.VXC_CHRISTMAS));
        });
      },
    },
  ],
  resolve: {
    tsconfigPaths: true,
  },
});
