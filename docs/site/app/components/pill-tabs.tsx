import { useRef, type KeyboardEvent } from 'react';

const STEP: Partial<Record<string, (index: number, last: number) => number>> = {
  ArrowRight: (index, last) => (index === last ? 0 : index + 1),
  ArrowLeft: (index, last) => (index === 0 ? last : index - 1),
  Home: () => 0,
  End: (_, last) => last,
};

const SLIDE: KeyframeAnimationOptions = { duration: 250, easing: 'cubic-bezier(0.45, 0, 0.15, 1)' };

function slide(from: Element | null | undefined, to: Element | null | undefined) {
  if (!from || !to || window.matchMedia('(prefers-reduced-motion: reduce)').matches) return;
  const start = from.getBoundingClientRect();
  const end = to.getBoundingClientRect();
  if (end.width === 0) return;
  to.animate([{ transform: `translateX(${start.left - end.left}px) scaleX(${start.width / end.width})` }, { transform: 'none' }], SLIDE);
}

/** Scrolls only the tab row sideways until tab is inside it; the page never moves. */
function reveal(row: HTMLElement | null, tab: HTMLElement | null | undefined) {
  if (!row || !tab) return;
  const r = row.getBoundingClientRect();
  const t = tab.getBoundingClientRect();
  if (t.left < r.left) row.scrollLeft -= r.left - t.left;
  else if (t.right > r.right) row.scrollLeft += t.right - r.right;
}

/** A row of pill tabs whose selection slides from the old tab to the new one, with arrow keys; the slide is versatile.sh's detail-tabs.tsx at a0c3c7f. With ids, tab <ids>-tab-<v> controls panel <ids>-panel-<v>. */
export function PillTabs<T extends string>({ label, value, options, names, onChange, mono = false, tabs = false, ids }: { label: string; value: T; options: readonly T[]; names: Record<string, string>; onChange: (v: T) => void; mono?: boolean; tabs?: boolean; ids?: string }) {
  const list = useRef<HTMLDivElement>(null);
  const pill = (v: T) => list.current?.querySelector(`[data-value="${v}"] [data-pill]`);
  const select = (next: T) => {
    if (next === value) return;
    slide(pill(value), pill(next));
    reveal(list.current, list.current?.querySelector<HTMLElement>(`[data-value="${next}"]`));
    onChange(next);
  };
  const step = (event: KeyboardEvent<HTMLDivElement>) => {
    const move = STEP[event.key];
    if (!move) return;
    event.preventDefault();
    const next = options[move(options.indexOf(value), options.length - 1)] ?? options[0]!;
    select(next);
    list.current?.querySelector<HTMLElement>(`[data-value="${next}"]`)?.focus();
  };
  return (
    <div ref={list} role={tabs ? 'tablist' : 'radiogroup'} aria-label={label} className={mono ? 'pill-tabs mono-options' : 'pill-tabs'} onKeyDown={step}>
      {options.map((o) => {
        const on = o === value;
        return (
          <button
            key={o}
            type="button"
            data-value={o}
            id={ids ? `${ids}-tab-${o}` : undefined}
            aria-controls={ids ? `${ids}-panel-${o}` : undefined}
            role={tabs ? 'tab' : 'radio'}
            aria-selected={tabs ? on : undefined}
            aria-checked={tabs ? undefined : on}
            tabIndex={on ? 0 : -1}
            onClick={() => select(o)}
          >
            <span data-pill="" aria-hidden="true" data-on={on || undefined} />
            <span className="pill-label">{names[o]}</span>
          </button>
        );
      })}
    </div>
  );
}
