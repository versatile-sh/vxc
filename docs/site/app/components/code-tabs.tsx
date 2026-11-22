import { CodeBlockTabsTrigger } from 'fumadocs-ui/components/codeblock';
import { File, FileCode, FileCog, FileJson, Terminal } from 'lucide-react';
import type { ComponentProps, ReactNode } from 'react';

const kinds: [RegExp, typeof File, string][] = [
  [/\.go$/, FileCode, 'Go'],
  [/\.(ya?ml)$/, FileCog, 'YAML'],
  [/\.toml$/, FileCog, 'TOML'],
  [/\.json$/, FileJson, 'JSON'],
  [/\.(sh|bash)$|^(sh|bash|shell|terminal)$/i, Terminal, 'Shell'],
  [/\.mod$|^go\.mod$/, FileCode, 'go.mod'],
  [/\.md$/, File, 'Markdown'],
];

/** The icon and language label of a code tab, read from its file name. */
export function tabKind(name: string): { Icon: typeof File; lang: string | null } {
  const hit = kinds.find(([re]) => re.test(name));
  return hit ? { Icon: hit[1], lang: hit[2] } : { Icon: File, lang: null };
}

const text = (node: ReactNode): string => (typeof node === 'string' || typeof node === 'number' ? String(node) : Array.isArray(node) ? node.map(text).join('') : '');

/** A code tab named after its file: a file-type icon, the name, and the language label shown at the right while the tab is open. */
export function CodeTabTrigger({ children, ...props }: ComponentProps<typeof CodeBlockTabsTrigger>) {
  const { Icon, lang } = tabKind(text(children));
  return (
    <CodeBlockTabsTrigger {...props} className="code-tab">
      <Icon aria-hidden="true" />
      <span>{children}</span>
      {lang ? <span className="code-tab-lang" aria-hidden="true">{lang}</span> : null}
    </CodeBlockTabsTrigger>
  );
}
