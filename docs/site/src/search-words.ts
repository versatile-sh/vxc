type Words = { seoTitle: string; description: string };

/** What a search engine and the top of the page say of the releases, whose own file only a release may change. */
const words: Record<string, Words> = {
  "/docs/guide/releases": {
    seoTitle: "vxc changelog: every release of vxlint and vxfmt · vxc",
    description: "Every notable change to vxc, newest first: what each release added, changed and fixed in vxlint and vxfmt, in the Keep a Changelog format.",
  },
  "/pt-br/docs/guide/releases": {
    seoTitle: "Changelog do vxc: versões do vxlint e do vxfmt · vxc",
    description: "Cada mudança relevante no vxc, da mais recente para a mais antiga: o que cada versão adicionou, mudou e corrigiu, no formato Keep a Changelog.",
  },
};

/** The words for search of the page at an address, when its file cannot hold them. */
export const searchWordsOf = (url: string): Partial<Words> => words[url] ?? {};
