import { Moon, Sun } from 'lucide-react';
import { useTheme } from 'next-themes';
import { flushSync } from 'react-dom';
import { pointOf, revealSwap } from '@/lib/iris';

/** The theme switch: the new theme opens as an iris from the click; the thumb is one stable element that CSS slides and cross-fades from the theme class, so the swap never remounts it. */
export function ThemeToggle({ label }: { label: string }) {
  const { setTheme } = useTheme();
  return (
    <button
      type="button"
      className="theme-toggle bubble-word"
      aria-label={label}
      title={label}
      data-theme-toggle=""
      onClick={(event) => {
        const root = document.documentElement;
        const next = root.classList.contains('dark') ? 'light' : 'dark';
        revealSwap(pointOf(event.nativeEvent, event.currentTarget), () => {
          root.classList.remove('light', 'dark');
          root.classList.add(next);
          root.style.colorScheme = next;
          flushSync(() => setTheme(next));
        });
      }}
    >
      <Sun aria-hidden="true" />
      <Moon aria-hidden="true" />
      <span data-thumb="" aria-hidden="true">
        <Sun data-sun="" />
        <Moon data-moon="" />
      </span>
    </button>
  );
}
