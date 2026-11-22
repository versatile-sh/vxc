import { Moon, Sun } from 'lucide-react';
import { useTheme } from 'next-themes';
import { useSyncExternalStore } from 'react';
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
        const root = document.documentElement;
        void iris(event.clientX || window.innerWidth / 2, event.clientY || window.innerHeight / 2, next === 'dark' ? '#0e1116' : '#f5f5f2', () => {
          root.classList.remove('light', 'dark');
          root.classList.add(next);
          root.style.colorScheme = next;
          setTheme(next);
        });
      }}
    >
      <Sun aria-hidden="true" data-active={current === 'light' || undefined} />
      <Moon aria-hidden="true" data-active={current === 'dark' || undefined} />
    </button>
  );
}
