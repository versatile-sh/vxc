import { copyFileSync, mkdirSync, writeFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { installScript } from "../src/install";
import { markdown, readPages } from "../src/pages";
import { thirdPartyLicences } from "../src/third-party";

const site = "https://vxc.versatile.sh";
const out = join(import.meta.dir, "../build/client");
const pages = readPages(join(import.meta.dir, "../content/docs"));
const en = pages.filter((p) => p.lang === "en");

for (const page of pages) {
  const file = join(out, `${page.url}.md`);
  mkdirSync(dirname(file), { recursive: true });
  writeFileSync(file, markdown(page));
}

const section = (prefix: string) => en.filter((p) => p.url.startsWith(prefix));
const list = (items: typeof en) => items.map((p) => `- [${p.title}](${site}${p.url}.md): ${p.description}`).join("\n");
writeFileSync(
  join(out, "llms.txt"),
  [
    "# vxc",
    "",
    "> High-performance Go tools: lint and format in milliseconds. vxlint, the linter, and vxfmt, the formatter, ship. vxtest, the test runner, is in preview. Built by versatile.sh.",
    "",
    "Every page is also available as Markdown at its address plus `.md`. The whole English documentation in one file: " + `${site}/llms-full.txt`,
    "",
    "## Guide",
    "",
    list(section("/docs/guide").filter((p) => !p.url.startsWith("/docs/guide/linter/rules/"))),
    "",
    "## Rules",
    "",
    list(section("/docs/guide/linter/rules/")),
    "",
    "## Learn",
    "",
    list(section("/docs/learn")),
    "",
    "## Contribute",
    "",
    list(section("/docs/contribute")),
    "",
  ].join("\n"),
);
writeFileSync(join(out, "llms-full.txt"), en.map((p) => `${markdown(p)}\nSource: ${site}${p.url}\n`).join("\n---\n\n"));

const pairs = new Map<string, Set<string>>();
for (const p of pages) {
  const key = p.url.replace(/^\/pt-br/, "");
  pairs.set(key, (pairs.get(key) ?? new Set()).add(p.lang));
}
const both = new Set(["en", "pt-br"]);
const entries = [["", both] as const, ["/resources", both] as const, ["/sponsor", both] as const, ...pairs].flatMap(([path, langs]) =>
  [...langs].map((lang) => {
    const loc = `${site}${lang === "en" ? "" : "/pt-br"}${path}` || site;
    const alt = ["en", "pt-br"].map((l) => `<xhtml:link rel="alternate" hreflang="${l === "en" ? "en" : "pt-BR"}" href="${site}${l === "en" ? "" : "/pt-br"}${path}"/>`).join("");
    return `<url><loc>${loc}</loc>${alt}</url>`;
  }),
);
writeFileSync(
  join(out, "sitemap.xml"),
  `<?xml version="1.0" encoding="UTF-8"?>\n<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9" xmlns:xhtml="http://www.w3.org/1999/xhtml">\n${entries.join("\n")}\n</urlset>\n`,
);
writeFileSync(join(out, "third-party-licences.txt"), thirdPartyLicences(join(import.meta.dir, "..")));
copyFileSync(installScript, join(out, "install"));
writeFileSync(join(out, "robots.txt"), `User-agent: *\nAllow: /\n\nSitemap: ${site}/sitemap.xml\n`);
console.log(`postbuild: ${pages.length} Markdown pages, llms.txt, llms-full.txt, sitemap.xml (${entries.length} URLs), robots.txt, third-party-licences.txt, install`);
