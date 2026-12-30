import { useState } from 'react';
import { Button, Card, CopyButton } from '@/kit';
import { Segmented } from '@/kit/segmented';
import type { Lang } from '@/lib/i18n';
import { ui } from '@/lib/ui';
import { changed, type diffLines } from './diff';
import { startEngine, type FormatResult, type LintResult } from './engine';

type Props = {
  lang: Lang;
  mode: 'format' | 'lint';
  formatted: FormatResult | undefined;
  linted: LintResult | undefined;
  rows: ReturnType<typeof diffLines>;
  failed: boolean;
  onApply: (code: string) => void;
  onJump: (line: number, col: number) => void;
};

/** What the tool says about the code: the formatted text or its diff, the findings, or why there is nothing yet. */
export function ResultPane({ lang, mode, formatted, linted, rows, failed, onApply, onJump }: Props) {
  const t = ui[lang].playground;
  const [view, setView] = useState<'diff' | 'output'>('diff');
  const result = mode === 'format' ? formatted : linted;
  const differs = formatted && !formatted.err ? changed(rows) : 0;

  let status = '';
  if (failed) status = t.failed;
  else if (result?.err) status = t.syntaxError;
  else if (mode === 'format' && formatted) status = differs ? t.changed(differs) : t.formatted;
  else if (mode === 'lint' && linted) status = linted.findings.length ? t.findings(linted.findings.length) : t.none;
  const clean = Boolean(result && !result.err) && (mode === 'format' ? !differs : !linted?.findings.length);

  return (
    <Card className="pg-pane">
      <div className="pg-head">
        <p className="pg-status" role="status" data-clean={clean || undefined} data-bad={failed || result?.err ? true : undefined}>
          {status}
        </p>
        {mode === 'format' ? (
          <div className="pg-actions" data-idle={!formatted || formatted.err ? true : undefined}>
            <Segmented
              label={t.views}
              quiet
              value={view}
              choices={[
                { value: 'diff', label: t.diff },
                { value: 'output', label: t.output },
              ]}
              onChange={(next) => setView(next === 'output' ? 'output' : 'diff')}
            />
            <CopyButton text={formatted?.out ?? ''} label={t.copy} done={t.copied} />
            <Button main size="small" disabled={!differs} onClick={() => formatted && onApply(formatted.out)}>
              {t.apply}
            </Button>
          </div>
        ) : null}
      </div>
      <div className="pg-body">
        {failed ? (
          <div className="pg-state">
            <p>{t.failed}</p>
            <Button size="small" icon="arrows-clockwise" onClick={startEngine}>
              {t.retry}
            </Button>
          </div>
        ) : !result ? (
          <div className="pg-state">
            <p>{t.loading}</p>
          </div>
        ) : result.err ? (
          <button type="button" className="pg-error" onClick={() => onJump(result.line, result.col)}>
            <code>
              {result.line}:{result.col}
            </code>
            <span>{result.err}</span>
          </button>
        ) : mode === 'format' && formatted ? (
          view === 'diff' && differs ? (
            <pre className="pg-diff" tabIndex={0} aria-label={t.diff}>
              {rows.map((row, k) =>
                row.kind === 'gap' ? (
                  <span key={k} className="pg-gap">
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
            <pre className="pg-diff pg-plain" tabIndex={0} aria-label={t.output}>
              {formatted.out}
            </pre>
          )
        ) : linted ? (
          <ul className="pg-findings">
            {linted.findings.map((finding, k) => (
              <li key={k}>
                <button type="button" onClick={() => onJump(finding.line, finding.col)}>
                  <code className="pg-pos">
                    {finding.line}:{finding.col}
                  </code>
                  <code className="pg-rule">{finding.rule}</code>
                  <span className="pg-message">{finding.message}</span>
                </button>
              </li>
            ))}
          </ul>
        ) : null}
      </div>
    </Card>
  );
}
