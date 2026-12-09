/** The inline padding of a mark on each side, in em: the block's width and the headline fit both read this one number. */
export const MARK_PAD_EM = 0.14;

/** The width a mark adds to the text it wraps, in em. */
export const MARK_EXTRA_EM = 2 * MARK_PAD_EM;

/** The first whole occurrence of the word in the line, or null; a word inside a longer word or a hyphenated one does not count. */
export function findMark(line: string, word?: string): { index: number } | null {
  if (!word) return null;
  const escaped = word.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
  const found = new RegExp(`(?<![\\p{L}\\p{N}-])${escaped}(?![\\p{L}\\p{N}-])`, 'u').exec(line);
  return found ? { index: found.index } : null;
}

/** The width the mark adds to a piece of a headline, in em: nothing when the piece does not hold the marked word. */
export function markExtraEm(piece: string, word?: string): number {
  return findMark(piece, word) ? MARK_EXTRA_EM : 0;
}
