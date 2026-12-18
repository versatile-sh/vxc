import { copyFileSync, globSync, mkdirSync, readFileSync, writeFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { createGetUrl, getSlugs } from "fumadocs-core/source";
import { dataPages } from "../src/data-pages";
import { installScript } from "../src/install";
import { markdown, readPages } from "../src/pages";
import { thirdPartyLicences } from "../src/third-party";

const site = "https://vxc.versatile.sh";
const out = join(import.meta.dir, "../build/client");
const pages = readPages(join(import.meta.dir, "../content/docs"));
const en = pages.filter((p) => p.lang === "en");

const getUrl = createGetUrl("/docs");
const expected = new Set(dataPages(join(import.meta.dir, "..")).map((path) => {
  const english = path.replace(/\.pt-br(\.mdx?)$/, "$1");
  const url = getUrl(getSlugs(english));
  return `${path === english ? "" : "pt-br/"}${url.slice(1)}/index.html`;
}));
const prerendered = globSync("**/*.html", { cwd: out }).filter((file) => file !== "__spa-fallback.html");
if (!prerendered.includes("index.html")) throw new Error("Missing prerendered home page");
for (const file of prerendered) {
  const html = readFileSync(join(out, file), "utf8");
  const head = html.slice(0, html.indexOf("</head>"));
  if (!/<title>\s*[^<\s][^<]*<\/title>/i.test(head)) throw new Error(`${file}: missing or empty title`);
  const translated = file.startsWith("pt-br/");
  if (/<meta\b(?=[^>]*\sname=["']robots["'])[^>]*\scontent=["'][^"']*\bnoindex\b/i.test(head) !== translated) throw new Error(`${file}: ${translated ? "a translated page must carry noindex" : "unexpected noindex"}`);
  if (/\shreflang=/i.test(head)) throw new Error(`${file}: unexpected hreflang alternate`);
  if (/\sdata-vxc-data=/.test(html) !== expected.delete(file)) throw new Error(`${file}: data-vxc-data disagrees with dataPages`);
}
if (expected.size) throw new Error(`Missing prerendered data pages: ${[...expected].join(", ")}`);

const fallback = readFileSync(join(out, "__spa-fallback.html"), "utf8");
for (const tag of ["<title>Page not found · vxc</title>", '<meta name="robots" content="noindex"/>']) {
  if (!fallback.includes(tag)) throw new Error(`__spa-fallback.html is missing ${tag}`);
}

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

const entries = ["", "/resources", "/sponsor", "/playground", ...en.map((p) => p.url)].map((path) => `<url><loc>${site}${path}</loc></url>`);
const listed = new Set(entries.map((entry) => /<loc>([^<]*)</.exec(entry)![1]!));
const built = new Set(prerendered.filter((file) => !file.startsWith("pt-br/")).map((file) => `${site}/${file.replace(/\/?index\.html$/, "")}`.replace(/\/$/, "")));
const unlisted = [...built].filter((loc) => !listed.has(loc));
const unbuilt = [...listed].filter((loc) => !built.has(loc));
if (unlisted.length || unbuilt.length) throw new Error(`sitemap.xml disagrees with the prerendered pages; not listed: ${unlisted.join(", ")}; not built: ${unbuilt.join(", ")}`);
writeFileSync(
  join(out, "sitemap.xml"),
  `<?xml version="1.0" encoding="UTF-8"?>\n<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">\n${entries.join("\n")}\n</urlset>\n`,
);
writeFileSync(join(out, "third-party-licences.txt"), thirdPartyLicences(join(import.meta.dir, "..")));
copyFileSync(installScript, join(out, "install"));
writeFileSync(join(out, "robots.txt"), `User-agent: *\nAllow: /\n\nSitemap: ${site}/sitemap.xml\n`);
console.log(`postbuild: ${pages.length} Markdown pages, llms.txt, llms-full.txt, sitemap.xml (${entries.length} URLs), robots.txt, third-party-licences.txt, install`);
