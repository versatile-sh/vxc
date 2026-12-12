import { existsSync, mkdirSync, readFileSync, readdirSync, rmSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { spawnSync } from "node:child_process";
import { escapeMdx, neutralNames, rewriteLinks, stripComments, stripTitle } from "../src/markdown";
import { hiddenTools } from "../src/visibility";
import { withoutBenchName } from "../src/hidden-names";
import { assemble, readSource, readTranslation, type Page } from "../src/i18n";
import labels from "./changes-labels.json";

export type Lang = "en" | "pt-br";
export type Fragment = { file: string; section: string; en: string; pt: string };
export type Snapshot = { changelog: string; en: string; pt: string };

const repo = join(import.meta.dir, "../../..");
const contentDocs = join(import.meta.dir, "../content/docs/guide");
const partials = join(import.meta.dir, "../content/partials");
const fragmentsDir = join(repo, "changes");
const enPage = join(contentDocs, "releases.mdx");
const ptPage = join(contentDocs, "releases.pt-br.mdx");
const KIND = ["Added", "Changed", "Deprecated", "Removed", "Fixed", "Security"];
export const SECTIONS = ["Added", "Changed", "Removed", "Fixed"];
export const PT: Record<string, string> = labels.sections;
const UNRELEASED_PT = `## ${labels.unreleased}`;

/** Reads one fragment: `section` front matter, then the `## en` and `## pt-br` bodies. */
export function parseFragment(file: string, text: string): Fragment {
  const m = /^---\nsection: (\w+)\n---\n\n## en\n([\s\S]*?)\n## pt-br\n([\s\S]*)$/.exec(text);
  if (!m || !SECTIONS.includes(m[1]!)) throw new Error(`${file}: front matter section must be ${SECTIONS.join(", ")}, then the "## en" and "## pt-br" bodies`);
  const en = m[2]!.trim();
  const pt = m[3]!.trim();
  if (!en || !pt) throw new Error(`${file}: the en and pt-br bodies must not be empty`);
  return { file, section: m[1]!, en, pt };
}

/** Every fragment of the repository, by file name. */
export function readFragments(dir = fragmentsDir): Fragment[] {
  if (!existsSync(dir)) return [];
  return readdirSync(dir)
    .filter((f) => f.endsWith(".md") && f !== "README.md")
    .sort()
    .map((f) => parseFragment(`changes/${f}`, readFileSync(join(dir, f), "utf8")));
}

const hiddenNames = hiddenTools.join("|");
const lastOfList = new RegExp(`,\\s*(\`?\\w+\`?)\\s+(and|e|or|ou)\\s+\`?(${hiddenNames})\`?(?![\\w'-])`, "g");
const inList = new RegExp(`(,|\\s(?:and|e|or|ou))\\s+\`?(${hiddenNames})\`?(?![\\w'-])`, "g");

/** Takes a hidden tool out of the lists of a fragment and drops a bullet that still names it. */
export function withoutHidden(text: string): string {
  const named = new RegExp(`\\b(${hiddenNames})\\b`, "i");
  const items = text.split(/\n(?=- )/).map((item) => item.replace(lastOfList, " $2 $1").replace(inList, ""));
  return items.filter((item) => !named.test(item)).join("\n");
}

const prose = (text: string) => escapeMdx(rewriteLinks(stripComments(neutralNames(withoutHidden(text))), "CHANGELOG.md"));
const partialPath = (lang: Lang) => `../../partials/changes.${lang}.mdx`;
const includeBlock = (lang: Lang) => `import Changes from "${partialPath(lang)}";\n\n<Changes />`;

/** The fragments of one language as the Unreleased block of the releases page. */
export function partial(fragments: Fragment[], lang: Lang): string {
  const text = (f: Fragment) => prose(lang === "en" ? f.en : f.pt);
  const blocks = SECTIONS.flatMap((s) => {
    const items = fragments.filter((f) => f.section === s);
    return items.length ? [`**${lang === "en" ? s : PT[s]}**`, items.map(text).join("\n\n")] : [];
  });
  return blocks.length ? `${blocks.join("\n\n")}\n` : "";
}

/** Writes the two partials the releases pages import; gitignored, rebuilt before each build. */
export function writePartials(fragments = readFragments()): void {
  mkdirSync(partials, { recursive: true });
  for (const lang of ["en", "pt-br"] as const) writeFileSync(join(partials, `changes.${lang}.mdx`), partial(fragments, lang));
}

/** The English releases page generated from CHANGELOG.md, its Unreleased block importing the partial. */
export function releasesPage(changelog: string): string {
  const processed = neutralNames(stripTitle(changelog)).replace(/^\[[^\]]+\]: \S+$/gm, "").replace(/^## \[([^\]]+)\]/gm, "## $1");
  return escapeMdx(rewriteLinks(stripComments(processed), "CHANGELOG.md")).replace(/^## Unreleased$/m, `## Unreleased\n\n${includeBlock("en")}`);
}

function unreleased(changelog: string): string {
  const start = changelog.indexOf("## [Unreleased]");
  if (start < 0) return "";
  const end = changelog.indexOf("\n## [", start + 1);
  return changelog.slice(start, end < 0 ? undefined : end);
}

const versions = (changelog: string) => [...changelog.matchAll(/^## \[(?!Unreleased\])([^\]]+)\]/gm)].map((m) => m[1]!);

function chunks(body: string): { name: string; body: string }[] {
  return body.split(/^### /m).slice(1).map((part) => {
    const end = part.indexOf("\n");
    return { name: part.slice(0, end).trim(), body: part.slice(end + 1).trim() };
  });
}

/** Moves the Unreleased entries and the fragments under `## [version] - date`, leaving Unreleased empty. */
export function fold(changelog: string, fragments: Fragment[], version: string, date: string): string {
  const block = unreleased(changelog);
  if (!block) throw new Error("CHANGELOG.md has no Unreleased section");
  const out = chunks(block.replace(/^## \[Unreleased\]\n?/, ""));
  for (const section of KIND) {
    const items = fragments.filter((f) => f.section === section).map((f) => f.en);
    if (!items.length) continue;
    let last = -1;
    out.forEach((c, i) => {
      if (c.name === section) last = i;
    });
    if (last < 0) out.push({ name: section, body: items.join("\n\n") });
    else out[last] = { name: section, body: [out[last]!.body, ...items].join("\n\n") };
  }
  if (!out.length) throw new Error("nothing to release: no fragment and no Unreleased entry");
  const body = out.map((c) => `### ${c.name}\n\n${c.body}`).join("\n\n");
  return changelog.replace(block, () => `## [Unreleased]\n\n## [${version}] - ${date}\n\n${body}\n\n`);
}

/** The pt-BR translations of the Unreleased categories of an English page, by heading. */
function legacyTranslations(page: Page, done: Map<string, string>): Map<string, string> {
  const out = new Map<string, string>();
  let inUnreleased = false;
  for (const s of page.sections) {
    if (/^## Unreleased\b/.test(s.text)) inUnreleased = true;
    else if (/^## /.test(s.text)) inUnreleased = false;
    const heading = /^### (\S+)/.exec(s.text)?.[1];
    if (inUnreleased && heading && done.has(s.hash)) out.set(heading, done.get(s.hash)!);
  }
  return out;
}

/** The pt-BR page for a new English page; only a release (`folding`) derives the new version's categories from the fragments.
 * Any other new section is a bare heading that `i18n check` lists until translated. */
export function translate(oldEn: string, oldPt: string, newEn: string, fragments: Fragment[], folding = false): string {
  const done = readTranslation(oldPt);
  const legacy = legacyTranslations(readSource(oldEn), done);
  const source = readSource(newEn);
  let inUnreleased = false;
  let versions = 0;
  for (const s of [source.meta, ...source.sections]) {
    if (/^## /.test(s.text)) {
      inUnreleased = /^## Unreleased\b/.test(s.text);
      if (!inUnreleased) versions++;
    }
    if (!s.text || done.has(s.hash)) continue;
    const heading = /^### (\S+)/.exec(s.text)?.[1];
    if (/^## Unreleased\b/.test(s.text)) done.set(s.hash, s.text.replace("## Unreleased", UNRELEASED_PT).replace("changes.en.mdx", "changes.pt-br.mdx"));
    else if (heading && KIND.includes(heading)) {
      const released = folding && !inUnreleased && versions === 1;
      const mine = released ? fragments.filter((f) => f.section === heading).map((f) => prose(f.pt)) : [];
      done.set(s.hash, [(released ? legacy.get(heading) : undefined) ?? `### ${PT[heading]}`, ...mine].join("\n\n"));
    } else if (/^## \d/.test(s.text)) done.set(s.hash, s.text);
    else throw new Error(`no pt-BR rule for the section "${s.text.split("\n")[0]}"`);
  }
  return assemble(source, done);
}

/** Writes both releases pages from a CHANGELOG.md text, translating what is new. */
export function syncPages(changelog: string, fragments = readFragments(), folding = false): void {
  const oldEn = readFileSync(enPage, "utf8");
  const en = `${/^---\n[\s\S]*?\n---\n/.exec(oldEn)![0]}\n${releasesPage(changelog).trim()}\n`;
  writeFileSync(ptPage, translate(oldEn, readFileSync(ptPage, "utf8"), en, fragments, folding));
  writeFileSync(enPage, en);
}

const INCLUDE = /^(import Changes from "[^"]+";|<Changes \/>)$/;
const MARKER = /^\{\/\* i18n-(meta|section):[0-9a-f]{12} \*\/\}$/;
const normalize = (text: string) => text.split("\n").map((l) => l.trim()).filter((l) => l && !INCLUDE.test(l) && !MARKER.test(l)).join("\n");
const FIX = "add a fragment changes/<issue>-<topic>.md instead (see CONTRIBUTING.md, Changelog)";

const lines = (text: string) => normalize(text).split("\n");

/** True when head only lost, or rewrote the way the generator does, lines of base that name a hidden tool. */
function sameOrHidden(base: string, head: string, lang: Lang): boolean {
  if (normalize(base) === normalize(head)) return true;
  const named = new RegExp(`\\b(${hiddenNames})\\b`, "i");
  const pool = lines(head);
  const take = (line: string): boolean => {
    const i = pool.indexOf(line);
    if (i >= 0) pool.splice(i, 1);
    return i >= 0;
  };
  for (const line of lines(base)) {
    if (take(line)) continue;
    if (!named.test(line)) return false;
    for (const rewrite of [withoutBenchName(line, lang), withoutHidden(line).trim()]) if (rewrite && take(rewrite)) break;
  }
  return pool.length === 0;
}

/** The rules of the changelog gate: what a diff may change, given the base and head snapshots. */
export function violations(base: Snapshot, head: Snapshot): string[] {
  const [had, has] = [versions(base.changelog), versions(head.changelog)];
  if (has.some((v) => !had.includes(v))) return [];
  const out: string[] = [];
  const entries = (changelog: string) => unreleased(changelog).replace(/^\[[^\]]+\]: \S+$/gm, "").trim();
  if (entries(base.changelog) !== entries(head.changelog)) out.push(`CHANGELOG.md: the Unreleased section changed; ${FIX}`);
  // a rewrite that drops a version regenerates both pages; the Unreleased section is still the fragments' to change
  if (had.some((v) => !has.includes(v))) return out;
  if (!sameOrHidden(base.en, head.en, "en")) out.push(`docs/site/content/docs/guide/releases.mdx is generated; ${FIX}`);
  if (!sameOrHidden(base.pt, head.pt, "pt-br")) out.push(`docs/site/content/docs/guide/releases.pt-br.mdx is generated; ${FIX}`);
  return out;
}

/** The vxtest contract files: the flag snapshot and every JSON Schema of an output. */
export const CONTRACT = /^(test\/app\/testdata\/flags\.golden|docs\/vxtest\.[\w.-]+\.schema\.json)$/;
const FRAGMENT = /^changes\/(?!README\.md$)[^/]+\.md$/;

/** The vxtest contract files a diff touched without adding a changes/ fragment; `diff` lines are the `git diff --name-status` rows (`M\tpath`, `R100\told\tnew`), and a rename touches both of its paths. */
export function contractViolations(diff: string[]): string[] {
  const rows = diff.map((l) => l.split("\t")).map(([status, ...paths]) => ({ status: status ?? "", paths }));
  const touched = rows.flatMap((r) => r.paths).filter((f) => CONTRACT.test(f));
  const added = rows.some((r) => /^[AC]/.test(r.status) && r.paths.some((f) => FRAGMENT.test(f)));
  if (!touched.length || added) return [];
  return [`${[...new Set(touched)].join(", ")}: a flag snapshot or a schema file changed; ${FIX}`];
}

/** The rows of `git diff --name-status` output. */
export function parseChangedFiles(output: string): string[] {
  return output.split("\n").filter(Boolean);
}

function changedFiles(base: string): string[] {
  const r = spawnSync("git", ["diff", "--name-status", `${base}...HEAD`], { cwd: repo, encoding: "utf8" });
  if (r.status !== 0) throw new Error(`git diff ${base}...HEAD: ${r.stderr.trim()}`);
  return parseChangedFiles(r.stdout);
}

function gitShow(rev: string, path: string): string {
  const r = spawnSync("git", ["show", `${rev}:${path}`], { cwd: repo, encoding: "utf8" });
  if (r.status !== 0) throw new Error(`git show ${rev}:${path}: ${r.stderr.trim()}`);
  return r.stdout;
}

function currentSnapshot(): Snapshot {
  return { changelog: readFileSync(join(repo, "CHANGELOG.md"), "utf8"), en: readFileSync(enPage, "utf8"), pt: readFileSync(ptPage, "utf8") };
}

function mergeBase(): string {
  const r = spawnSync("git", ["merge-base", "HEAD", "origin/main"], { cwd: repo, encoding: "utf8" });
  if (r.status !== 0) throw new Error("no merge base with origin/main: fetch origin first");
  return r.stdout.trim();
}

function fail(message: string): never {
  console.error(message);
  process.exit(1);
}

if (import.meta.main) {
  const [command, ...args] = process.argv.slice(2);
  if (command === "partials") writePartials();
  else if (command === "check") {
    readFragments();
    const base = args[0] ?? mergeBase();
    const baseSnapshot: Snapshot = { changelog: gitShow(base, "CHANGELOG.md"), en: gitShow(base, "docs/site/content/docs/guide/releases.mdx"), pt: gitShow(base, "docs/site/content/docs/guide/releases.pt-br.mdx") };
    const found = [...violations(baseSnapshot, currentSnapshot()), ...contractViolations(changedFiles(base))];
    if (found.length) fail(found.join("\n"));
  } else if (command === "release" && args.length === 2) {
    const changelogPath = join(repo, "CHANGELOG.md");
    const fragments = readFragments();
    const next = fold(readFileSync(changelogPath, "utf8"), fragments, args[0]!, args[1]!);
    syncPages(next, fragments, true);
    writeFileSync(changelogPath, next);
    for (const f of fragments) rmSync(join(repo, f.file));
    writePartials([]);
  } else if (command === "sync") syncPages(readFileSync(join(repo, "CHANGELOG.md"), "utf8"));
  else fail("usage: changes.ts partials | check [base] | sync | release <version> <date>");
}
