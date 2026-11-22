import { loader } from 'fumadocs-core/source';
import { pageSchema } from 'fumadocs-core/source/schema';
import { defineDocs } from 'fumadocs-mdx/macro';
import { createElement } from 'react';
import { z } from 'zod';
import { i18n } from './i18n';
import { icons } from './icons';
import { docsRoute } from './shared';

export const statuses = ['available', 'developer', 'internal', 'planned', 'research', 'coming-soon'] as const;
export type Status = (typeof statuses)[number];

export const docs = defineDocs({
  dir: 'content/docs',
  docs: {
    async: true,
    schema: pageSchema.extend({ status: z.enum(statuses).optional(), source: z.string().optional() }),
  },
});

export const source = loader({
  source: docs.toFumadocsSource(),
  baseUrl: docsRoute,
  i18n,
  icon: (name) => {
    const Icon = name ? icons[name] : undefined;
    return Icon ? createElement(Icon) : undefined;
  },
});
