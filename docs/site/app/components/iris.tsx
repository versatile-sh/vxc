import { Link, useNavigate, type LinkProps } from 'react-router';
import { iris } from '@/lib/iris';

/** A link whose navigation opens as an iris from the point of the click; a plain navigation where unsupported or under reduced motion. */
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
        iris(event.clientX || window.innerWidth / 2, event.clientY || window.innerHeight / 2, () => void navigate(to));
      }}
    />
  );
}
