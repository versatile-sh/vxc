import { Link, type LinkProps } from 'react-router';
import { irisRadius } from '@/lib/iris';

const SAFETY_MS = 1500;

function open(event: React.MouseEvent<HTMLAnchorElement>) {
  const root = document.documentElement;
  const x = event.clientX || window.innerWidth / 2;
  const y = event.clientY || window.innerHeight / 2;
  root.style.setProperty('--iris-x', `${x}px`);
  root.style.setProperty('--iris-y', `${y}px`);
  root.style.setProperty('--iris-r', `${irisRadius(x, y, window.innerWidth, window.innerHeight)}px`);
  root.dataset.iris = '';
  const done = () => {
    delete root.dataset.iris;
    root.removeEventListener('animationend', done);
  };
  root.addEventListener('animationend', done);
  window.setTimeout(done, SAFETY_MS);
}

/** A link whose navigation opens as an iris from the point of the click; a plain navigation under reduced motion. */
export function IrisLink({ onClick, ...props }: LinkProps) {
  const reduced = typeof window !== 'undefined' && window.matchMedia('(prefers-reduced-motion: reduce)').matches;
  return (
    <Link
      {...props}
      viewTransition={!reduced}
      onClick={(event) => {
        onClick?.(event);
        if (!event.defaultPrevented && !reduced) open(event);
      }}
    />
  );
}
