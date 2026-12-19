import { readFileSync } from 'node:fs';
import { platformScript } from './src/platform.ts';
import { dataPages, sourceFiles } from './src/data-pages.ts';
import { reactRouter } from '@react-router/dev/vite';
import tailwindcss from '@tailwindcss/vite';
import { defineConfig, normalizePath } from 'vite';
import { fumadocsMdx } from 'fumadocs-mdx/vite';

const dataPagesId = '\0virtual:vxc-data-pages';

export default defineConfig({
  plugins: [
    fumadocsMdx(), tailwindcss(), reactRouter(),
    {
      name: 'vxc-data-pages',
      resolveId(id) {
        if (id === 'virtual:vxc-data-pages') return dataPagesId;
      },
      load(id) {
        if (id === dataPagesId) return `export default ${JSON.stringify(dataPages(process.cwd()))};\nexport const files = ${JSON.stringify(sourceFiles(process.cwd()))};`;
      },
      hotUpdate({ file, modules }) {
        if (!normalizePath(file).startsWith(`${this.environment.config.root}/content/docs/`)) return;
        const pages = this.environment.moduleGraph.getModuleById(dataPagesId);
        if (pages) return [...modules, pages];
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
