import { useState } from 'react';
import { button } from '@/lib/skin';

/** A command with its copy button; typed, it types itself in once when the page opens, after the hero headline, as versatile.sh's hero bar does. */
export function CopyCommand({ command, label, done, typed = false }: { command: string; label: string; done: string; typed?: boolean }) {
  const [copied, setCopied] = useState(false);
  const copy = () => {
    void navigator.clipboard.writeText(command).then(() => {
      setCopied(true);
      window.setTimeout(() => setCopied(false), 1600);
    });
  };
  return (
    <div className="command bubble">
      <code>
        <span className="prompt" aria-hidden="true">
          ${' '}
        </span>
        {typed ? (
          <>
            <span className="sr-only">{command}</span>
            <span className="typed" aria-hidden="true" style={{ '--chars': command.length } as React.CSSProperties}>
              {[...command].map((char, index) => (
                <span key={index} className="typed-char" style={{ '--char': index } as React.CSSProperties}>
                  {char}
                </span>
              ))}
              <span className="typed-cursor" />
            </span>
          </>
        ) : (
          command
        )}
      </code>
      <button type="button" className={`${button({ variant: 'quiet', size: 'sm' })} swap`} onClick={copy} data-copied={copied || undefined}>
        <span className="idle">{label}</span>
        <span className="done">{done}</span>
        <span className="sizer" aria-hidden="true">
          {done}
        </span>
      </button>
      <span className="sr-only" role="status">
        {copied ? done : ''}
      </span>
    </div>
  );
}
