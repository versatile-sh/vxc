import { useId, useState } from 'react';
import type { Lang } from '@/lib/i18n';
import { installCommand } from '@/lib/shared';
import { AgentPromptBox } from './agent-prompt';
import { CopyCommand } from './copy';
import { Segmented } from './segmented';

type Method = 'go' | 'mise' | 'script' | 'brew' | 'agent';

const commands: Partial<Record<Method, string>> = {
  go: installCommand,
  mise: 'mise use -g go:vxc.versatile.sh/cmd/vxc@latest',
};

const methods: Method[] = ['go', 'mise', 'script', 'brew', 'agent'];

/** The install methods as a segmented control: a copyable command for the ones that work, a plain note for the ones still coming, and the prompt for a coding agent as the last choice. Every panel sits in the one cell of a grid, so the block is as tall as the tallest panel and switching tabs moves nothing; the panels that are not chosen are hidden and inert. */
export function InstallTabs({ lang, label, tabs, coming, copy, copied }: { lang: Lang; label: string; tabs: Record<Method, string>; coming: string; copy: string; copied: string }) {
  const [method, setMethod] = useState<Method>('go');
  const [typed, setTyped] = useState(true);
  const ids = useId();
  return (
    <div className="install">
      <Segmented
        label={label}
        value={method}
        options={methods}
        names={tabs}
        onChange={(next) => {
          setTyped(false);
          setMethod(next);
        }}
        tabs
        ids={ids}
      />
      <div className="install-panels">
        {methods.map((name) => {
          const on = name === method;
          const command = commands[name];
          return (
            <div key={name} role="tabpanel" id={`${ids}-panel-${name}`} aria-labelledby={`${ids}-tab-${name}`} className="install-panel" data-on={on || undefined} aria-hidden={on ? undefined : true} inert={!on}>
              {name === 'agent' ? (
                <AgentPromptBox key={on ? 'chosen' : 'resting'} lang={lang} done={copied} />
              ) : command ? (
                <CopyCommand command={command} label={copy} done={copied} typed={typed && name === 'go'} />
              ) : (
                <p className="install-coming command bubble">{coming}</p>
              )}
            </div>
          );
        })}
      </div>
    </div>
  );
}
