import { useCallback, useSyncExternalStore } from 'react';

const listeners = new Set<() => void>();

function subscribe(listener: () => void) {
  listeners.add(listener);
  window.addEventListener('popstate', listener);
  return () => {
    listeners.delete(listener);
    window.removeEventListener('popstate', listener);
  };
}

const read = () => window.location.search;
const readOnServer = () => '';

/** The query string of the address and a setter that replaces it in place. The server and the first client render see an empty query, so prerendered pages hydrate cleanly; the router is not told, so no route data is fetched again. */
export function useSearch(): [string, (search: string) => void] {
  const search = useSyncExternalStore(subscribe, read, readOnServer);
  const write = useCallback((next: string) => {
    if (next === window.location.search) return;
    const { pathname, hash } = window.location;
    window.history.replaceState(window.history.state, '', `${pathname}${next}${hash}`);
    for (const listener of listeners) listener();
  }, []);
  return [search, write];
}
