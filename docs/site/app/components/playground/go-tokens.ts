/** The kind of a piece of Go source, as the editor colours it; plain text is null. */
export type Kind = 'keyword' | 'string' | 'comment' | 'number' | 'type' | 'func' | null;

/** One run of source text and how it is coloured. */
export type Token = { text: string; kind: Kind };

const KEYWORDS = new Set(['break', 'case', 'chan', 'const', 'continue', 'default', 'defer', 'else', 'fallthrough', 'for', 'func', 'go', 'goto', 'if', 'import', 'interface', 'map', 'package', 'range', 'return', 'select', 'struct', 'switch', 'type', 'var']);

const TYPES = new Set(['any', 'bool', 'byte', 'comparable', 'complex64', 'complex128', 'error', 'float32', 'float64', 'int', 'int8', 'int16', 'int32', 'int64', 'rune', 'string', 'uint', 'uint8', 'uint16', 'uint32', 'uint64', 'uintptr', 'true', 'false', 'nil', 'iota']);

const LEXEME = /\/\/[^\n]*|\/\*[\s\S]*?(?:\*\/|$)|`[^`]*`?|"(?:\\.|[^"\\\n])*"?|'(?:\\.|[^'\\\n])*'?|\b(?:0[xXbBoO][\da-fA-F_]+|\d[\d_]*(?:\.\d[\d_]*)?(?:[eE][+-]?\d+)?i?)\b|[A-Za-z_]\w*(?=\s*\()|[A-Za-z_]\w*/g;

const kindOf = (text: string): Kind => {
  const first = text[0]!;
  if (text.startsWith('//') || text.startsWith('/*')) return 'comment';
  if (first === '"' || first === '`' || first === "'") return 'string';
  if (/\d/.test(first)) return 'number';
  if (KEYWORDS.has(text)) return 'keyword';
  if (TYPES.has(text)) return 'type';
  return null;
};

/** Splits Go source into coloured runs that join back to exactly the same text, with a lexer small enough to run on every keystroke. */
export function goTokens(source: string): Token[] {
  const tokens: Token[] = [];
  let at = 0;
  for (const match of source.matchAll(LEXEME)) {
    const start = match.index;
    if (start > at) tokens.push({ text: source.slice(at, start), kind: null });
    const text = match[0];
    const called = /^[A-Za-z_]\w*$/.test(text) && /^\s*\(/.test(source.slice(start + text.length));
    const kind = kindOf(text) ?? (called ? 'func' : null);
    tokens.push({ text, kind });
    at = start + text.length;
  }
  if (at < source.length) tokens.push({ text: source.slice(at), kind: null });
  return tokens;
}
