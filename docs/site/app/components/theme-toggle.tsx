import { Moon, Sun } from 'lucide-react';
import { useTheme } from 'next-themes';
import { useSyncExternalStore } from 'react';
import { flushSync } from 'react-dom';
import { iris } from '@/lib/iris';

const noop = () => () => {};

/** The theme switch: the new theme opens as an iris from the pointer. */
export function ThemeToggle({ label }: { label: string }) {
  const { resolvedTheme, setTheme } = useTheme();
  const mounted = useSyncExternalStore(noop, () => true, () => false);
  const current = mounted ? resolvedTheme : null;
  return (
    <button
      type="button"
      className="theme-toggle"
      aria-label={label}
      title={label}
      data-theme-toggle=""
      onClick={(event) => {
        const next = current === 'dark' ? 'light' : 'dark';
        iris(event.clientX || window.innerWidth / 2, event.clientY || window.innerHeight / 2, (done) => {
          flushSync(() => setTheme(next));
          done();
        });
      }}
    >
      <Sun aria-hidden="true" data-active={current === 'light' || undefined} />
      <Moon aria-hidden="true" data-active={current === 'dark' || undefined} />
    </button>
  );
}
