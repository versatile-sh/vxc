import { useState } from 'react';
import { installCommand } from '@/lib/shared';
import { CopyCommand } from './copy';
import { Segmented } from './segmented';

type Method = 'go' | 'mise' | 'script' | 'brew';

const commands: Partial<Record<Method, string>> = {
  go: installCommand,
  mise: 'mise use -g go:vxc.versatile.sh/cmd/vxc@latest',
};

const methods: Method[] = ['go', 'mise', 'script', 'brew'];

/** The install methods as a segmented control: a copyable command for the ones that work, a plain note for the ones still coming. */
export function InstallTabs({ label, tabs, coming, copy, copied }: { label: string; tabs: Record<Method, string>; coming: string; copy: string; copied: string }) {
  const [method, setMethod] = useState<Method>('go');
  const [typed, setTyped] = useState(true);
  const command = commands[method];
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
      />
      <div role="tabpanel" aria-label={tabs[method]} className="install-panel" key={method}>
        {command ? <CopyCommand command={command} label={copy} done={copied} typed={typed} /> : <p className="install-coming bubble">{coming}</p>}
      </div>
    </div>
  );
}
