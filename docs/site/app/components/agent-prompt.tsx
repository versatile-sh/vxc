import { useRef, useState } from 'react';
import { Check, Copy } from 'lucide-react';
import { agentPrompt, agentPromptWords, type AgentScope } from '@/lib/agent-prompt';
import type { Lang } from '@/lib/i18n';
import { button, type ControlSize } from '@/lib/skin';

const FEEDBACK_MS = 2000;

/** A dashed button that copies a ready-to-paste prompt for a coding agent; the words swap for two seconds in a fixed box, and a prompt the browser cannot copy is shown over the page, never in the flow, to select by hand. */
export function AgentPromptButton({ lang, scope = 'both', size = 'md' }: { lang: Lang; scope?: AgentScope; size?: ControlSize }) {
  const [state, setState] = useState<'idle' | 'copied' | 'manual'>('idle');
  const timer = useRef<number>(0);
  const { button: label, copied } = agentPromptWords(lang);
  const prompt = agentPrompt(lang, scope);
  const copy = () => {
    window.clearTimeout(timer.current);
    const write = typeof navigator !== 'undefined' && navigator.clipboard ? navigator.clipboard.writeText(prompt) : Promise.reject(new Error('no clipboard'));
    write.then(
      () => {
        setState('copied');
        timer.current = window.setTimeout(() => setState('idle'), FEEDBACK_MS);
      },
      () => setState('manual'),
    );
  };
  return (
    <span className="agent-prompt-wrap">
      <span className="agent-prompt-clip">
        <button type="button" className={`${button({ variant: 'dashed', size })} swap agent-prompt`} onClick={copy} data-copied={state === 'copied' || undefined}>
          <span className="idle">
            <Copy aria-hidden="true" />
            {label}
          </span>
          <span className="done">
            <Check aria-hidden="true" />
            {copied}
          </span>
          <span className="sizer" aria-hidden="true">
            <Check />
            {copied}
          </span>
        </button>
      </span>
      <span className="sr-only" role="status">
        {state === 'copied' ? copied : ''}
      </span>
      {state === 'manual' ? <textarea className="agent-prompt-manual bubble" readOnly rows={8} aria-label={label} value={prompt} onFocus={(event) => event.currentTarget.select()} /> : null}
    </span>
  );
}
