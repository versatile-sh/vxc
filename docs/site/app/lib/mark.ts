/** The inline padding of a mark on each side, in em: the block's width and the headline fit both read this one number. */
export const MARK_PAD_EM = 0.14;

/** The width a mark adds to the text it wraps, in em. */
export const MARK_EXTRA_EM = 2 * MARK_PAD_EM;

const TAILED = /[gjpqyçÇ]/;

/** Whether a letter of the word hangs below the baseline, so the block of its mark must reach down to hold it. */
export function hangsBelow(word: string): boolean {
  return TAILED.test(word);
}

const WORD_CHAR = /[\p{L}\p{N}-]/u;

/** The first whole occurrence of the word in the line, or null; a word inside a longer word or a hyphenated one does not count. */
export function findMark(line: string, word?: string): { index: number } | null {
  if (!word) return null;
  for (let at = line.indexOf(word); at !== -1; at = line.indexOf(word, at + 1)) {
    const before = Array.from(line.slice(Math.max(0, at - 2), at)).pop();
    const after = Array.from(line.slice(at + word.length, at + word.length + 2))[0];
    if (!(before && WORD_CHAR.test(before)) && !(after && WORD_CHAR.test(after))) return { index: at };
  }
  return null;
}

/** The width the mark adds to a piece of a headline, in em: nothing when the piece does not hold the marked word. */
export function markExtraEm(piece: string, word?: string): number {
  return findMark(piece, word) ? MARK_EXTRA_EM : 0;
}
