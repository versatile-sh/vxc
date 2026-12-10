/** Statuses of things that do not ship yet; their pages stay in the repository but out of the build. */
export const unreleased = ['planned', 'research', 'internal', 'coming-soon', 'developer'];

/** Whether a page is left out of the site: a draft, or a status of something not shipped. */
export function isHidden(data: { status?: string | null; draft?: boolean | null }): boolean {
  return Boolean(data.draft) || unreleased.includes(data.status ?? '');
}

/** The same decision read from the raw front matter of a page file. */
export function isHiddenFile(text: string): boolean {
  const fm = /^---\n([\s\S]*?)\n---/.exec(text)?.[1] ?? '';
  const value = (key: string) => fm.split('\n').find((l) => l.startsWith(`${key}:`))?.slice(key.length + 1).trim();
  return isHidden({ status: value('status'), draft: value('draft') === 'true' });
}

/** Tools with no tile, tab, ranking, number or mention on the site outside their own pages. Remove a name to bring the tool back, and set its pages back to `status: available`. */
export const hiddenTools: readonly string[] = ["vxtest", "vxbench"];

/** Hidden tools in preview: their pages (`status: preview`) and a menu entry are built, labelled Preview, with only the numbers their published records allow. */
export const previewTools: readonly string[] = ["vxtest"];

/** Sibling products with no docs here, switched off on the site for now: no row, tab, card or menu entry. Remove a name to show it again. */
export const offProducts: readonly string[] = ["vtc", "shinsoku"];

/** Whether a tool is shown on the site, with its tiles, tabs and numbers. */
export function isToolShown(id: string): boolean {
  return !hiddenTools.includes(id) && !offProducts.includes(id);
}

/** Whether a tool has an entry in the Tools menu: a shown tool or a tool in preview. */
export function isToolListed(id: string): boolean {
  return isToolShown(id) || previewTools.includes(id);
}
