import type { Point } from './brim';

/** A cut across the window, from its left edge to its right one. */
export type Cut = readonly Point[];

const FALL_MS = 1700;
const BACK_MS = 2600;
const STAGGER_MS = 110;

/** The pieces the cuts make of the page, starting with the one nearest the ground; a cut below the window makes none. */
export function paperBands(cuts: readonly Cut[], width: number, height: number): { top: Cut; bottom: Cut }[] {
  const ground: Cut = [[0, height], [width, height]];
  const seen = cuts.filter((cut) => cut.some(([, y]) => y < height)).sort((a, b) => b[0]![1] - a[0]![1]);
  return seen.map((top, index) => ({ top, bottom: seen[index - 1] ?? ground }));
}

const outline = (top: Cut, bottom: Cut) => `polygon(${[...top, ...[...bottom].reverse()].map(([x, y]) => `${x.toFixed(1)}px ${y.toFixed(1)}px`).join(', ')})`;

const element = (name: string) => {
  const node = document.createElement('div');
  node.className = name;
  return node;
};

function copyOfPage() {
  const page = element('paper-page');
  for (const child of document.body.children) if (!child.matches('script')) page.append(child.cloneNode(true));
  for (const link of ['id', 'name', 'for']) for (const node of page.querySelectorAll(`[${link}]`)) node.removeAttribute(link);
  for (const image of page.querySelectorAll('img')) image.decoding = 'sync';
  return page;
}

/** Drops the page below the cuts like sheets of paper, then fades it back in. Gives a way to take the paper away, or nothing when no cut is in sight. */
export function paperFall(cuts: readonly Cut[]): (() => void) | undefined {
  const bands = paperBands(cuts, window.innerWidth, window.innerHeight);
  if (!bands.length) return undefined;
  const sheets = bands.map(({ top, bottom }) => {
    const sheet = element('paper-sheet');
    const page = copyOfPage();
    sheet.inert = true;
    sheet.setAttribute('aria-hidden', 'true');
    sheet.style.transformOrigin = `0 ${top[0]![1]}px`;
    page.style.clipPath = outline(top, bottom);
    sheet.append(page);
    return sheet;
  });
  const blank = element('paper-void');
  blank.style.clipPath = outline(bands.at(-1)!.top, bands[0]!.bottom);
  document.body.append(blank, ...sheets);
  sheets.forEach((sheet, index) => {
    const turn = index % 2 ? -1 : 1;
    sheet.firstElementChild!.scrollTop = window.scrollY;
    sheet
      .animate(
        [
          { transform: 'translate(0, 0) rotate(0deg)' },
          { transform: `translate(0, 0.5vh) rotate(${1.8 * turn}deg)`, offset: 0.18 },
          { transform: `translate(1vw, 12vh) rotate(${-2.5 * turn}deg)`, offset: 0.45 },
          { transform: `translate(3vw, 115vh) rotate(${8 * turn}deg)` },
        ],
        { delay: index * STAGGER_MS, duration: FALL_MS, easing: 'cubic-bezier(0.55, 0, 0.9, 0.45)', fill: 'both' },
      )
      .finished.then(() => sheet.remove());
  });
  blank
    .animate([{ opacity: 1 }, { opacity: 1, offset: 0.7 }, { opacity: 0 }], { duration: BACK_MS + FALL_MS + STAGGER_MS * (bands.length - 1), fill: 'forwards' })
    .finished.then(() => blank.remove());
  return () => [blank, ...sheets].forEach((node) => node.remove());
}
