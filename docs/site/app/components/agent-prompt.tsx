import { useId, useState } from 'react';
import { Check, ChevronDown, ChevronUp, Copy } from 'lucide-react';
import { agentPrompt, agentPromptWords, type AgentScope } from '@/lib/agent-prompt';
import type { Lang } from '@/lib/i18n';
import { button, iconButton, type ControlSize } from '@/lib/skin';
import { useCopy } from '@/lib/use-copy';

const LINK_HOLD_MS = 2000;
const BOX_HOLD_MS = 1600;

/** A quiet button for a page that has no install block: it copies the ready-to-paste prompt for a coding agent, the words swap for two seconds in a fixed box, and a prompt the browser cannot copy is shown over the page, never in the flow, to select by hand. */
export function AgentPromptButton({ lang, scope = 'both', size = 'sm' }: { lang: Lang; scope?: AgentScope; size?: ControlSize }) {
  const { button: label, copied } = agentPromptWords(lang);
  const prompt = agentPrompt(lang, scope);
  const { state, copy } = useCopy(prompt, LINK_HOLD_MS);
  return (
    <span className="agent-prompt-wrap">
      <button type="button" className={`${button({ variant: 'quiet', size })} swap`} onClick={copy} data-copied={state === 'copied' || undefined}>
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

/** The prompt for a coding agent inside the install block's command box: three lines with a fade, a toggle that shows it whole, and the one action that copies it; the box keeps its place and its width whichever state it is in. */
export function AgentPromptBox({ lang, scope = 'both', done }: { lang: Lang; scope?: AgentScope; done: string }) {
  const [open, setOpen] = useState(false);
  const text = useId();
  const { copy: label, copied, more, less } = agentPromptWords(lang);
  const prompt = agentPrompt(lang, scope);
  const { state, copy } = useCopy(prompt, BOX_HOLD_MS);
  return (
    <div className="command command-agent bubble" data-open={open || undefined}>
      <div className="agent-body">
        <div id={text} className="agent-text">
          {prompt}
        </div>
        <button type="button" className={`${iconButton({ size: 'xs' })} agent-more`} aria-expanded={open} aria-controls={text} aria-label={open ? less : more} onClick={() => setOpen(!open)}>
          {open ? <ChevronUp aria-hidden="true" /> : <ChevronDown aria-hidden="true" />}
        </button>
      </div>
      <button type="button" className={`${button({ variant: 'quiet', size: 'sm' })} swap`} onClick={copy} data-copied={state === 'copied' || undefined}>
        <span className="idle">{label}</span>
        <span className="done">{done}</span>
        <span className="sizer" aria-hidden="true">
          {done}
        </span>
      </button>
      <span className="sr-only" role="status">
        {state === 'copied' ? copied : ''}
      </span>
    </div>
  );
}
