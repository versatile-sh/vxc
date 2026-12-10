import { useId, useRef, useState, type AnimationEvent, type CSSProperties, type KeyboardEvent, type ReactNode } from 'react';
import { useHydrated } from '@/lib/use-hydrated';
import { Segmented } from './segmented';

/** One choice of a rail: the label drawn on the rail, the plain name the narrow-screen control uses, and an optional mark after the label. */
export type RailTab = { id: string; label: string; name: string; badge?: ReactNode };

type Selection = { active: number; cycle: number };

const STEP: Partial<Record<string, (index: number, last: number) => number>> = {
  ArrowDown: (index, last) => (index === last ? 0 : index + 1),
  ArrowUp: (index, last) => (index === 0 ? last : index - 1),
  Home: () => 0,
  End: (_, last) => last,
};

function RailList({ label, tabs, active, cycle, panel, tabId, onSelect, onAdvance }: { label: string; tabs: readonly RailTab[]; active: number; cycle: number; panel: string; tabId: (id: string) => string; onSelect: (index: number) => void; onAdvance: (event: AnimationEvent<HTMLElement>) => void }) {
  const list = useRef<HTMLDivElement>(null);
  const [hover, setHover] = useState<number | null>(null);
  const shown = hover ?? active;
  const step = (event: KeyboardEvent<HTMLDivElement>) => {
    const move = STEP[event.key];
    if (!move || event.altKey || event.ctrlKey || event.metaKey) return;
    event.preventDefault();
    const next = move(active, tabs.length - 1);
    onSelect(next);
    list.current?.querySelector<HTMLElement>(`[data-index="${next}"]`)?.focus();
  };
  return (
    <div ref={list} role="tablist" aria-orientation="vertical" aria-label={label} className="rail-list" style={{ '--i': shown } as CSSProperties} data-preview={shown === active ? undefined : ''} onKeyDown={step} onPointerLeave={() => setHover(null)}>
      <span className="rail-indicator" aria-hidden="true">
        <span className="rail-fill" data-cycle={cycle % 2 ? 'b' : 'a'} onAnimationEnd={onAdvance} />
      </span>
      {tabs.map((tab, index) => (
        <button
          key={tab.id}
          type="button"
          role="tab"
          id={tabId(tab.id)}
          data-index={index}
          aria-selected={index === active}
          aria-controls={panel}
          tabIndex={index === active ? 0 : -1}
          className="rail-tab"
          onClick={() => onSelect(index)}
          onPointerEnter={(event) => {
            if (event.pointerType !== 'touch') setHover(index);
          }}
        >
          <span className="rail-label" data-label={tab.label}>
            {tab.label}
          </span>
          {tab.badge}
        </button>
      ))}
    </div>
  );
}

/** A vertical list of choices beside one panel that stays put: a thin rail with one lime segment that slides to the chosen item (or to the one the pointer is on, as a preview), the panel's content following the choice. Below 768px the list gives way to the design system's `Segmented`, driving the same state. The segment's progress fill runs a CSS animation and the next item is chosen when it ends, so there is no timer: it pauses while the pointer or focus is inside, and under reduced motion it is not drawn and nothing advances. */
export function RailTabs({ label, tabs, style, children }: { label: string; tabs: readonly RailTab[]; style?: CSSProperties; children: (tab: RailTab) => ReactNode }) {
  const base = useId();
  const ready = useHydrated();
  const [{ active, cycle }, setSelection] = useState<Selection>({ active: 0, cycle: 0 });
  const panel = `${base}-panel`;
  const tabId = (id: string) => `${base}-rail-tab-${id}`;
  const current = tabs[active] ?? tabs[0]!;
  const select = (index: number) => setSelection((now) => (now.active === index ? now : { active: index, cycle: now.cycle + 1 }));
  const advance = (event: AnimationEvent<HTMLElement>) => {
    if (event.target !== event.currentTarget) return;
    setSelection((now) => ({ active: now.active === tabs.length - 1 ? 0 : now.active + 1, cycle: now.cycle + 1 }));
  };
  const ids = tabs.map((tab) => tab.id);
  return (
    <div className="rail-tabs" data-component="rail-tabs" data-ready={ready || undefined} style={style}>
      <RailList label={label} tabs={tabs} active={active} cycle={cycle} panel={panel} tabId={tabId} onSelect={select} onAdvance={advance} />
      <div className="rail-seg">
        <Segmented label={label} value={current.id} options={ids} names={Object.fromEntries(tabs.map((tab) => [tab.id, tab.name]))} onChange={(id) => select(ids.indexOf(id))} mono tabs ids={`${base}-seg`} panel={panel} />
      </div>
      <div role="tabpanel" id={panel} aria-labelledby={tabId(current.id)} className="rail-panel">
        {children(current)}
      </div>
    </div>
  );
}
