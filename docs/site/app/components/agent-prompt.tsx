import { Check, Copy } from 'lucide-react';
import { agentPrompt, agentPromptWords, type AgentScope } from '@/lib/agent-prompt';
import type { Lang } from '@/lib/i18n';
import { button, type ControlSize } from '@/lib/skin';
import { useCopy } from '@/lib/use-copy';

const LINK_HOLD_MS = 2000;

/** The call to action of a tool page's hero: a lime button that copies the ready-to-paste prompt for a coding agent, the words swap for two seconds in a fixed box, and a prompt the browser cannot copy is shown over the page, never in the flow, to select by hand. */
export function AgentPromptButton({ lang, scope = 'both', size = 'lg' }: { lang: Lang; scope?: AgentScope; size?: ControlSize }) {
  const { button: label, copied } = agentPromptWords(lang);
  const prompt = agentPrompt(lang, scope);
  const { state, copy } = useCopy(prompt, LINK_HOLD_MS);
  return (
    <span className="agent-prompt-wrap">
      <button type="button" className={`${button({ variant: 'accent', size })} swap`} onClick={copy} data-copied={state === 'copied' || undefined}>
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
      <span className="sr-only" role="status">
        {state === 'copied' ? copied : ''}
      </span>
      {state === 'failed' ? <textarea className="agent-prompt-manual bubble" readOnly rows={8} aria-label={label} value={prompt} onFocus={(event) => event.currentTarget.select()} /> : null}
    </span>
  );
}
