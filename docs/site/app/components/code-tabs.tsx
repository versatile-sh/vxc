import { CodeBlockTabsTrigger } from 'fumadocs-ui/components/codeblock';
import type { ComponentProps, ReactNode } from 'react';
import { Icon, type Drawing } from '@/kit';
import './code-tabs.css';

const kinds: [RegExp, Drawing, string][] = [
  [/\.go$/, 'code', 'Go'],
  [/\.(ya?ml)$/, 'sliders-horizontal', 'YAML'],
  [/\.toml$/, 'sliders-horizontal', 'TOML'],
  [/\.json$/, 'code', 'JSON'],
  [/\.(sh|bash)$|^(sh|bash|shell|terminal)$/i, 'terminal-window', 'Shell'],
  [/\.mod$|^go\.mod$/, 'code', 'go.mod'],
  [/\.md$/, 'file-text', 'Markdown'],
];

/** The icon and language label of a code tab, read from its file name. */
export function tabKind(name: string): { icon: Drawing; lang: string | null } {
  const hit = kinds.find(([re]) => re.test(name));
  return hit ? { icon: hit[1], lang: hit[2] } : { icon: 'file-text', lang: null };
}

const text = (node: ReactNode): string => (typeof node === 'string' || typeof node === 'number' ? String(node) : Array.isArray(node) ? node.map(text).join('') : '');

/** A code tab named after its file: a file-type icon, the name, and the language label shown at the right while the tab is open. */
export function CodeTabTrigger({ children, ...props }: ComponentProps<typeof CodeBlockTabsTrigger>) {
  const { icon, lang } = tabKind(text(children));
  return (
    <CodeBlockTabsTrigger {...props} className="code-tab">
      <Icon name={icon} />
      <span>{children}</span>
      {lang ? <span className="code-tab-lang" aria-hidden="true">{lang}</span> : null}
    </CodeBlockTabsTrigger>
  );
}
