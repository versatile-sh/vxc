import { useState } from 'react';
import { Button, Clay, Command, Lines, Swap } from '@/kit';
import { clay } from '@/kit/clay-pieces';
import { Segmented } from '@/kit/segmented';
import { agentPrompt, agentPromptWords } from '@/lib/agent-prompt';
import type { HomeCopy } from '@/lib/home-copy';
import { prefix, type Lang } from '@/lib/i18n';
import { installCommand } from '@/lib/shared';

const COMMANDS = {
  go: installCommand,
  mise: 'mise use -g go:vxc.versatile.sh/cmd/vxc@latest',
  script: 'curl -fsSL vxc.versatile.sh/install | sh',
};
const WAYS = ['go', 'mise', 'script', 'agent'] as const;

/** The close of the page: the platypus beside the ways to install vxc, one command for each and a prompt for a coding agent. */
export function Install({ lang, words }: { lang: Lang; words: HomeCopy }) {
  const [way, setWay] = useState<(typeof WAYS)[number]>('go');
  const { install, close, start } = words;
  return (
    <section className="k-stage vxc-close" aria-labelledby="install">
      <Clay className="vxc-close-clay" piece={clay.platypus} lies />
      <div className="vxc-close-say">
        <h2 id="install">
          <Lines of={close.title} />
        </h2>
        <Segmented label={install.label} value={way} onChange={(next) => setWay(next as typeof way)} choices={WAYS.map((value) => ({ value, label: install[value] }))} />
        <Swap
          value={way}
          of={WAYS.map((value) => ({
            value,
            show:
              value === 'agent' ? (
                <Command text={agentPrompt(lang, 'both')} shown={agentPromptWords(lang).line} copy={install.copy} copied={install.copied} />
              ) : (
                <Command text={COMMANDS[value]} copy={install.copy} copied={install.copied} />
              ),
          }))}
        />
        <Button main size="large" href={`${prefix(lang)}/docs/guide/getting-started`}>
          {start}
        </Button>
      </div>
    </section>
  );
}
