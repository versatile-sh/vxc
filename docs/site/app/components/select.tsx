import { useEffect, useId, useRef, useState, type KeyboardEvent } from 'react';
import { Check, ChevronDown } from 'lucide-react';

/** One choice of a Select: its value, the short text the closed control shows, and the full text and detail the open list shows. */
export type SelectOption<T extends string> = { value: T; short: string; label?: string; detail?: string };

type SelectProps<T extends string> = { label: string; value: T; options: readonly SelectOption<T>[]; onChange: (value: T) => void; hideLabel?: boolean };

/** A labelled choice from a list: a bubble field that shows the short text, opening a listbox of the full texts; arrows, Home, End, type-ahead, Enter and Escape work as in a native select. */
export function Select<T extends string>({ label, value, options, onChange, hideLabel = false }: SelectProps<T>) {
  const uid = useId();
  const [open, setOpen] = useState(false);
  const [active, setActive] = useState(() => Math.max(0, options.findIndex((o) => o.value === value)));
  const box = useRef<HTMLDivElement>(null);
  const trigger = useRef<HTMLButtonElement>(null);
  const list = useRef<HTMLUListElement>(null);
  const typed = useRef({ text: '', at: 0 });
  const current = options.find((o) => o.value === value) ?? options[0];

  useEffect(() => {
    if (!open) return;
    const close = (event: PointerEvent) => {
      if (!box.current?.contains(event.target as Node)) setOpen(false);
    };
    document.addEventListener('pointerdown', close);
    return () => document.removeEventListener('pointerdown', close);
  }, [open]);

  useEffect(() => {
    if (open) list.current?.querySelector<HTMLElement>(`[data-index="${active}"]`)?.scrollIntoView({ block: 'nearest' });
  }, [open, active]);

  const show = () => {
    setActive(Math.max(0, options.findIndex((o) => o.value === value)));
    setOpen(true);
  };
  const choose = (index: number) => {
    const option = options[index];
    if (option) onChange(option.value);
    setOpen(false);
    trigger.current?.focus();
  };
  const seek = (key: string) => {
    const now = Date.now();
    typed.current = { text: now - typed.current.at > 600 ? key : typed.current.text + key, at: now };
    const text = typed.current.text.toLowerCase();
    const found = options.findIndex((o) => (o.label ?? o.short).toLowerCase().startsWith(text));
    if (found >= 0) setActive(found);
    return found;
  };
  const onKey = (event: KeyboardEvent) => {
    const last = options.length - 1;
    const move = (index: number) => {
      event.preventDefault();
      if (!open) show();
      setActive(Math.min(last, Math.max(0, index)));
    };
    switch (event.key) {
      case 'ArrowDown':
        return open ? move(active + 1) : move(Math.max(0, options.findIndex((o) => o.value === value)));
      case 'ArrowUp':
        return open ? move(active - 1) : move(Math.max(0, options.findIndex((o) => o.value === value)));
      case 'Home':
        return move(0);
      case 'End':
        return move(last);
      case 'Enter':
      case ' ':
        event.preventDefault();
        return open ? choose(active) : show();
      case 'Escape':
        if (open) {
          event.preventDefault();
          setOpen(false);
        }
        return;
      case 'Tab':
        if (open) choose(active);
        return;
      default:
        if (event.key.length === 1 && !event.metaKey && !event.ctrlKey) {
          const found = seek(event.key);
          if (!open && found >= 0) onChange(options[found]!.value);
        }
    }
  };

  return (
    <div className="field select" ref={box} data-open={open || undefined}>
      <span id={`${uid}-label`} className={hideLabel ? 'sr-only' : 'field-label'}>
        {label}
      </span>
      <div className="field-box">
        <button
          ref={trigger}
          type="button"
          className="field-control bubble select-trigger"
          role="combobox"
          aria-haspopup="listbox"
          aria-expanded={open}
          aria-controls={`${uid}-list`}
          aria-labelledby={`${uid}-label ${uid}-value`}
          aria-activedescendant={open ? `${uid}-${active}` : undefined}
          onClick={() => (open ? setOpen(false) : show())}
          onKeyDown={onKey}
        >
          <span id={`${uid}-value`} className="select-value">
            {current?.short}
          </span>
        </button>
        <ChevronDown className="field-chevron" aria-hidden="true" />
        <ul ref={list} id={`${uid}-list`} className="select-list bubble" role="listbox" aria-labelledby={`${uid}-label`} hidden={!open}>
          {options.map((option, index) => (
            <li
              key={option.value}
              id={`${uid}-${index}`}
              data-index={index}
              role="option"
              aria-selected={option.value === value}
              data-active={index === active || undefined}
              onPointerMove={() => setActive(index)}
              onPointerDown={(event) => event.preventDefault()}
              onClick={() => choose(index)}
            >
              <span className="select-option-text">{option.label ?? option.short}</span>
              {option.detail ? <span className="select-option-detail">{option.detail}</span> : null}
              <Check className="select-check" aria-hidden="true" />
            </li>
          ))}
        </ul>
      </div>
    </div>
  );
}
