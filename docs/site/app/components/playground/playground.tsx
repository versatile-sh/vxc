import { useCallback, useDeferredValue, useEffect, useMemo, useRef, useState } from 'react';
import { Card, Clay } from '@/kit';
import { clay } from '@/kit/clay-pieces';
import type { Lang } from '@/lib/i18n';
import { ui } from '@/lib/ui';
import { diffLines } from './diff';
import { Editor, indexOf, type Mark } from './editor';
import { useEngine } from './engine';
import { examples } from './examples';
import { ResultPane } from './result-pane';
import { RulesPanel } from './rules-panel';
import { encode, useShared, type Shared } from './share';
import { Toolbar } from './toolbar';
import './playground.css';

const start: Shared = { code: examples[0]!.code, mode: 'format', simplify: true, fumpt: true, imports: true };

/** The playground: a Go editor beside the result of vxfmt or vxlint, both running as WebAssembly in the page; its state lives in the URL fragment so a link restores it. */
export default function Playground({ lang }: { lang: Lang }) {
  const t = ui[lang].playground;
  const { engine, failed } = useEngine();
  const [state, set] = useShared(start);
  const [example, setExample] = useState(examples[0]!.id);
  const address = typeof window === 'undefined' ? '' : `${window.location.origin}${window.location.pathname}${window.location.search}${encode(state)}`;
  const area = useRef<HTMLTextAreaElement>(null);

  useEffect(
    function writeStateToAddress() {
      const timer = window.setTimeout(() => window.history.replaceState(null, '', `${window.location.pathname}${window.location.search}${encode(state)}`), 300);
      return () => window.clearTimeout(timer);
    },
    [state],
  );

  const code = useDeferredValue(state.code);
  const enabled = useMemo(() => state.rules ?? engine?.rules.filter((rule) => rule.default).map((rule) => rule.name) ?? [], [state.rules, engine]);

  const formatted = useMemo(() => engine?.format(code, { simplify: state.simplify, fumpt: state.fumpt, imports: state.imports }), [engine, code, state.simplify, state.fumpt, state.imports]);
  const rows = useMemo(() => (formatted && !formatted.err ? diffLines(code, formatted.out) : []), [formatted, code]);
  const linted = useMemo(() => (engine && state.mode === 'lint' ? engine.lint(code, enabled) : undefined), [engine, state.mode, code, enabled]);

  const marks = new Map<number, Mark>();
  if (state.mode === 'lint' && linted) {
    for (const finding of linted.findings) marks.set(finding.line, 'finding');
    if (linted.err) marks.set(linted.line, 'error');
  } else if (formatted?.err) marks.set(formatted.line, 'error');

  const jump = (line: number, col: number) => {
    const el = area.current;
    if (!el || line < 1) return;
    const at = indexOf(el.value, line, col);
    el.focus();
    el.setSelectionRange(at, at);
    const lineHeight = parseFloat(getComputedStyle(el).lineHeight);
    el.scrollTop = Math.max(0, (line - 1) * lineHeight - el.clientHeight / 3);
  };
  const pick = (id: string) => {
    const found = examples.find((item) => item.id === id);
    if (!found) return;
    setExample(id);
    set({ code: found.code, mode: found.mode, rules: found.rules });
  };
  const toggle = useCallback((name: string) => set({ rules: enabled.includes(name) ? enabled.filter((rule) => rule !== name) : [...enabled, name] }), [set, enabled]);

  return (
    <section id="playground" className="pg" aria-label={t.title}>
      <Toolbar lang={lang} state={state} address={address} example={example} onExample={pick} onChange={set} />

      <div className="pg-split">
        <Card className="pg-pane pg-source" role="group" aria-label={t.editor}>
          <div className="pg-head">
            <p className="pg-title">{t.editor}</p>
          </div>
          <Editor value={state.code} label={t.editor} marks={marks} onChange={(next) => set({ code: next })} area={area} />
        </Card>

        <ResultPane lang={lang} mode={state.mode} formatted={formatted} linted={linted} rows={rows} failed={failed} onApply={(out) => set({ code: out })} onJump={jump} />
      </div>

      <div className="pg-foot">
        <Clay piece={clay.gearsTiny} size="4rem" />
        <p className="pg-note">
          {t.private} {t.size}
        </p>
      </div>

      {state.mode === 'lint' ? <RulesPanel lang={lang} rules={engine?.rules} enabled={enabled} onToggle={toggle} /> : null}
    </section>
  );
}
