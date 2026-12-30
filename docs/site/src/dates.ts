import { existsSync, readFileSync } from 'node:fs';
import { join } from 'node:path';

/** The day the text of a page last changed, and the hash of that text, by which a later change is noticed. */
export type Dated = { updated: string; hash: string };

/** The committed days of all pages, by address. The build reads them here, since its image holds no git history. */
export function readDates(root: string): Record<string, Dated> {
  const file = join(root, 'content-dates.json');
  return existsSync(file) ? (JSON.parse(readFileSync(file, 'utf8')) as Record<string, Dated>) : {};
}
