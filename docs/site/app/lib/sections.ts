import type * as PageTree from 'fumadocs-core/page-tree';
import { createElement, Fragment } from 'react';
import { pageIcon, sectionIcon, type SectionIcon } from './sidebar-icons';

export type SidebarNames = {
  introduction: string;
  configure: string;
  features: string;
  migration: string;
  reference: string;
  resources: string;
  contribute: string;
  overview: string;
  rules: string;
  linters: string;
  results: string;
};

type Spec = string | { folder: string; icon: SectionIcon; open?: boolean; index?: string; items: Spec[] } | { separator: true } | { link: string; name: 'overview' | 'results' };

const linter = '/docs/guide/linter';
const formatter = '/docs/guide/formatter';
const tester = '/docs/guide/test-runner';

function spec(names: SidebarNames): Spec[] {
  return [
    { folder: names.introduction, icon: 'introduction', open: true, items: ['/docs/guide', '/docs/guide/getting-started'] },
    { separator: true },
    {
      folder: 'vxlint',
      icon: 'vxlint',
      items: [
        { link: linter, name: 'overview' },
        { folder: names.configure, icon: 'configure', items: [`${linter}/quickstart`, `${linter}/configuration`, `${linter}/coding-agents`, `${linter}/editors`, `${linter}/ci`, `${linter}/nested-configs`] },
        {
          folder: names.features,
          icon: 'features',
          items: [
            { folder: names.rules, icon: 'rules', index: `${linter}/rules`, items: ['rules:*'] },
            `${linter}/automatic-fixes`,
            `${linter}/ignore-files`,
            `${linter}/ignore-comments`,
            `${linter}/false-positives`,
            `${linter}/multi-file-analysis`,
            `${linter}/output-formats`,
            `${linter}/type-aware`,
            `${linter}/cache`,
            `${linter}/new-code`,
            `${linter}/custom-rules`,
          ],
        },
        { folder: names.migration, icon: 'migration', items: [`${linter}/vs-golangci-lint`, `${linter}/migrate-from-golangci-lint`, `${linter}/migrate`] },
        { folder: names.reference, icon: 'reference', items: [{ folder: names.linters, icon: 'linters', index: `${linter}/linters`, items: ['linters:*'] }, `${linter}/cli`, `${linter}/config-file-reference`, `${linter}/lsp-config-reference`, `${linter}/exit-codes`, `${linter}/versioning`] },
        `${linter}/benchmarks`,
      ],
    },
    {
      folder: 'vxfmt',
      icon: 'vxfmt',
      items: [
        { link: formatter, name: 'overview' },
        { folder: names.configure, icon: 'configure', items: [`${formatter}/quickstart`, `${formatter}/configuration`, `${formatter}/coding-agents`, `${formatter}/editors`, `${formatter}/ci`] },
        { folder: names.features, icon: 'features', items: [`${formatter}/ignore-files`, `${formatter}/ignore-comments`, `${formatter}/sorting`, `${formatter}/beyond-gofmt`] },
        { folder: names.migration, icon: 'migration', items: [`${formatter}/vs-gofmt-and-goimports`, `${formatter}/migrate`] },
        { folder: names.reference, icon: 'reference', items: [`${formatter}/cli`, `${formatter}/formatters`, `${formatter}/config-file-reference`, `${formatter}/language-support`, `${formatter}/unsupported-features`] },
      ],
    },
    {
      folder: 'vxtest',
      icon: 'vxtest',
      items: [
        { link: tester, name: 'overview' },
        { folder: names.configure, icon: 'configure', items: [`${tester}/quickstart`, `${tester}/coding-agents`, `${tester}/ci`] },
        { folder: names.features, icon: 'features', items: [`${tester}/selection`, `${tester}/result-cache`, `${tester}/safety`, `${tester}/resources`, `${tester}/sharding`, `${tester}/stats`, `${tester}/telemetry`] },
        { folder: names.migration, icon: 'migration', items: [`${tester}/migrate`] },
        { folder: names.reference, icon: 'reference', items: [`${tester}/cli`, `${tester}/compatibility`] },
      ],
    },
    { separator: true },
    { folder: names.resources, icon: 'resources', items: [{ link: '/docs/guide/benchmarks', name: 'results' }, '/docs/guide/benchmark-grid', '/docs/guide/adopting', '/docs/guide/usecases', '/docs/guide/ci-month', '/docs/guide/parity', '/docs/learn/benchmark-methodology', '/docs/learn/conformance', '/docs/learn/performance', '/docs/guide/troubleshooting', '/docs/guide/projects', '/docs/guide/releases', '/docs/guide/about'] },
    {
      folder: names.contribute,
      icon: 'contribute',
      items: [
        '/docs/contribute',
        '/docs/contribute/development',
        '/docs/contribute/adding-rules',
        '/docs/contribute/testing',
        '/docs/contribute/profiling',
        '/docs/contribute/docs',
        '/docs/contribute/security',
        '/docs/learn/architecture',
        '/docs/guide/type-checker',
        '/docs/learn/terminology',
      ],
    },
  ];
}

function pages(tree: PageTree.Root | PageTree.Folder): PageTree.Item[] {
  return tree.children.flatMap((n) => (n.type === 'folder' ? [...(n.index ? [n.index] : []), ...pages(n)] : n.type === 'page' ? [n] : []));
}

/** The one sidebar of the docs: Introduction, a group per shipped tool, Resources and Contribute; each page appears once. */
export function docsTree(tree: PageTree.Root, prefix: string, names: SidebarNames): PageTree.Root {
  const all = pages(tree);
  const byPath = new Map<string, PageTree.Item>();
  for (const p of all) {
    const path = prefix && p.url.startsWith(prefix) ? p.url.slice(prefix.length) : p.url;
    if (!byPath.has(path) && !p.external) byPath.set(path, p);
  }
  const rules = [...byPath.keys()].filter((p) => p.startsWith(`${linter}/rules/`)).sort();
  const linters = [...byPath.keys()].filter((p) => p.startsWith(`${linter}/linters/`)).sort();
  const build = (items: Spec[]): PageTree.Node[] =>
    items.flatMap((s): PageTree.Node[] => {
      if (typeof s === 'string') {
        if (s === 'rules:*') return rules.map((r) => byPath.get(r)!);
        if (s === 'linters:*') return linters.map((r) => byPath.get(r)!);
        const page = byPath.get(s);
        return page ? [{ ...page, icon: pageIcon(s) }] : [];
      }
      if ('separator' in s) return [{ type: 'separator', name: '' }];
      if ('link' in s) {
        const page = byPath.get(s.link);
        return page ? [{ ...page, name: names[s.name], icon: pageIcon(s.link) }] : [];
      }
      const children = build(s.items);
      const index = s.index ? byPath.get(s.index) : undefined;
      if (!children.length && !index) return [];
      return [{ type: 'folder', name: s.folder, icon: sectionIcon(s.icon), defaultOpen: s.open, collapsible: true, index, children }];
    });
  return { name: 'vxc', children: build(spec(names)) };
}

/** The sidebar with a badge after the name of each top-level group whose tool is in preview. */
export function markPreview(tree: PageTree.Root, tools: readonly string[], label: string): PageTree.Root {
  const badge = (name: PageTree.Folder['name']) => createElement(Fragment, null, name, createElement('span', { className: 'status-badge' }, label));
  return { ...tree, children: tree.children.map((n) => (n.type === 'folder' && typeof n.name === 'string' && tools.includes(n.name) ? { ...n, name: badge(n.name) } : n)) };
}
