import type * as PageTree from 'fumadocs-core/page-tree';

export type SectionId = 'guide' | 'vxlint' | 'benchmarks' | 'contribute';

/** The header's top-level sections, each owning a path prefix of the docs. */
export const sections: { id: SectionId; path: string }[] = [
  { id: 'guide', path: '/docs/guide' },
  { id: 'vxlint', path: '/docs/guide/linter' },
  { id: 'benchmarks', path: '/docs/guide/benchmarks' },
  { id: 'contribute', path: '/docs/contribute' },
];

const benchmarkPages = ['/docs/guide/benchmarks', '/docs/learn/benchmark-methodology', '/docs/learn/performance'];

/** Which section a docs path, without its language prefix, belongs to. */
export function sectionOf(path: string): SectionId {
  if (benchmarkPages.includes(path)) return 'benchmarks';
  if (path.startsWith('/docs/guide/linter')) return 'vxlint';
  if (path.startsWith('/docs/contribute') || path.startsWith('/docs/learn')) return 'contribute';
  return 'guide';
}

function nodes(tree: PageTree.Root | PageTree.Folder): PageTree.Node[] {
  return tree.children.flatMap((n) => (n.type === 'folder' ? [n, ...nodes(n)] : [n]));
}

const strip = (url: string, prefix: string) => (prefix && url.startsWith(prefix) ? url.slice(prefix.length) : url);

/** The sidebar of one section: only its own pages, each once. */
export function sectionTree(tree: PageTree.Root, id: SectionId, prefix: string, names: { learn: string }): PageTree.Root {
  const all = nodes(tree);
  const folderAt = (path: string) => all.find((n): n is PageTree.Folder => n.type === 'folder' && strip(n.index?.url ?? '', prefix) === path);
  const pageAt = (path: string) => all.find((n): n is PageTree.Item => n.type === 'page' && strip(n.url, prefix) === path);
  const rootFolder = (path: string) => tree.children.find((n): n is PageTree.Folder => n.type === 'folder' && n.children.some((c) => c.type === 'page' && strip(c.url, prefix).startsWith(path)) || (n.type === 'folder' && strip(n.index?.url ?? '', prefix).startsWith(path)));
  const present = <T,>(xs: (T | undefined)[]): T[] => xs.filter((x): x is T => x !== undefined);

  if (id === 'vxlint') {
    const linter = folderAt('/docs/guide/linter');
    return { name: 'vxlint', children: linter?.children ?? [] };
  }
  if (id === 'benchmarks') return { name: 'Benchmarks', children: present(benchmarkPages.map(pageAt)) };
  if (id === 'contribute') {
    const contribute = rootFolder('/docs/contribute');
    const learn = rootFolder('/docs/learn');
    const learnPages = (learn?.children ?? []).filter((n) => !(n.type === 'page' && benchmarkPages.includes(strip(n.url, prefix))));
    return { name: 'Contribute', children: [...(contribute?.children ?? []), { type: 'separator', name: names.learn }, ...learnPages] };
  }
  const guide = rootFolder('/docs/guide');
  const children = (guide?.children ?? []).filter((n) => {
    if (n.type === 'folder') return strip(n.index?.url ?? '', prefix) !== '/docs/guide/linter';
    if (n.type === 'page') return !benchmarkPages.includes(strip(n.url, prefix));
    return true;
  });
  return { name: 'Guide', children };
}
