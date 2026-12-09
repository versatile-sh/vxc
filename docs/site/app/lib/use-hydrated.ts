import { useSyncExternalStore } from 'react';

const never = () => () => {};

/** False while the page renders on the server and during hydration, true once it runs in the browser: for markup that may differ after hydration without a mismatch, and without an effect that sets state. */
export function useHydrated(): boolean {
  return useSyncExternalStore(never, () => true, () => false);
}
