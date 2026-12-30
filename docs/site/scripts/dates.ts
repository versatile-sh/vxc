import { createHash } from "node:crypto";
import { globSync, readFileSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { corpora } from "../app/lib/corpora";
import { homeCopy } from "../app/lib/home-copy";
import { i18n, prefix } from "../app/lib/i18n";
import { ui } from "../app/lib/ui";
import { docsFiles } from "../src/data-pages";
import { readDates, type Dated } from "../src/dates";
import { needsData } from "../src/docs-data";

/** One page: its address, its words, the files those stand in and the files its numbers come from. */
export type Made = { url: string; words: string; files: string[]; data: string[] };

const site = join(import.meta.dir, "..");
const repo = join(site, "../..");
const copy = "docs/site/app/lib";
const benchmarks = "docs/benchmarks";
const measured = ["history.jsonl", "results.md", "src/data.json", "src/i18n.json"].map((file) => `${benchmarks}/${file}`);
const accepted = globSync(`${benchmarks}/acceptance/**/*.json`, { cwd: repo }).sort();

const marks = /^\{\/\* i18n-(?:meta|section):[0-9a-f]{12} \*\/\}\n*|[ \t]+\[#[\w-]+\][ \t]*$/gm;

/** The text of a docs page as a reader has it: without the marks of the translation and without the ids of the headings. */
export const wordsOf = (text: string): string => text.replace(marks, "");

const dataOf = (text: string) => [
  ...(needsData(text, "bench") ? measured : []),
  ...(needsData(text, "acceptance") ? accepted : []),
  ...(text.includes("<OssCiMonth") ? [`${benchmarks}/src/oss-ci-month.json`] : []),
];

/** Every page of the site with what it is made of. */
export function pages(): Made[] {
  const outside = i18n.languages.flatMap((lang) => {
    const { meta, tools, faq, resources, sponsor, playground } = ui[lang];
    const page = (path: string, words: unknown, files: string[], data: string[] = []) => ({ url: `${prefix(lang)}${path}` || "/", words: JSON.stringify(words), files: files.map((file) => `${copy}/${file}`), data });
    return [
      page("", [meta, tools, faq, homeCopy[lang]], ["ui.ts", "home-copy.ts"], [...measured, ...accepted]),
      page("/resources", [resources, corpora.map(({ name, description }) => [name, description[lang]])], ["ui.ts", "corpora.ts"]),
      page("/sponsor", sponsor, ["ui.ts"]),
      page("/playground", playground, ["ui.ts"]),
    ];
  });
  return [...outside, ...[...docsFiles(site)].map(({ path, url, text }) => ({ url, words: wordsOf(text), files: [`docs/site/content/docs/${path}`], data: dataOf(text) }))];
}

/** The hash of the words of a page and of the files its numbers come from. */
export function hashOf({ words, data }: Pick<Made, "words" | "data">): string {
  const hash = createHash("sha256").update(words);
  for (const file of data) hash.update(readFileSync(join(repo, file)));
  return hash.digest("hex").slice(0, 12);
}

/** The days to commit: a page that reads as it did keeps its day, and a changed or new page takes the day of its files. */
export function renew(recorded: Record<string, Dated>, made: readonly Made[], dayOf: (page: Made) => string): Record<string, Dated> {
  return Object.fromEntries(
    made.map((page) => {
      const [known, hash] = [recorded[page.url], hashOf(page)];
      return [page.url, known?.hash === hash ? known : { updated: dayOf(page), hash }];
    }),
  );
}

/** The addresses whose recorded day is behind the page, and the ones that are no page any more. */
export function behind(recorded: Record<string, Dated>, made: readonly Made[]): string[] {
  const urls = new Set(made.map(({ url }) => url));
  return [...made.filter((page) => recorded[page.url]?.hash !== hashOf(page)).map(({ url }) => url), ...Object.keys(recorded).filter((url) => !urls.has(url))];
}

function git(...args: string[]): string | undefined {
  const run = Bun.spawnSync(["git", ...args], { cwd: repo, stdout: "pipe", stderr: "ignore" });
  return run.exitCode === 0 ? run.stdout.toString().trim() : undefined;
}

function today(): string {
  const now = new Date();
  return [now.getFullYear(), now.getMonth() + 1, now.getDate()].map((part) => String(part).padStart(2, "0")).join("-");
}

function dayInGit({ files, data }: Made): string {
  const parts = [...files, ...data];
  if (git("rev-parse", "--is-shallow-repository") !== "false" || git("status", "--porcelain", "--", ...parts)) return today();
  return git("log", "-1", "--format=%as", "--", ...parts) || today();
}

if (import.meta.main) {
  const recorded = readDates(site);
  const made = pages();
  if (process.argv[2] === "check") {
    const old = behind(recorded, made);
    for (const url of old) console.error(`dates: ${url} changed after its day was written`);
    console.log(old.length ? "dates: run \"bun run dates\" and commit content-dates.json" : `dates: ${made.length} pages match content-dates.json`);
    process.exit(old.length ? 1 : 0);
  }
  const dates = renew(recorded, made, dayInGit);
  const changed = made.filter(({ url }) => dates[url] !== recorded[url]);
  writeFileSync(join(site, "content-dates.json"), `${JSON.stringify(dates, null, 2)}\n`);
  console.log(`dates: ${made.length} pages in content-dates.json, ${changed.length} with a new day`);
}
