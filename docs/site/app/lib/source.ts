import { loader } from 'fumadocs-core/source';
import { pageSchema } from 'fumadocs-core/source/schema';
import { defineDocs } from 'fumadocs-mdx/macro';
import { applyMdxPreset } from 'fumadocs-mdx/config';
import { z } from 'zod';
import { i18n } from './i18n';
import { docsRoute } from './shared';
import { corpusRefs } from './bench';
import { remarkCorpusLinks } from '../../src/remark-corpus-links';
import { remarkWideTables } from '../../src/remark-wide-tables';
import { isHidden } from '../../src/visibility';
import { files } from 'virtual:vxc-data-pages';

export const statuses = ['available', 'preview', 'developer', 'internal', 'planned', 'research', 'coming-soon'] as const;
export type Status = (typeof statuses)[number];

export const docs = defineDocs({
  dir: 'content/docs',
  docs: {
    async: true,
    mdxOptions: applyMdxPreset({ remarkPlugins: (defaults) => [...defaults, remarkCorpusLinks(corpusRefs()), remarkWideTables] }),
    schema: pageSchema.extend({ seoTitle: z.string().optional(), status: z.enum(statuses).optional(), source: z.string().optional(), draft: z.boolean().optional() }),
  },
});

const all = import.meta.env.SSR ? docs.toFumadocsSource() : ({ files } as unknown as ReturnType<typeof docs.toFumadocsSource>);

/** The day the text of each page last changed, by its content path. */
export const updated = new Map(files.flatMap((file) => (file.type === 'page' ? [[file.path, file.data.updated] as const] : [])));

const hiddenPaths = new Set(all.files.filter((f) => f.type === 'page' && !/\.pt-br\.mdx?$/.test(f.path) && isHidden(f.data as { status?: string; draft?: boolean })).map((f) => f.path));

const hiddenFolders = new Set([...hiddenPaths].filter((p) => /(^|\/)index\.mdx?$/.test(p)).map((p) => p.replace(/\/?index\.mdx?$/, '')));
const inHiddenFolder = (path: string) => hiddenFolders.has(path.replace(/\/?[^/]*$/, ''));

export const source = loader({
  source: { files: all.files.filter((f) => (f.type === 'page' ? !hiddenPaths.has(f.path.replace(/\.pt-br(\.mdx?)$/, '$1')) : !inHiddenFolder(f.path))) },
  baseUrl: docsRoute,
  i18n,
});
