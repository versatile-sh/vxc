import { copyFileSync, globSync, mkdirSync, readFileSync, writeFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { i18n, prefix, translationsListed } from "../app/lib/i18n";
import { addressOf, languagesAt } from "../app/lib/seo";
import { dataPages, docsFiles } from "../src/data-pages";
import { readDates } from "../src/dates";
import { member } from "../src/family";
import { llmsFull, llmsTxt, robotsTxt, sitemapXml } from "../src/find";
import { guide } from "../src/guide";
import { installScript } from "../src/install";
import { markdown, readPages } from "../src/pages";
import { thirdPartyLicences } from "../src/third-party";

const site = member("vxc").url;
const root = join(import.meta.dir, "..");
const out = join(root, "build/client");
const pages = readPages(join(root, "content/docs"));
const en = pages.filter((p) => p.lang === "en");

const results = new Set(dataPages(root));
const expected = new Set([...docsFiles(root)].filter(({ path }) => results.has(path)).map(({ url }) => `${url.slice(1)}/index.html`));
const prerendered = globSync("**/*.html", { cwd: out }).filter((file) => file !== "__spa-fallback.html");
if (!prerendered.includes("index.html")) throw new Error("Missing prerendered home page");
const unlisted = (file: string) => !translationsListed && file.startsWith("pt-br/");
for (const file of prerendered) {
  const html = readFileSync(join(out, file), "utf8");
  const head = html.slice(0, html.indexOf("</head>"));
  if (!/<title>\s*[^<\s][^<]*<\/title>/i.test(head)) throw new Error(`${file}: missing or empty title`);
  const hidden = unlisted(file);
  if (/<meta\b(?=[^>]*\sname=["']robots["'])[^>]*\scontent=["'][^"']*\bnoindex\b/i.test(head) !== hidden) throw new Error(`${file}: ${hidden ? "a translated page must carry noindex" : "unexpected noindex"}`);
  if (/\shreflang=/i.test(head) !== translationsListed) throw new Error(`${file}: ${translationsListed ? "missing" : "unexpected"} hreflang alternate`);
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

const dates = readDates(root);
const paths = ["", "/resources", "/sponsor", "/playground", ...en.map((p) => p.url)];
const everywhere = i18n.languages.flatMap((lang) => paths.map((path) => ({ lang, path, updated: dates[`${prefix(lang)}${path}` || "/"]?.updated ?? "" })));
const undated = everywhere.filter(({ updated }) => !updated).map(({ lang, path }) => addressOf(lang, path));
if (undated.length) throw new Error(`content-dates.json has no day for ${undated.join(", ")}; run "bun run dates"`);

const entries = everywhere.filter(({ lang }) => translationsListed || lang === i18n.defaultLanguage).map(({ lang, path, updated }) => ({ url: addressOf(lang, path), updated, languages: languagesAt(path) }));
const listed = new Set(entries.map(({ url }) => url));
const built = new Set(prerendered.filter((file) => !unlisted(file)).map((file) => new URL(file.replace(/\/?index\.html$/, ""), `${site}/`).href));
const forgotten = [...built].filter((url) => !listed.has(url));
const unbuilt = [...listed].filter((url) => !built.has(url));
if (forgotten.length || unbuilt.length) throw new Error(`sitemap.xml disagrees with the prerendered pages; not listed: ${forgotten.join(", ")}; not built: ${unbuilt.join(", ")}`);

const rules = "/docs/guide/linter/rules/";
const section = (title: string, own: typeof en) => ({ title, pages: own.map((page) => ({ title: page.title, url: `${site}${page.url}.md`, about: page.description })) });
const sections = [
  section("Guide", en.filter(({ url }) => url.startsWith("/docs/guide") && !url.startsWith(rules))),
  section("Rules", en.filter(({ url }) => url.startsWith(rules))),
  section("Learn", en.filter(({ url }) => url.startsWith("/docs/learn"))),
  section("Contribute", en.filter(({ url }) => url.startsWith("/docs/contribute"))),
];

writeFileSync(join(out, "sitemap.xml"), sitemapXml(entries));
writeFileSync(join(out, "robots.txt"), robotsTxt(site));
writeFileSync(join(out, "llms.txt"), llmsTxt({ ...guide, sections }));
writeFileSync(join(out, "llms-full.txt"), llmsFull(en.map((page) => ({ url: `${site}${page.url}`, text: markdown(page) }))));
writeFileSync(join(out, "third-party-licences.txt"), thirdPartyLicences(root));
copyFileSync(installScript, join(out, "install"));
console.log(`postbuild: ${pages.length} Markdown pages, llms.txt, llms-full.txt, sitemap.xml (${entries.length} URLs), robots.txt, third-party-licences.txt, install`);
