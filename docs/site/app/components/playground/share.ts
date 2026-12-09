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
