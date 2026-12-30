import { Glob } from "bun";
import { readFileSync } from "node:fs";
import { join } from "node:path";
import { outsideFences } from "./markdown";
import { searchWordsOf } from "./search-words";
import { isHiddenFile } from "./visibility";

export type Page = { lang: "en" | "pt-br"; slug: string; url: string; title: string; description: string; body: string };

const MARKER = /^\{\/\* i18n-(meta|section):[0-9a-f]{12} \*\/\}\n?/gm;

/** Reads every content page with its URL, title, description and Markdown body. */
export function readPages(root: string): Page[] {
  const pages: Page[] = [];
  for (const file of [...new Glob("**/*.mdx").scanSync(root)].sort()) {
    const lang = file.endsWith(".pt-br.mdx") ? "pt-br" : "en";
    const slug = file.replace(/\.pt-br\.mdx$|\.mdx$/, "").replace(/(^|\/)index$/, "");
    const text = readFileSync(join(root, file), "utf8");
    if (isHiddenFile(readFileSync(join(root, file.replace(/\.pt-br\.mdx$/, ".mdx")), "utf8"))) continue;
    const fm = /^---\n([\s\S]*?)\n---\n?/.exec(text);
    const field = (key: string) => {
      const line = (fm?.[1] ?? "").split("\n").find((l) => l.startsWith(`${key}:`));
      if (!line) return "";
      const v = line.slice(key.length + 1).trim();
      return v.startsWith('"') ? (JSON.parse(v) as string) : v;
    };
    const body = text.slice(fm?.[0].length ?? 0).replace(MARKER, "").replace(/\\([{}<>])/g, "$1").trim();
    const url = `${lang === "en" ? "" : "/pt-br"}/docs${slug ? `/${slug}` : ""}`;
    pages.push({ lang, slug, url, title: field("title"), description: searchWordsOf(url).description ?? field("description"), body });
  }
  return pages;
}

/** The page as one Markdown document: title, description, body. */
export function markdown(page: Page): string {
  const body = outsideFences(page.body, (line) => line.replace(/^(#{1,6} .+?)[ \t]+\[#[\w-]+\][ \t]*$/, "$1"));
  return `# ${page.title}\n\n> ${page.description}\n\n${body}\n`;
}
