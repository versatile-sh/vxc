import type { ComponentProps } from 'react';
import { Link as RouterLink } from 'react-router';

/** The router link of the site: it loads the target route when the pointer or focus reaches it, so the click has nothing left to fetch. */
export function Link(props: ComponentProps<typeof RouterLink>) {
  return <RouterLink prefetch="intent" {...props} />;
}
