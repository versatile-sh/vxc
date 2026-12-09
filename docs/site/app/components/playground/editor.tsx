import { useMemo, useRef, type KeyboardEvent, type Ref } from 'react';
import { goTokens } from './go-tokens';

export type Mark = 'finding' | 'error';

type EditorProps = {
  value: string;
  label: string;
  marks: Map<number, Mark>;
  onChange: (value: string) => void;
  area: Ref<HTMLTextAreaElement>;
};

/** A textarea over a syntax-coloured copy of its Go text, with a line-number gutter that marks the lines holding a finding or an error. */
export function Editor({ value, label, marks, onChange, area }: EditorProps) {
  const gutter = useRef<HTMLDivElement>(null);
  const paint = useRef<HTMLPreElement>(null);
  const tokens = useMemo(() => goTokens(value), [value]);
  const leave = useRef(false);
  const count = value.split('\n').length;

  const onKeyDown = (event: KeyboardEvent<HTMLTextAreaElement>) => {
    if (event.key === 'Escape') {
      leave.current = true;
      return;
    }
    if (event.key !== 'Tab' || event.shiftKey || event.ctrlKey || event.metaKey || event.altKey) return;
    if (leave.current) {
      leave.current = false;
      return;
    }
    event.preventDefault();
    const target = event.currentTarget;
    target.setRangeText('\t', target.selectionStart, target.selectionEnd, 'end');
    onChange(target.value);
  };

  return (
    <div className="pg-editor">
      <div className="pg-gutter" ref={gutter} aria-hidden="true">
        {Array.from({ length: count }, (_, k) => (
          <span key={k} data-mark={marks.get(k + 1)}>
            {k + 1}
          </span>
        ))}
      </div>
      <div className="pg-stack">
        <pre className="pg-paint" ref={paint} aria-hidden="true">
          {tokens.map((token, k) => (token.kind ? <span key={k} data-tok={token.kind}>{token.text}</span> : token.text))}
          {'\n'}
        </pre>
      <textarea
        ref={area}
        className="pg-code"
        aria-label={label}
        value={value}
        wrap="off"
        spellCheck={false}
        autoCapitalize="off"
        autoCorrect="off"
        onChange={(event) => onChange(event.target.value)}
        onKeyDown={onKeyDown}
        onBlur={() => {
          leave.current = false;
        }}
        onScroll={(event) => {
          const { scrollTop, scrollLeft } = event.currentTarget;
          if (gutter.current) gutter.current.scrollTop = scrollTop;
          if (paint.current) paint.current.style.translate = `${-scrollLeft}px ${-scrollTop}px`;
        }}
      />
      </div>
    </div>
  );
}

/** The index in text of a 1-based line and rune column, as a textarea selection counts it. */
export function indexOf(text: string, line: number, col: number): number {
  let start = 0;
  for (let k = 1; k < line; k++) {
    const next = text.indexOf('\n', start);
    if (next < 0) return text.length;
    start = next + 1;
  }
  let index = start;
  for (let runes = 1; runes < col && index < text.length && text[index] !== '\n'; runes++) index += String.fromCodePoint(text.codePointAt(index)!).length;
  return index;
}
