import { createHash } from "node:crypto";

export interface Section {
  /** Hash of the English text the translated section is marked with. */
  hash: string;
  text: string;
}

export interface Page {
  /** Frontmatter lines other than the titles and description, copied as they are. */
  rest: string[];
  meta: Section;
  sections: Section[];
}

const hash = (text: string) => createHash("sha256").update(text.trim()).digest("hex").slice(0, 12);
const marker = (kind: "meta" | "section", h: string) => `{/* i18n-${kind}:${h} */}`;
const MARKER = /^\{\/\* i18n-(meta|section):([0-9a-f]{12}) \*\/\}$/;

function frontmatter(source: string): { lines: string[]; body: string } {
  const m = /^---\n([\s\S]*?)\n---\n?/.exec(source);
  return m ? { lines: m[1]!.split("\n"), body: source.slice(m[0].length) } : { lines: [], body: source };
}

const TRANSLATED_KEYS = /^(title|seoTitle|description):/;

/** Cut a body at its headings (`#` to `###`), never inside a code fence. */
function cut(body: string): string[] {
  const out: string[] = [];
  let current: string[] = [];
  let fence: string | null = null;
  for (const line of body.split("\n")) {
    const f = /^\s*(```+|~~~+)/.exec(line);
    if (f) fence = fence === null ? f[1]! : line.trim().startsWith(fence) ? null : fence;
    if (fence === null && !f && /^#{1,3} /.test(line) && current.some((l) => l.trim())) {
      out.push(current.join("\n"));
      current = [];
    }
    current.push(line);
  }
  if (current.some((l) => l.trim())) out.push(current.join("\n"));
  return out.map((s) => s.trim());
}

/** Reads an English source page. */
export function readSource(source: string): Page {
  const { lines, body } = frontmatter(source);
  const meta = lines.filter((l) => TRANSLATED_KEYS.test(l)).join("\n");
  return {
    rest: lines.filter((l) => !TRANSLATED_KEYS.test(l)),
    meta: { hash: hash(meta), text: meta },
    sections: cut(body).map((text) => ({ hash: hash(text), text })),
  };
}

/** Reads a pt-BR page: each translated text by the hash of the English it came from. */
export function readTranslation(source: string): Map<string, string> {
  const { lines, body } = frontmatter(source);
  const done = new Map<string, string>();
  let key: string | null = null;
  let current: string[] = [];
  const close = () => {
    if (key) done.set(key, current.join("\n").trim());
    current = [];
  };
  for (const line of body.split("\n")) {
    const m = MARKER.exec(line.trim());
    if (!m) {
      current.push(line);
      continue;
    }
    close();
    key = m[2]!;
    if (m[1] === "meta") {
      done.set(key, lines.filter((l) => TRANSLATED_KEYS.test(l)).join("\n"));
      key = null;
    }
  }
  close();
  return done;
}

const content = (text: string) => text.split("\n").filter((l) => l.trim() && !/^#{1,6} /.test(l));

/** True when an English section has text under its heading and its translation has none. */
export function hollow(en: string, pt: string): boolean {
  return /^#{1,6} /.test(en) && content(en).length > 0 && content(pt).length === 0;
}

/** The sections of an English page that its pt-BR page lacks, has from an older text, or carries as a bare heading. */
export function pending(page: Page, done: Map<string, string>): Section[] {
  return [page.meta, ...page.sections].filter((s) => s.text && (!done.has(s.hash) || hollow(s.text, done.get(s.hash)!)));
}

/** The sections of an English page with no translation entry at all. */
function untranslated(page: Page, done: Map<string, string>): Section[] {
  return [page.meta, ...page.sections].filter((s) => s.text && !done.has(s.hash));
}

const PROTECTED = /(^|\n)((?:```+|~~~+)[\s\S]*?\n(?:```+|~~~+)[^\n]*|<[A-Z][\s\S]*?(?:\/>|<\/[A-Z][A-Za-z.]*>)[ \t]*(?=\n|$)|(?:import|export) [^\n]*)/g;

/** Take out what is not translated, leaving a numbered mark in its place. */
export function protect(text: string): { text: string; kept: string[] } {
  const kept: string[] = [];
  const out = text.replace(PROTECTED, (_, lead: string, block: string) => {
    kept.push(block);
    return `${lead}⟦${kept.length}⟧`;
  });
  return { text: out, kept };
}

/** Put back what `protect` took out. Throws when the translator lost or invented a mark. */
export function restore(text: string, kept: string[]): string {
  const seen = new Set<number>();
  const out = text.replace(/⟦(\d+)⟧/g, (_, n: string) => {
    const block = kept[Number(n) - 1];
    if (block === undefined) throw new Error(`the translation has a mark ⟦${n}⟧ that the original does not`);
    seen.add(Number(n));
    return block;
  });
  if (seen.size !== kept.length) throw new Error(`the translation lost ${kept.length - seen.size} of ${kept.length} marks (code blocks or components)`);
  return out;
}

/** Writes the pt-BR page: every section in source order, each marked with its hash. */
export function assemble(page: Page, done: Map<string, string>): string {
  const missing = untranslated(page, done);
  if (missing.length) throw new Error(`${missing.length} section(s) have no translation: ${missing.map((s) => s.hash).join(", ")}`);
  const meta = page.meta.text ? done.get(page.meta.hash)! : "";
  const head = [meta, ...page.rest].filter(Boolean).join("\n");
  const body = page.sections.map((s) => `${marker("section", s.hash)}\n\n${done.get(s.hash)}`).join("\n\n");
  return `${head ? `---\n${head}\n---\n\n` : ""}${page.meta.text ? `${marker("meta", page.meta.hash)}\n\n` : ""}${body}\n`;
}
