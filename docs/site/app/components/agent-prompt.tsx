import { Button, Icon } from '@/kit';
import { agentPrompt, agentPromptWords, type AgentScope } from '@/lib/agent-prompt';
import type { Lang } from '@/lib/i18n';
import { useCopy } from '@/lib/use-copy';
import './agent-prompt.css';

const LINK_HOLD_MS = 2000;

/** Copies the ready-to-paste prompt for a coding agent; the words swap in a fixed box, and a prompt the browser cannot copy is shown over the page to select by hand. */
export function AgentPromptButton({ lang, scope = 'both' }: { lang: Lang; scope?: AgentScope }) {
  const { button: label, copied } = agentPromptWords(lang);
  const prompt = agentPrompt(lang, scope);
  const { state, copy } = useCopy(prompt, LINK_HOLD_MS);
  return (
    <span className="agent-prompt-wrap">
      <Button onClick={copy} data-copied={state === 'copied' || undefined}>
        <span className="agent-prompt-words">
          <span className="idle">
            <Icon name="copy" />
            {label}
          </span>
          <span className="done">
            <Icon name="check" />
            {copied}
          </span>
        </span>
      </Button>
      <span className="k-hidden" role="status">
        {state === 'copied' ? copied : ''}
      </span>
      {state === 'failed' ? <textarea className="k-input agent-prompt-manual" readOnly rows={8} aria-label={label} value={prompt} onFocus={(event) => event.currentTarget.select()} /> : null}
    </span>
  );
}
