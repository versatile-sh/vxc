import { useState } from 'react';

export function CopyCommand({ command, label, done }: { command: string; label: string; done: string }) {
  const [copied, setCopied] = useState(false);
  const copy = () => {
    void navigator.clipboard.writeText(command).then(() => {
      setCopied(true);
      window.setTimeout(() => setCopied(false), 1600);
    });
  };
  return (
    <div className="command">
      <code>
        <span className="prompt" aria-hidden="true">
          ${' '}
        </span>
        {command}
      </code>
      <button type="button" onClick={copy} data-copied={copied || undefined}>
        <span className="idle">{label}</span>
        <span className="done" aria-live="polite">
          {copied ? done : ''}
        </span>
        <span className="sizer" aria-hidden="true">
          {done}
        </span>
      </button>
    </div>
  );
}
