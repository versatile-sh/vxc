import { Link, useNavigate, type LinkProps } from 'react-router';
import { iris, nextNavigation } from '@/lib/iris';

/** A link whose navigation opens with a circle growing from the point of the click; a plain navigation under reduced motion. */
export function IrisLink({ onClick, to, ...props }: LinkProps) {
  const navigate = useNavigate();
  return (
    <Link
      {...props}
      to={to}
      onClick={(event) => {
        onClick?.(event);
        if (event.defaultPrevented || event.button !== 0 || event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) return;
        event.preventDefault();
        const color = getComputedStyle(document.body).backgroundColor;
        void iris(event.clientX || window.innerWidth / 2, event.clientY || window.innerHeight / 2, color, async () => {
          const settled = nextNavigation();
          void navigate(to);
          await settled;
        });
      }}
    />
  );
}
