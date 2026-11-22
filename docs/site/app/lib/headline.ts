/** The sentences of a headline line, each kept on one line by the hero. */
export function sentences(text: string): string[] {
  return text.split(/(?<=[.!?])\s+/).filter(Boolean);
}

/** The line with its last two words joined by a no-break space, so a wrap never leaves one word alone. */
export function noOrphan(text: string): string {
  const at = text.lastIndexOf(' ');
  return at < 0 ? text : `${text.slice(0, at)}\u00a0${text.slice(at + 1)}`;
}

/** The pieces a line can wrap between: words, with the no-break pair of noOrphan kept whole. */
export function units(text: string): string[] {
  return noOrphan(text).split(' ');
}

/** The space before the drawn line's cursor and the cursor itself, in em. */
export const CURSOR_GAP = 0.08;
export const CURSOR = { width: 0.42, height: 0.09, radius: 0.03 } as const;

/** The width the cursor adds after the last sentence of a drawn line, in em. */
export const CURSOR_EM = CURSOR_GAP + CURSOR.width;
