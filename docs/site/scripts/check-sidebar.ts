import { Glob } from "bun";
import { existsSync, readFileSync } from "node:fs";
import { join } from "node:path";

const root = join(import.meta.dir, "../build/client");
const text = (html: string) => html.replace(/<[^>]+>/g, "").replace(/&amp;/g, "&").replace(/&#x27;/g, "'").trim();
const problems: string[] = [];
let pages = 0;

for (const file of [...new Glob("docs/**/index.html").scanSync(root), ...new Glob("pt-br/docs/**/index.html").scanSync(root)]) {
  const html = readFileSync(join(root, file), "utf8");
  const start = html.indexOf('id="nd-sidebar"');
  if (start < 0) {
    problems.push(`${file}: no sidebar`);
    continue;
  }
  pages++;
  const side = html.slice(start, html.indexOf("</aside>", start));
  const links = [...side.matchAll(/<a[^>]*href="([^"]+)"[^>]*>([\s\S]*?)<\/a>/g)].map(([, href, inner]) => ({ href: href!, label: text(inner!) })).filter((l) => l.href.startsWith("/docs") || l.href.startsWith("/pt-br/docs"));
  const seen = new Map<string, number>();
  for (const l of links) seen.set(l.label, (seen.get(l.label) ?? 0) + 1);
  for (const [label, n] of seen) if (n > 1) problems.push(`${file}: "${label}" appears ${n} times in the sidebar`);
  const hrefs = new Set<string>();
  for (const l of links) {
    if (hrefs.has(l.href)) problems.push(`${file}: ${l.href} is linked twice in the sidebar`);
    hrefs.add(l.href);
    if (!existsSync(join(root, l.href, "index.html"))) problems.push(`${file}: sidebar link ${l.href} leads to no page`);
  }
}

for (const p of problems) console.error(p);
console.log(`${pages} sidebars checked, ${problems.length} problems`);
process.exit(problems.length || !pages ? 1 : 0);
