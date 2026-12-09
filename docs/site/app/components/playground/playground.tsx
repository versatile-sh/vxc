import { useDeferredValue, useEffect, useMemo, useRef, useState } from 'react';
import { Check, Copy, Link2 } from 'lucide-react';
import { Band } from '@/components/band';
import { Segmented } from '@/components/segmented';
import { Select } from '@/components/select';
import { Tooltip } from '@/components/tooltip';
import { prefix, type Lang } from '@/lib/i18n';
import { badge, button } from '@/lib/skin';
import { ui } from '@/lib/ui';
import { changed, diffLines } from './diff';
import { Editor, indexOf, type Mark } from './editor';
import { loadEngine, type Engine } from './engine';
import { examples } from './examples';
import { decode, encode, type Shared } from './share';
import './playground.css';

const start: Shared = { code: examples[0]!.code, mode: 'format', simplify: true, fumpt: true, imports: true };
const categoryOrder = ['correctness', 'suspicious', 'style', 'perf', 'restriction', 'pedantic'];
const modes = ['format', 'lint'] as const;
const views = ['diff', 'output'] as const;
const passes = ['simplify', 'fumpt', 'imports'] as const;

function useFlash(): [boolean, () => void] {
  const [on, setOn] = useState(false);
  return [
    on,
    () => {
      setOn(true);
      window.setTimeout(() => setOn(false), 1600);
    },
  ];
}

