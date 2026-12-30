import { useCallback, useMemo, useState, useSyncExternalStore } from 'react';

export type Shared = { code: string; mode: 'format' | 'lint'; simplify: boolean; fumpt: boolean; imports: boolean; rules?: string[] };

function toBase64(text: string): string {
  const bytes = new TextEncoder().encode(text);
  let binary = '';
  for (const byte of bytes) binary += String.fromCharCode(byte);
  return btoa(binary).replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/, '');
}

function fromBase64(text: string): string {
  const binary = atob(text.replace(/-/g, '+').replace(/_/g, '/'));
  return new TextDecoder().decode(Uint8Array.from(binary, (char) => char.charCodeAt(0)));
}

/** Encodes the playground state as the URL fragment that restores it. */
export function encode(state: Shared): string {
  return `#s=${toBase64(JSON.stringify(state))}`;
}

/** Reads a state from a URL fragment, or undefined when it holds none or is damaged. */
export function decode(hash: string): Shared | undefined {
  const match = /^#s=([\w-]+)$/.exec(hash);
  if (!match) return undefined;
  try {
    const value = JSON.parse(fromBase64(match[1]!)) as Partial<Shared>;
    if (typeof value.code !== 'string') return undefined;
    return {
      code: value.code,
      mode: value.mode === 'lint' ? 'lint' : 'format',
      simplify: value.simplify !== false,
      fumpt: value.fumpt !== false,
      imports: value.imports !== false,
      rules: Array.isArray(value.rules) ? value.rules.filter((rule): rule is string => typeof rule === 'string') : undefined,
    };
  } catch {
    return undefined;
  }
}

const never = () => () => {};

/** The playground state: what the reader typed, else what the URL fragment restores, else `start`. The server and the first client render see no fragment. */
export function useShared(start: Shared): [Shared, (patch: Partial<Shared>) => void] {
  const hash = useSyncExternalStore(never, () => window.location.hash, () => '');
  const [edited, setEdited] = useState<Shared>();
  const restored = useMemo(() => decode(hash), [hash]);
  const set = useCallback((patch: Partial<Shared>) => setEdited((current) => ({ ...(current ?? restored ?? start), ...patch })), [restored, start]);
  return [edited ?? restored ?? start, set];
}
