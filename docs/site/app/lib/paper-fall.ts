const FALL_MS = 1700;
const BACK_MS = 2600;

/** Cuts the page along the line y pixels from the top of the window and drops everything below it like a sheet of paper torn off: a still copy of the page falls while the page under it stays blank, then the page fades back in. Skipped, with nothing moved, when the visitor asked for reduced motion. */
export function paperFall(y: number): void {
  if (window.matchMedia('(prefers-reduced-motion: reduce)').matches) return;
  const top = Math.max(0, Math.min(window.innerHeight, y));
  const sheet = document.createElement('div');
  sheet.className = 'paper-sheet';
  sheet.setAttribute('aria-hidden', 'true');
  sheet.inert = true;
  const page = document.createElement('div');
  page.className = 'paper-page';
  page.style.translate = `0 ${-window.scrollY}px`;
  for (const child of document.body.children) {
    if (child instanceof HTMLScriptElement || child.classList.contains('paper-sheet') || child.classList.contains('paper-void')) continue;
    page.append(child.cloneNode(true));
  }
  sheet.append(page);
  sheet.style.clipPath = `inset(${top}px 0 0 0)`;
  sheet.style.transformOrigin = `0 ${top}px`;
  const blank = document.createElement('div');
  blank.className = 'paper-void';
  blank.style.top = `${top}px`;
  document.body.append(blank, sheet);
  sheet
    .animate(
      [
        { transform: 'translate(0, 0) rotate(0deg)' },
        { transform: 'translate(0, 0.5vh) rotate(1.8deg)', offset: 0.18 },
        { transform: 'translate(1vw, 12vh) rotate(-2.5deg)', offset: 0.45 },
        { transform: 'translate(3vw, 115vh) rotate(8deg)' },
      ],
      { duration: FALL_MS, easing: 'cubic-bezier(0.55, 0, 0.9, 0.45)', fill: 'forwards' },
    )
    .finished.then(() => sheet.remove());
  blank.animate([{ opacity: 1 }, { opacity: 1, offset: 0.7 }, { opacity: 0 }], { duration: BACK_MS + FALL_MS, fill: 'forwards' }).finished.then(() => blank.remove());
}