/** The playground: a Go editor beside the result of vxfmt or vxlint, both running as WebAssembly in the page; its state lives in the URL fragment so a link restores it. */
export default function Playground({ lang }: { lang: Lang }) {
  const t = ui[lang].playground;
  const [engine, setEngine] = useState<Engine>();
  const [failed, setFailed] = useState(false);
  const [attempt, setAttempt] = useState(0);
  const [state, setState] = useState<Shared>(start);
  const [example, setExample] = useState(examples[0]!.id);
  const [view, setView] = useState<(typeof views)[number]>('diff');
  const [copied, flashCopied] = useFlash();
  const [linked, flashLinked] = useFlash();
  const area = useRef<HTMLTextAreaElement>(null);

  useEffect(() => {
    const shared = decode(window.location.hash);
    if (shared) setState(shared);
  }, []);

  useEffect(() => {
    setFailed(false);
    loadEngine().then(setEngine, () => setFailed(true));
  }, [attempt]);

  useEffect(() => {
    const timer = window.setTimeout(() => window.history.replaceState(null, '', `${window.location.pathname}${window.location.search}${encode(state)}`), 300);
    return () => window.clearTimeout(timer);
  }, [state]);

  const code = useDeferredValue(state.code);
  const enabled = state.rules ?? engine?.rules.filter((rule) => rule.default).map((rule) => rule.name) ?? [];

  const formatted = useMemo(() => engine?.format(code, { simplify: state.simplify, fumpt: state.fumpt, imports: state.imports }), [engine, code, state.simplify, state.fumpt, state.imports]);
  const rows = useMemo(() => (formatted && !formatted.err ? diffLines(code, formatted.out) : []), [formatted, code]);
  const linted = useMemo(() => (engine && state.mode === 'lint' ? engine.lint(code, enabled) : undefined), [engine, state.mode, code, enabled.join(',')]);

  const marks = new Map<number, Mark>();
  if (state.mode === 'lint' && linted) {
    for (const finding of linted.findings) marks.set(finding.line, 'finding');
    if (linted.err) marks.set(linted.line, 'error');
  } else if (formatted?.err) marks.set(formatted.line, 'error');

  const set = (patch: Partial<Shared>) => setState((current) => ({ ...current, ...patch }));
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
  const toggle = (name: string) => set({ rules: enabled.includes(name) ? enabled.filter((rule) => rule !== name) : [...enabled, name] });
  const copyText = (text: string, flash: () => void) => void navigator.clipboard.writeText(text).then(flash);

  const byCategory = categoryOrder.map((category) => ({ category, items: engine?.rules.filter((rule) => rule.category === category) ?? [] })).filter((group) => group.items.length);
  const toolNames = { format: 'vxfmt', lint: 'vxlint' };
  const viewNames = { diff: t.diff, output: t.output };

  return (
    <Band id="playground" labelledBy="playground-title">
      <h2 id="playground-title" className="sr-only">
        {t.title}
      </h2>
      <div className="pg">
        <div className="pg-bar">
          <Segmented label={t.mode} value={state.mode} options={modes} names={toolNames} onChange={(mode) => set({ mode })} mono tabs panel="pg-result" />
          <div className="pg-example">
            <Select label={t.examples} value={example} options={examples.map((item) => ({ value: item.id, short: t.exampleNames[item.id] ?? item.id }))} onChange={pick} />
          </div>
          <button type="button" className={button({ variant: 'secondary', size: 'sm' })} onClick={() => copyText(window.location.href, flashLinked)}>
            {linked ? <Check aria-hidden="true" /> : <Link2 aria-hidden="true" />}
            <span aria-live="polite">{linked ? t.shared : t.share}</span>
          </button>
        </div>

        <div className="pg-split">
          <section className="pg-pane bubble" aria-label={t.editor}>
            <Editor value={state.code} label={t.editor} marks={marks} onChange={(next) => set({ code: next })} area={area} />
          </section>

          <section id="pg-result" className="pg-pane pg-result bubble" role="tabpanel" aria-live="polite">
            {failed ? (
              <div className="pg-state">
                <p>{t.failed}</p>
                <button type="button" className={button({ variant: 'secondary', size: 'sm' })} onClick={() => setAttempt((n) => n + 1)}>
                  {t.retry}
                </button>
              </div>
            ) : !engine ? (
              <div className="pg-state" role="status">
                <span className="pg-spinner round" aria-hidden="true" />
                <p>{t.loading}</p>
              </div>
            ) : state.mode === 'format' ? (
              <>
                <fieldset className="pg-options">
                  <legend>{t.optionsLabel}</legend>
                  {passes.map((key) => (
                    <Tooltip key={key} text={t.options[key].hint}>
                      {(describedBy) => (
                        <label aria-describedby={describedBy}>
                          <input type="checkbox" checked={state[key]} onChange={(event) => set({ [key]: event.target.checked })} />
                          <code>{t.options[key].name}</code>
                        </label>
                      )}
                    </Tooltip>
                  ))}
                </fieldset>
                {formatted?.err ? (
                  <button type="button" className="pg-error keycap" onClick={() => jump(formatted.line, formatted.col)}>
                    <strong>{t.syntaxError}</strong>
                    <code>
                      {formatted.line}:{formatted.col}
                    </code>
                    <span>{formatted.err}</span>
                  </button>
                ) : formatted ? (
                  <>
                    <div className="pg-head">
                      <p className="pg-status" data-clean={!changed(rows) || undefined}>
                        {changed(rows) ? t.changed(changed(rows)) : t.formatted}
                      </p>
                      <Segmented label={t.views} value={view} options={views} names={viewNames} onChange={setView} attached />
                      <button type="button" className={button({ variant: 'secondary', size: 'sm' })} onClick={() => copyText(formatted.out, flashCopied)}>
                        {copied ? <Check aria-hidden="true" /> : <Copy aria-hidden="true" />}
                        {copied ? t.copied : t.copy}
                      </button>
                      <button type="button" className={button({ variant: 'primary', size: 'sm' })} disabled={!changed(rows)} onClick={() => set({ code: formatted.out })}>
                        {t.apply}
                      </button>
                    </div>
                    {view === 'diff' ? (
                      <pre className="pg-diff keycap" tabIndex={0}>
                        {rows.map((row, k) =>
                          row.kind === 'gap' ? (
                            <span key={k} className="pg-gap" data-kind="gap">
                              {t.unchanged(Number(row.text))}
                            </span>
                          ) : (
                            <span key={k} data-kind={row.kind}>
                              <i aria-hidden="true">{row.kind === 'add' ? '+' : row.kind === 'del' ? '-' : ' '}</i>
                              {row.text || ' '}
                            </span>
                          ),
                        )}
                      </pre>
                    ) : (
                      <pre className="pg-diff pg-plain keycap" tabIndex={0}>
                        {formatted.out}
                      </pre>
                    )}
                  </>
                ) : null}
              </>
            ) : (
              <>
                {linted?.err ? (
                  <button type="button" className="pg-error keycap" onClick={() => jump(linted.line, linted.col)}>
                    <strong>{t.syntaxError}</strong>
                    <code>
                      {linted.line}:{linted.col}
                    </code>
                    <span>{linted.err}</span>
                  </button>
                ) : linted ? (
                  <>
                    <div className="pg-head">
                      <p className="pg-status" data-clean={!linted.findings.length || undefined}>
                        {linted.findings.length ? t.findings(linted.findings.length) : t.none}
                      </p>
                    </div>
                    <ul className="pg-findings">
                      {linted.findings.map((finding, k) => (
                        <li key={k}>
                          <button type="button" className="keycap" onClick={() => jump(finding.line, finding.col)}>
                            <code className="pg-pos">
                              {finding.line}:{finding.col}
                            </code>
                            <span className="pg-rule">{finding.rule}</span>
                            <span className="pg-message">{finding.message}</span>
                          </button>
                        </li>
                      ))}
                    </ul>
                  </>
                ) : null}
                <div className="pg-rules">
                  <h3>{t.rulesTitle}</h3>
                  <p>{t.rulesLead}</p>
                  {byCategory.map((group) => (
                    <fieldset key={group.category}>
                      <legend>{t.categories[group.category] ?? group.category}</legend>
                      {group.items.map((rule) => (
                        <Tooltip key={rule.name} text={rule.summary}>
                          {(describedBy) => (
                            <label aria-describedby={describedBy}>
                              <input type="checkbox" checked={enabled.includes(rule.name)} onChange={() => toggle(rule.name)} />
                              <a href={`${prefix(lang)}/docs/guide/linter/rules/${rule.name}`}>{rule.name}</a>
                              {rule.default ? null : <span className={badge('outline')}>{t.optIn}</span>}
                            </label>
                          )}
                        </Tooltip>
                      ))}
                    </fieldset>
                  ))}
                  <p className="pg-only">{t.rulesOnly}</p>
                </div>
              </>
            )}
          </section>
        </div>
        <p className="pg-note">
          {t.private} {t.size}
        </p>
      </div>
    </Band>
  );
}
