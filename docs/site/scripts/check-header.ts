import { readFileSync } from "node:fs";
import { join } from "node:path";

const root = join(import.meta.dir, "../build/client");
const pages = ["docs/guide/index.html", "docs/guide/linter/quickstart/index.html", "playground/index.html", "resources/index.html", "pt-br/docs/guide/index.html", "pt-br/playground/index.html"];

function header(file: string): string {
  const html = readFileSync(join(root, file), "utf8");
  const start = html.search(/<header[^>]*class="k-header/);
  if (start < 0) throw new Error(`${file}: no site header`);
  return html
    .slice(start, html.indexOf("</header>", start))
    .replace(/<header[^>]*>/, "<header>")
    .replace(/ aria-current="[^"]*"| style="--at:[^"]*"/g, "")
    .replace(/<button[^>]*k-docs-menu[\s\S]*?<\/button>/, "")
    .replace(/href="[^"]*"/g, "href");
}

const byLang = (lang: string) => pages.filter((p) => (lang === "en") === !p.startsWith("pt-br/"));
const problems: string[] = [];
for (const lang of ["en", "pt-br"]) {
  const [first, ...rest] = byLang(lang);
  const reference = header(first!);
  for (const page of rest) if (header(page) !== reference) problems.push(`${page}: its header differs from ${first}'s`);
}
for (const p of problems) console.error(p);
console.log(`${pages.length} headers compared, ${problems.length} differ`);
process.exit(problems.length ? 1 : 0);
