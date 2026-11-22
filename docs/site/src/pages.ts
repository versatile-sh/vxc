import { Glob } from "bun";
import { readFileSync } from "node:fs";
import { join } from "node:path";

export type Page = { lang: "en" | "pt-br"; slug: string; url: string; title: string; description: string; body: string };

const MARKER = /^\{\/\* i18n-(meta|section):[0-9a-f]{12} \*\/\}\n?/gm;

/** Reads every content page with its URL, title, description and Markdown body. */
export function readPages(root: string): Page[] {
  const pages: Page[] = [];
  for (const file of [...new Glob("**/*.mdx").scanSync(root)].sort()) {
    const lang = file.endsWith(".pt-br.mdx") ? "pt-br" : "en";
    const slug = file.replace(/\.pt-br\.mdx$|\.mdx$/, "").replace(/(^|\/)index$/, "");
    const text = readFileSync(join(root, file), "utf8");
    const fm = /^---\n([\s\S]*?)\n---\n?/.exec(text);
    const field = (key: string) => {
      const m = new RegExp(`^${key}:\\s*(.*)$`, "m").exec(fm?.[1] ?? "");
      if (!m) return "";
      const v = m[1]!.trim();
      return v.startsWith('"') ? (JSON.parse(v) as string) : v;
    };
    const body = text.slice(fm?.[0].length ?? 0).replace(MARKER, "").replace(/\\([{}<>])/g, "$1").trim();
    pages.push({ lang, slug, url: `${lang === "en" ? "" : "/pt-br"}/docs${slug ? `/${slug}` : ""}`, title: field("title"), description: field("description"), body });
  }
  return pages;
}

/** The page as one Markdown document: title, description, body. */
export function markdown(page: Page): string {
  return `# ${page.title}\n\n> ${page.description}\n\n${page.body}\n`;
}
