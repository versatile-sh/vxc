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

/** Tools left out of the site until they ship: their tiles, tabs, rankings and menu entries are not built. Remove a name to bring the tool back, and set its pages back to `status: available`. */
export const hiddenTools: readonly string[] = ["vxtest", "vxbench"];

/** Whether a tool is shown on the site. */
export function isToolShown(id: string): boolean {
  return !hiddenTools.includes(id);
}
