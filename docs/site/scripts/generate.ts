import { existsSync, mkdirSync, mkdtempSync, readdirSync, readFileSync, rmSync, statSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { dirname, join, relative } from "node:path";
import { spawnSync } from "node:child_process";
import { hiddenTools, isToolShown } from "../src/visibility";
import { withoutBenchName } from "../src/hidden-names";
import { escapeMdx, goOnly, neutralNames, rewriteLinks, sections, stripTitle, stripComments } from "../src/markdown";
import { usageTable } from "./vxlint-usage";
import { releasesPage, writePartials } from "./changes";
import { linterMeta, linterReferences } from "./linter-reference";
import { assemble, readSource } from "../src/i18n";

const repo = join(import.meta.dir, "../../..");
const out = join(import.meta.dir, "../content/docs");
const read = (path: string) => readFileSync(join(repo, path), "utf8");
const written: string[] = [];

type Fields = { title: string; description: string; status?: string; draft?: boolean };

const hiddenName = new RegExp(`\\b(${hiddenTools.join("|")})\\b`, "i");
const hiddenListed = new RegExp(`(,| and| or)\\s*(\`(${hiddenTools.join("|")})[^\`]*\`|\\b(${hiddenTools.join("|")})\\b)(?![\\w'-])(\\s*\\([^)]*\\))?|\`[^\`]*(${hiddenTools.join("|")})[^\`]*\`,\\s*|\\b(${hiddenTools.join("|")}),\\s*`, "gi");
const hiddenColumn = new Set(hiddenTools.map((tool) => tool.replace(/^vx/, "")));

/** Prose that names a hidden tool, as source text → site text per page; a sentence is never dropped by itself, and an entry that no longer matches fails the generator. */
const proseRewrites: Record<string, Array<[string, string]>> = {
  "guide/linter/configuration": [
    ["up to the module root, vxfmt from the current directory up to the filesystem root, vxtest from the run directory up to the repository root.", "up to the module root and vxfmt from the current directory up to the filesystem root."],
    ["test:\n  granularity: test\n  vet: auto\n  ignore: [docs/**, '*.md']\n", ""],
  ],  "contribute/index": [
    ["It builds `vxfmt`, `vxlint` and `vxtest` from the checkout", "It builds `vxfmt` and `vxlint` from the checkout"],
    ["), `vxlint` on every module and `vxtest --all` for the race tests (the full suite, no selection). It also runs", ") and `vxlint` on every module. It also runs"],
    ["for 10 minutes each (vxtest has no fuzz target).", "for 10 minutes each."],
    ["`vxlint`, `vxfmt` and `vxtest`, reads each module's", "`vxlint` and `vxfmt`, reads each module's"],
    ["says what a vxfmt, vxlint or vxtest flag does is a row of `TestDocClaims` in `fmt/app`, `lint/app` or `test/app`:", "says what a vxfmt or vxlint flag does is a row of `TestDocClaims` in `fmt/app` or `lint/app`:"],
  ],
  "guide/benchmarks": [
    ["This pass measured the lint pair only; vxfmt and vxtest are measured in their own sections.", "This pass measured the lint pair only; vxfmt is measured in its own section."],
    ["The same edits through the formatter and test incumbents,", "The same edits through the formatter incumbents,"],
  ],
  "guide/usecases": [
    ["The same edits through the formatter and test incumbents,", "The same edits through the formatter incumbents,"],
    ["This pass measured the lint pair only; vxfmt and vxtest are measured in their own sections.", "This pass measured the lint pair only; vxfmt is measured in its own section."],
    ["`studies/go-versatile-lint/notes/vxtest-market.md`, ", ""],
    ["The gofmt, goimports and `go test` runs of the same edit are recorded beside it, with no vxc side until vxfmt and vxtest ship", "The gofmt and goimports runs of the same edit are recorded beside it, with no vxc side in this pass"],
    ["its formatter and test rows hold the incumbent's time only. vxfmt and vxtest against their incumbents are measured in their own sections of results.md.", "its formatter rows hold the incumbent's time only. vxfmt against its incumbents is measured in its own section of results.md."],
  ],
  "learn/benchmark-methodology": [
    ["`studies/go-versatile-lint/notes/vxtest-market.md`, ", ""],
    ["The gofmt, goimports and `go test` runs of the same edit are recorded beside it, with no vxc side until vxfmt and vxtest ship", "The gofmt and goimports runs of the same edit are recorded beside it, with no vxc side in this pass"],
    ["its formatter and test rows hold the incumbent's time only. vxfmt and vxtest against their incumbents are measured in their own sections of results.md.", "its formatter rows hold the incumbent's time only. vxfmt against its incumbents is measured in its own section of results.md."],
    ["shown), and vxtest's as its own process against the go command, test binaries excluded (owner decisions I1 and I6, 2026-11-22).", "shown; owner decision I1, 2026-11-22)."],
  ],
};

/** Sections that belong to a hidden tool though their heading does not name it, per page. */
const hiddenSections: Record<string, string[]> = {
  "learn/architecture": ["Test selection"],
  "learn/benchmark-methodology": ["Reproduce"],
};

/** Table rows and column headers of a hidden tool that do not name it, per page. */
const hiddenRows: Record<string, RegExp> = {
  "learn/architecture": /^\| (`test` )?\| `test\//,
};
const hiddenColumnHeaders: Record<string, string[]> = {
  "guide/usecases": ["`go test`"],
  "guide/benchmarks": ["`go test`"],
};

const unresolvedProse: string[] = [];

function applyRewrites(body: string, path: string): string {
  let text = body;
  for (const [from, to] of proseRewrites[path] ?? []) {
    if (!text.includes(from)) fail(`proseRewrites["${path}"] no longer matches the source: ${from.slice(0, 80)}`);
    text = text.replace(from, () => to);
  }
  return text;
}

function dropHidden(body: string, path: string): string {
  const out: string[] = [];
  body = applyRewrites(body, path);
  let fenced = false;
  let skipLevel = 0;
  let columns: number[] = [];
  let item = false;
  for (const rawLine of body.split("\n")) {
    if (/^\s*```/.test(rawLine)) fenced = !fenced;
    const line = fenced || /^\s*(```|#{1,6}\s)/.test(rawLine) ? rawLine : withoutBenchName(rawLine);
    const heading = !fenced && /^(#{1,6})\s/.exec(line);
    if (heading) {
      item = false;
      if (skipLevel && heading[1].length > skipLevel) continue;
      skipLevel = 0;
      if (hiddenName.test(line) || hiddenSections[path]?.includes(line.replace(/^#+\s+/, "").trim())) {
        skipLevel = heading[1].length;
        continue;
      }
    }
    if (skipLevel) continue;
    if (fenced || /^\s*```/.test(line)) {
      if (!hiddenName.test(line)) out.push(line);
      continue;
    }
    if (/^\s*\|/.test(line)) {
      const cells = line.trim().replace(/^\||\|$/g, "").split("|");
      const hiddenHeader = (c: string) => hiddenColumn.has(c.trim()) || (hiddenColumnHeaders[path] ?? []).some((h) => c.trim().startsWith(h));
      if (!columns.length && cells.some(hiddenHeader)) {
        columns = cells.map((c, i) => (hiddenHeader(c) ? i : -1)).filter((i) => i >= 0);
      }
      if (hiddenRows[path]?.test(line)) continue;
      if (columns.length) {
        out.push(`|${cells.filter((_, i) => !columns.includes(i)).join("|")}|`);
        continue;
      }
      const row = line.replace(hiddenListed, "");
      if (!hiddenName.test(row)) out.push(row);
      continue;
    }
    columns = [];
    if (/^\s*([-*]|\d+\.)\s/.test(line)) {
      item = hiddenName.test(line);
      if (!item) out.push(line);
      continue;
    }
    if (item && /^\s+\S/.test(line)) continue;
    item = false;
    if (!hiddenName.test(line)) {
      out.push(line);
      continue;
    }
    unresolvedProse.push(`${path}\n  ${line}`);
  }
  return out.join("\n").replace(/\n{3,}/g, "\n\n");
}

function page(path: string, fm: Fields, body: string, from: string, pt?: { fm: Fields; body: string }) {
  const lines = ["---", `title: ${JSON.stringify(fm.title)}`, `description: ${JSON.stringify(fm.description)}`];
  if (fm.status) lines.push(`status: ${fm.status}`);
  if (fm.draft) lines.push("draft: true");
  lines.push(`source: ${JSON.stringify(from)}`, "---", "", dropHidden(body, path).trim(), "");
  const file = join(out, `${path}.mdx`);
  mkdirSync(dirname(file), { recursive: true });
  if (/^(guide\/linter\/|guide\/benchmarks$|learn\/benchmark-methodology$|learn\/performance$)/.test(path) && internal.test(body)) fail(`${path} names an internal tool`);
  const en = lines.join("\n");
  writeFileSync(file, en);
  written.push(relative(out, file));
  if (pt) writeFileSync(file.replace(/\.mdx$/, ".pt-br.mdx"), twin(en, pt, path, from));
}

function twin(en: string, pt: { fm: Fields; body: string }, path: string, from: string): string {
  const source = readSource(en);
  const ptLines = ["---", `title: ${JSON.stringify(pt.fm.title)}`, `description: ${JSON.stringify(pt.fm.description)}`, `source: ${JSON.stringify(from)}`, "---", "", pt.body.trim(), ""];
  const translated = readSource(ptLines.join("\n"));
  if (translated.sections.length !== source.sections.length) fail(`${path}: the pt-br text has ${translated.sections.length} sections, the English ${source.sections.length}`);
  const done = new Map<string, string>([[source.meta.hash, translated.meta.text]]);
  source.sections.forEach((sec, i) => done.set(sec.hash, translated.sections[i]!.text));
  return assemble(source, done);
}

function fromRepo(source: string, text: string): string {
  return escapeMdx(rewriteLinks(stripComments(text), source));
}

const config = read("docs/configuration.md");
const parts = sections(config, 2);
const take = (...names: string[]) => names.map((n) => parts.get(n) ?? fail(`docs/configuration.md has no section "${n}"`)).join("\n\n");

function fail(message: string): never {
  throw new Error(message);
}

const binDir = mkdtempSync(join(tmpdir(), "vxlint-"));
process.on("exit", () => rmSync(binDir, { recursive: true, force: true }));
const bin = join(binDir, "vxlint");
const built = spawnSync("go", ["build", "-o", bin, "./lint/cmd/vxlint"], { cwd: repo, encoding: "utf8" });
if (built.status !== 0) fail(`go build ./lint/cmd/vxlint: ${built.stderr}`);
const demos = join(import.meta.dir, "../testdata");

function session(dir: string, ...commands: string[]): string {
  const lines = commands.flatMap((args) => {
    const cache = mkdtempSync(join(tmpdir(), "vxlint-cache-"));
    const r = spawnSync("sh", ["-c", `"$0" ${args} 2>&1`, bin], { cwd: join(demos, dir), encoding: "utf8", env: { ...process.env, GOFLAGS: "", GOWORK: "off", XDG_CACHE_HOME: cache } });
    rmSync(cache, { recursive: true, force: true });
    if (r.status === null) fail(`vxlint ${args} in testdata/${dir} did not exit`);
    return [`$ vxlint ${args}`, ...(r.stdout.trimEnd() ? [r.stdout.trimEnd()] : []), "$ echo $?", String(r.status)];
  });
  return ["```text", ...lines, "```"].join("\n");
}

function shown(dir: string, file: string, lang: string): string {
  return [`\`\`\`${lang} title="${file}"`, readFileSync(join(demos, dir, file), "utf8").trimEnd(), "```"].join("\n");
}

function migrated(dir: string): string {
  const cache = mkdtempSync(join(tmpdir(), "vxlint-cache-"));
  const r = spawnSync(bin, ["migrate", "-format", "json", "."], { cwd: join(demos, dir), encoding: "utf8", env: { ...process.env, GOFLAGS: "", GOWORK: "off", XDG_CACHE_HOME: cache } });
  rmSync(cache, { recursive: true, force: true });
  const config = (JSON.parse(r.stdout || "{}") as { config?: string }).config;
  if (!config) fail(`vxlint migrate -format json in testdata/${dir} proposed no config: ${r.stderr}`);
  return config.trimEnd();
}

const internal = /\b(vlint|go-lint)\b/;

page(
  "guide/linter/configuration",
  { title: "Configuration", description: "Configure vxlint with a .vxlint.yml: rule levels, options, overrides and excluded files." },
  fromRepo("docs/configuration.md", [parts.get("")!, take("Where the file is", "One file for the suite: vxc.yml", "An example", "Keys", "Categories", "Extends", "Overrides", "Settings", "Globs", "Options", "Precedence")].join("\n\n")),
  "docs/configuration.md",
);

page(
  "guide/linter/ignore-comments",
  { title: "Inline ignore comments", description: "Silence a finding with a //nolint comment, with the semantics of golangci-lint." },
  fromRepo("docs/configuration.md", take("nolint directives").replace(/^## nolint directives\n+/, "")) +
    "\n\n" +
    [
      "## Example",
      "",
      "Each placement in one file:",
      "",
      shown("shop", "internal/quiet/quiet.go", "go"),
      "",
      "`Stamp`, `Dump` and `init` are silent. In `Home`, the directive covers the `home :=` statement only, so the `fmt.Println` on the next line is reported. In `Log`, the directive names the wrong rule:",
      "",
      session("shop", "internal/quiet"),
      "",
      "With `nolint-unused` on, a directive that silences nothing is reported. The one in `Log` is not while `clock-seam` reports on its line, so this run prints the same two findings:",
      "",
      shown("shop", "unused.yml", "yaml"),
      "",
      session("shop", "-config unused.yml internal/quiet"),
      "",
      "Leave `clock-seam` out of the run with `-rules`, and the directive is reported:",
      "",
      session("shop", "-config unused.yml -rules env-root,nolint-unused internal/quiet"),
      "",
      "## What a directive cannot do",
      "",
      "- Change a rule's options or level: use [`overrides`](/docs/guide/linter/configuration#overrides).",
      "- Turn a rule on: a rule that is `off` stays off.",
      "- Span a range: there is no disable/enable pair. Put the directive on the declaration, or before the `package` clause for the whole file.",
    ].join("\n"),
  "docs/configuration.md",
);

page(
  "guide/linter/migrate",
  { title: "Migrate", description: "vxlint migrate reads a golangci-lint, revive or staticcheck config and writes the .vxlint.yml that reproduces it." },
  fromRepo(
    "docs/configuration.md",
    take("Migrating")
      .replace(/^## Migrating\n+/, "")
      .replace(/ A golangci config generated by `vlint golangci` .*? overlay\./, "")
      .split("\n")
      .filter((l) => !internal.test(l))
      .join("\n"),
  ) +
    "\n\n" +
    [
      "## Example",
      "",
      "A module linted by golangci-lint v2 today, and the `.vxlint.yml` that `vxlint migrate -write .` writes for it:",
      "",
      shown("legacy", ".golangci.yml", "yaml").replace(' title=".golangci.yml"', ' tab=".golangci.yml"'),
      "",
      ["```yaml tab=\".vxlint.yml\"", migrated("legacy"), "```"].join("\n"),
      "",
      "The dry run prints the report, then the proposed file:",
      "",
      session("legacy", "migrate ."),
      "",
      "`errcheck` migrates to `typed: errcheck`, the typed analyzer that vxlint hosts. Both exclusion rules, the `cmd/` path rule and the `text` rule, became entries of `exclusions`, which vxlint applies as golangci-lint does.",
      "",
      "## JSON report",
      "",
      "`-format json` prints the same report as one object: `sources`, one `items` entry per setting with its `status` (`migrated`, `partial` or `unsupported`), `counts`, the `target` path, the proposed `config` as a string and whether it was `written`.",
      "",
      session("legacy", "migrate -format json ."),
      "",
      "## Nothing to migrate",
      "",
      session("shop", "migrate ."),
      "",
      "## Steps",
      "",
      "1. Run `vxlint migrate .` and read the Partial and Unsupported lists.",
      "2. Run `vxlint migrate -write .`, then `vxlint -full-parse .`, and compare the findings with the old linter on the same rules.",
      "3. Keep the old linter for the unsupported linters only, and turn the migrated ones off in its config so each finding is reported once.",
      "4. Leave the `//nolint` comments as they are.",
    ].join("\n"),
  "docs/configuration.md",
);

const typedParts = sections(parts.get("Typed analyzers") ?? fail('docs/configuration.md has no section "Typed analyzers"'), 3);
const typedPart = (name: string) => typedParts.get(name) ?? fail(`"Typed analyzers" of docs/configuration.md has no subsection "${name}"`);
page(
  "guide/linter/cache",
  { title: "Cache", description: "How vxlint caches findings and typed packages, what a key holds, how to share the cache between machines, and where the typed engine runs.", status: "available" },
  fromRepo(
    "docs/configuration.md",
    [take("Result cache").replace(/^## Result cache\n+/, ""), "## Typed cache", typedPart("Cache").replace(/^### Cache\n+/, ""), "## Where the typed engine runs", typedPart("Where the typed engine runs").replace(/^### Where the typed engine runs\n+/, ""), "## Limits", typedPart("Limits").replace(/^### Limits\n+/, "")].join("\n\n"),
  ),
  "docs/configuration.md",
);
page(
  "guide/linter/new-code",
  { title: "New code only", description: "Report only the findings on lines a change adds, so a team can adopt vxlint on a codebase with old findings.", status: "available" },
  fromRepo("docs/configuration.md", take("New code only").replace(/^## New code only\n+/, "")),
  "docs/configuration.md",
);

const output = take("Output and exit codes").replace(/^## Output and exit codes\n+/, "");
const [formats, codes] = [output.slice(0, output.indexOf("| Exit code")), output.slice(output.indexOf("| Exit code"))];
page(
  "guide/linter/exit-codes",
  { title: "Exit codes", description: "What each exit status of vxlint means, and what counts as a failure." },
  fromRepo("docs/configuration.md", codes) +
    "\n\n" +
    [
      "## Examples",
      "",
      "Run in an example module, `example.com/shop`. 0, nothing to report:",
      "",
      session("shop", "internal/clean"),
      "",
      "0, warnings only. `recommended.yml` extends `vxc:recommended`, turns `nolint-unused` on at `warn` and sets `clock-seam` to `warn` for `internal/quiet/**`:",
      "",
      session("shop", "-config recommended.yml internal/quiet"),
      "",
      "1, at least one `error` finding:",
      "",
      session("shop", "-rules no-init internal/store"),
      "",
      "1, a file that does not parse: the run prints only its `typecheck` findings, with or without `-full-parse`:",
      "",
      session("broken", ".", "-full-parse ."),
      "",
      "2, a bad flag value:",
      "",
      session("shop", "-format xml ."),
      "",
      "## The totals line",
      "",
      "`errors=` in the totals counts files that failed to load, not findings at `error` level. A run with `errors=0` and error-level findings exits 1. To decide pass or fail, read the exit status; to count findings by level, read `severity` in [JSON](/docs/guide/linter/output-formats#json).",
      "",
      "## There is no",
      "",
      "- Threshold flag other than `-max-warnings N`, which exits 1 when more than N warnings are left; to make a rule fail the run, set it to `error`.",
      "- Flag that turns warnings into a failure.",
    ].join("\n"),
  "docs/configuration.md",
);

page(
  "guide/linter/output-formats",
  { title: "Output formats", description: "Text, JSON, SARIF 2.1.0 and GitHub Actions annotations: what -format prints, with real output." },
  fromRepo("docs/configuration.md", formats.trim()) +
    "\n\n" +
    [
      "| Format | Shape | For |",
      "|---|---|---|",
      "| `text` | `file:line:col: message`, one line per finding | People, editors, `grep` |",
      "| `json` | One array of finding objects | Scripts and coding agents |",
      "| `sarif` | SARIF 2.1.0 log | Code-scanning tools |",
      "| `github` | `::error` and `::warning` workflow commands | Annotations in GitHub Actions |",
      "",
      "Findings are sorted by file, line and column in every format, whatever `-workers` is. A `.golangci.yml` read directly without `-format` orders and prints paths as its `output.sort-order` (default linter, then file; a version 1 config prints as the file `golangci-lint migrate` writes for it), `output.path-prefix` and `output.path-mode` say, and prints golangci-lint's text: the source line and a caret under each finding (every line of its range, and no caret, for a `dupl`, `gosec` or `revive` finding that spans several lines), the linter name, and the stats footer (`print-issued-lines`, `print-linter-name`, `show-stats`), with colors only on a terminal (`colors`). The paths of `-format` output are relative to the current folder. Every example below runs two rules on one file of an example module.",
      "",
      "## Text",
      "",
      session("shop", "-rules clock-seam,env-root internal/store"),
      "",
      "A finding at `warn` level has `warning:` after the position. The text format does not print the rule id: use `json` to get it.",
      "",
      "## JSON",
      "",
      session("shop", "-rules clock-seam,env-root -format json internal/store"),
      "",
      "| Field | Type | Value |",
      "|---|---|---|",
      "| `file` | string | Path relative to the current folder |",
      "| `line` | number | 1-based line |",
      "| `col` | number | 1-based column, in bytes |",
      "| `rule` | string | Rule id, as in `.vxlint.yml` |",
      "| `severity` | string | `error` or `warning` |",
      "| `message` | string | The finding |",
      "",
      "Standard output is always one valid JSON array: `[]` when nothing is found, and still an array when the run fails. The failure goes to standard error.",
      "",
      session("shop", "-format json internal/clean"),
      "",
      "## SARIF",
      "",
      session("shop", "-rules clock-seam -format sarif internal/store"),
      "",
      "`tool.driver.rules` lists each rule that reported a finding, with its summary, its page on this site, its level with no configuration and its category. A result has a start line and column, no end position, and the line fingerprint GitHub code scanning uses to track an alert across commits.",
      "",
      "## GitHub Actions",
      "",
      session("shop", "-rules clock-seam,env-root -format github internal/store"),
      "",
      "GitHub shows each line as an annotation on the changed file. vxlint does not detect GitHub Actions by itself: pass `-format github`. See [CI](/docs/guide/linter/ci).",
      "",
      "## Totals only",
      "",
      "`-count` prints the totals line and no finding, with the same exit status:",
      "",
      session("shop", "-count ."),
      "",
      "| Field | Counts |",
      "|---|---|",
      "| `files` | Go files found under the folder, after `exclude` globs and the skipped folders |",
      "| `excluded` | Of those, files left out by build constraints |",
      "| `bytes` | Bytes of source read |",
      "| `findings` | Findings printed, at both levels |",
      "| `errors` | Files that failed to load, not error-level findings |",
      "| `warnings` | Findings at `warn` level |",
    ].join("\n"),
  "docs/configuration.md",
);

page(
  "contribute/adding-rules",
  { title: "Adding rules", description: "Write a vxlint rule: the SyntaxRule contract, the folder layout and the four kinds of test." },
  fromRepo("docs/rules/authoring.md", stripTitle(read("docs/rules/authoring.md"))),
  "docs/rules/authoring.md",
);

page(
  "contribute/index",
  { title: "Contributing", description: "The toolchain, the check every change passes, the code rules and how a pull request is merged." },
  fromRepo("CONTRIBUTING.md", neutralNames(stripTitle(read("CONTRIBUTING.md")))),
  "CONTRIBUTING.md",
);

page(
  "contribute/security",
  { title: "Security policy", description: "How to report a vulnerability in vxc, and what vxc runs on your machine." },
  fromRepo("SECURITY.md", stripTitle(read("SECURITY.md"))),
  "SECURITY.md",
);

page(
  "learn/architecture",
  { title: "Architecture", description: "The tiers, the Tier S engine and the code layout of vxc." },
  fromRepo("ARCHITECTURE.md", neutralNames(stripTitle(read("ARCHITECTURE.md")))),
  "ARCHITECTURE.md",
);

const results = sections(goOnly(stripTitle(read("docs/benchmarks/results.md"))), 2);
/** Which tool each results.md section belongs to; a section not listed lands under "Across tools" so nothing measured is dropped. */
const benchTools: { id: string; lead: string; component: string; sections: RegExp }[] = [
  { id: "vxlint", lead: "vxlint against golangci-lint and the other Go linters: the same rules, the same findings, then the time.", component: '<AcceptanceRun />\n\n<ToolBenchmarks tool="vxlint" compact />', sections: /^(Same work as golangci-lint|Preliminary scoreboard|Go: the same rule|vxlint performance|Market use cases)/ },
  { id: "vxfmt", lead: "vxfmt against gofmt, gofumpt, goimports, gci and golangci-lint fmt: the same profile, the same unformatted files, then the time.", component: '<ToolBenchmarks tool="vxfmt" />', sections: /^vxfmt/ },
  { id: "vxtest", lead: "vxtest against go test and gotestsum on real etcd commits: the same test results, then the CPU.", component: '<ToolBenchmarks tool="vxtest" />', sections: /^vxtest/ },
  { id: "Parser", lead: "The parser inside vxlint, against go/parser on the same files. Its rows come from the preliminary scoreboard above (row 5).", component: '<ToolBenchmarks tool="parser" />', sections: /^$^/ },
  { id: "Resolver", lead: "kit/load, the package loader inside vxlint, against go list: the same packages and fields, then the time.", component: '<ToolBenchmarks tool="resolver" />', sections: /^Package loading/ },
];
const benchUsed = new Set<string>();
const benchHidden = (name: string) => hiddenTools.some((tool) => name.startsWith(tool));
const benchSection = (name: string, body: string) => {
  benchUsed.add(name);
  return fromRepo("docs/benchmarks/results.md", body);
};
const benchOf = (re: RegExp) => [...results].filter(([name, body]) => name !== "" && re.test(name) && !benchHidden(name) && !internal.test(body)).map(([name, body]) => benchSection(name, body));

page(
  "guide/benchmarks",
  { title: "Benchmarks", description: "Every measured result of vxlint, vxfmt, the parser and the package loader, by tool, with its corpus, versions and caveats. Same result before any ratio." },
  [
    fromRepo(
      "docs/benchmarks/results.md",
      [
        "Every result below was measured as [Benchmark methodology](/docs/learn/benchmark-methodology) describes, and is grouped by tool: [vxlint](#vxlint), [vxfmt](#vxfmt), the [parser](#parser) and the [resolver](#resolver). A ratio appears only where both sides were proven to give the same result first.",
        "",
        results.get("") ?? "",
        "",
        "## How to read the tables",
        "",
        "| Term | Means |",
        "|---|---|",
        "| Same findings, equal work | Both tools ran the same rules and reported the same findings, checked line by line before timing. Only these rows carry a ratio |",
        "| Warm | The Go build cache is full from earlier runs, as on a developer machine |",
        "| Cold | The build cache and the linter's own cache were deleted before each run, as on a CI runner with no cache restored. vxlint has no cache, so its warm and cold runs do the same work |",
        "| `median (min)` | The median run, then the fastest run in brackets |",
        "| `Nx, 95% CI [low, high]` | The ratio of the medians, and the range the true ratio falls in with 95% confidence |",
        "| `p` | How likely a difference this large is from noise alone (two-sided Mann–Whitney); below 0.05 counts |",
        "| A row with no ratio | Different work: context, not a speedup |",
        "| Scope of the 100-repository run | 67 of 100 repositories carry a ratio: both tools did the same work there. The other 33 do not (27 did not give the same findings or failed the same way, 6 have a version 1 config the run does not time); see [the 100-repository run](/docs/learn/benchmark-methodology#the-100-repository-run-what-it-covers) |",
        "| Inside the noise band | A ratio inside the A/A noise band of its phase and metric is a tie, not a win; a ratio of a toolchain with no measured band is not judged |",
      ].join("\n"),
    ),
    ...benchOf(/^Verdicts$/),
    ...benchTools.filter((t) => isToolShown(t.id)).flatMap((t) => [`## ${t.id}\n\n${t.lead}\n\n${t.component}`, ...benchOf(t.sections)]),
    ...(() => {
      const rest = [...results].filter(([name, body]) => name !== "" && !benchUsed.has(name) && !benchHidden(name) && !internal.test(body) && name !== "Measurement backlog" && name !== "The 10x floor");
      return rest.length ? ["## Across tools", ...rest.map(([name, body]) => benchSection(name, body))] : [];
    })(),
    ...benchOf(/^Measurement backlog$/),
  ].join("\n\n"),
  "docs/benchmarks/results.md",
);

page(
  "guide/usecases",
  { title: "Use cases & savings", description: "vxlint against golangci-lint where companies pay for linting: the inner loop, pull-request CI, the monorepo full run, nightlies and the merge queue, then the money and energy." },
  fromRepo(
    "docs/benchmarks/results.md",
    [
      (sections(read("docs/benchmarks/results.md"), 2).get("Market use cases and savings") ?? fail("docs/benchmarks/results.md has no section \"Market use cases and savings\"")).replace(/^## .*\n/, ""),
      "",
      (sections(read("docs/benchmarks/methodology.md"), 2).get("Market use cases") ?? fail("docs/benchmarks/methodology.md has no section \"Market use cases\"")).replace(/^## Market use cases\n/, "## How the use cases were measured\n").replace(/^### /gm, "## "),
    ].join("\n"),
  ),
  "docs/benchmarks/results.md",
);

page(
  "learn/benchmark-methodology",
  { title: "Benchmark methodology", description: "The procedure every published number follows: equal work, pinned cores, warm-up, medians and the statistics." },
  fromRepo("docs/benchmarks/methodology.md", goOnly(stripTitle(read("docs/benchmarks/methodology.md")))),
  "docs/benchmarks/methodology.md",
);

writePartials();

page(
  "guide/releases",
  { title: "Releases", description: "Every notable change to vxc, newest first, in the Keep a Changelog format." },
  releasesPage(read("CHANGELOG.md")),
  "CHANGELOG.md",
);

function usage(...args: string[]) {
  return usageTable(bin, args, repo);
}
page(
  "guide/linter/cli",
  { title: "CLI reference", description: "Every flag of vxlint, read from the binary's own help." },
  fromRepo(
    "README.md",
    [
      "```text",
      `usage: vxlint [run] [flags] [dir]`,
      "```",
      "",
      "`dir` defaults to the current folder. The run covers the files `go list ./...` would see under it, against the nearest `go.mod`.",
      "",
      ...usage(),
      "",
      "Flags go before or after `dir`. Several paths are read as the one that holds all the others; paths that are not one tree are an error.",
      "",
      rewriteLinks(take("Coming from golangci-lint"), "docs/configuration.md"),
      "",
      "## By task",
      "",
      "| Task | Flags |",
      "|---|---|",
      "| Choose the rules | `-rules` beats the config file for one run; levels and options still come from the file |",
      "| Choose the config file | `-config path`, `-no-config`; with neither, the nearest `vxc.yml` with a `lint:` section, else the nearest `.vxlint.yml`, else a `.golangci.yml`, up to the module root |",
      "| Build every function body into the tree | `-full-parse`, or `full-parse: true` in the file; syntax errors are reported either way |",
      "| Change the output | `-format`, `-count` |",
      "| Lint files behind a build tag | `-tags` |",
      "| Tune the run | `-workers`: findings are the same for every value |",
      "",
      "## Examples",
      "",
      "Two rules on one folder:",
      "",
      session("shop", "-rules no-init,env-root internal/store"),
      "",
      "Only the totals:",
      "",
      session("shop", "-count ."),
      "",
      "A config file by path:",
      "",
      session("shop", "-config recommended.yml -count ."),
      "",
      "## Environment",
      "",
      "| Variable | Effect |",
      "|---|---|",
      "| `GOOS`, `GOARCH` | The platform whose build constraints select the files |",
      "| `CGO_ENABLED` | With cgo off, files that import `C` are skipped |",
      "| `GOFLAGS` | Its `-tags` apply unless `-tags` is given |",
      "",
      "They are read through `go env`, so values set with `go env -w` count.",
      "",
      "Exit statuses: [Exit codes](/docs/guide/linter/exit-codes). The configuration file: [Configuration](/docs/guide/linter/configuration).",
      "",
      "## vxlint migrate",
      "",
      "```text",
      "usage: vxlint migrate [flags] [dir]",
      "```",
      "",
      ...usage("migrate"),
      "",
      "Exit status: 0 done, 1 nothing to migrate, 2 an error, including an existing `.vxlint.yml` without `-force`. What it reads and how each setting maps: [Migrate](/docs/guide/linter/migrate).",
    ].join("\n"),
  ),
  "vxlint -h",
);

type Node = { description?: string; type?: string; enum?: string[]; default?: unknown; $ref?: string; items?: Node; properties?: Record<string, Node>; propertyNames?: { enum: string[] }; additionalProperties?: Node | boolean; required?: string[] };
type Schema = { properties: Record<string, Node>; definitions: Record<string, Node> & { levels: { propertyNames: { enum: string[] } } } };
const schema = JSON.parse(read("docs/vxlint.schema.json")) as Schema;
const ruleIds = schema.definitions.levels.propertyNames.enum;
const deref = (n: Node): Node => (n.$ref ? deref(schema.definitions[n.$ref.split("/").pop()!]!) : n);
const named = (n: Node): Node => ({ ...deref(n), description: n.description ?? deref(n).description });

function typeOf(raw: Node): string {
  const n = deref(raw);
  if (raw.$ref?.endsWith("/level")) return "`off` \\| `warn` \\| `error`";
  if (raw.$ref?.endsWith("/levels")) return "map of rule id to level";
  if (n.enum) return n.enum.map((v) => `\`${v}\``).join(" \\| ");
  if (n.type === "array") return n.items && deref(n.items).type === "object" ? "list of objects" : "list of strings";
  if (n.type === "object") return "map";
  return n.type ?? "";
}

function keyTable(props: Record<string, Node>, required: string[] = []): string[] {
  return ["| Key | Type | Description |", "|---|---|---|", ...Object.entries(props).map(([k, v]) => `| \`${k}\`${required.includes(k) ? " (required)" : ""} | ${typeOf(v)} | ${(named(v).description ?? "").replace(/\|/g, "\\|")} |`)];
}

const keyExamples: Record<string, string> = {
  extends: "extends: [vxc:recommended, ./lint/base.yml]",
  categories: "categories:\n  restriction: warn\n  pedantic: off",
  settings: "settings:\n  module-prefixes: [github.com/acme]",
  rules: "rules:\n  doc-comment: warn\n  nolint-unused: warn",
  options: "options:\n  clock-seam:\n    allow-dirs: [app, cmd, wiring]",
  overrides: 'overrides:\n  - files: ["internal/legacy/**"]\n    rules: {doc-comment: off}\n    options:\n      forbid-call: {exclude-dirs: [app, cmd, legacy]}',
  severities: 'severities:\n  - path: "_test\\\\.go$"\n    level: warn',
  "full-parse": "full-parse: true",
  cache: "cache: false",
  generated: "generated: strict",
  new: "new: true",
  "new-from-rev": "new-from-rev: origin/main",
  "new-from-merge-base": "new-from-merge-base: origin/main",
  "new-from-patch": "new-from-patch: changes.patch",
  "whole-files": "new: true\nwhole-files: true",
  typed: "typed: [govet, staticcheck]",
  "typed-options": "typed-options:\n  errcheck: {check-type-assertions: true}\n  unused: {field-writes-are-uses: false}",
  "typed-engine": "typed-engine: subprocess",
  "typed-executable": "typed-executable: ../bin/vxlint-typed",
  "uniq-by-line": "uniq-by-line: false",
  "max-same-issues": "max-same-issues: 3",
  "max-issues-per-linter": "max-issues-per-linter: 50",
  "build-tags": "build-tags: [integration]",
  exclude: 'exclude:\n  - vendor/**\n  - "*.pb.go"',
  "exclude-regexp": 'exclude-regexp:\n  - "_gen\\.go$"\n  - "^third_party/"',
  exclusions: 'exclusions:\n  - linters: [errcheck]\n    path: "_test\\.go$"\n  - linters: [errcheck]\n    text: "os\\.Remove"',
  memory: "memory:\n  gc_percent: 200\n  limit: 4GiB",
};

const ruleOptions = deref(schema.definitions.ruleOptions!).properties!;
page(
  "guide/linter/config-file-reference",
  { title: "Config file reference", description: "Every key of .vxlint.yml with its type and an example, read from the JSON Schema that editors use." },
  fromRepo(
    "docs/vxlint.schema.json",
    [
      "The file is YAML, named `.vxlint.yml`. Unknown keys are errors. Add this line at the top for completion and validation in editors that use the YAML language server:",
      "",
      "```yaml",
      "# yaml-language-server: $schema=https://raw.githubusercontent.com/versatile-sh/vxc/main/docs/vxlint.schema.json",
      "```",
      "",
      ...keyTable(schema.properties),
      "",
      ...Object.entries(schema.properties).flatMap(([key, raw]) => {
        const n = named(raw);
        const extra: string[] = [];
        if (key === "categories") extra.push("Categories: " + n.propertyNames!.enum.map((c) => `\`${c}\``).join(", ") + ". Which rule is in which: [Rules](/docs/guide/linter/rules).", "");
        if (key === "rules") extra.push("Rule ids: " + ruleIds.map((id) => `[\`${id}\`](/docs/guide/linter/rules/${id})`).join(", ") + ".", "");
        if (key === "settings") extra.push(...keyTable(n.properties!), "");
        if (key === "overrides") extra.push(...keyTable(deref(n.items!).properties!, deref(n.items!).required), "");
        if (key === "options")
          extra.push(
            "| Rule | Option | Type | Description |",
            "|---|---|---|---|",
            ...Object.entries(ruleOptions).flatMap(([rule, v]) =>
              Object.entries(deref(v).properties!).map(([opt, o]) => `| [\`${rule}\`](/docs/guide/linter/rules/${rule}#options) | \`${opt}\` | ${typeOf(o)} | ${(named(o).description ?? "").replace(/\|/g, "\\|")} |`),
            ),
            "",
            "The defaults and the shape of each list are on the rule's page.",
            "",
          );
        return [`## \`${key}\``, "", `Type: ${typeOf(raw)}.`, "", n.description ?? "", "", ...extra, "```yaml", keyExamples[key] ?? fail(`no example for key ${key}`), "```", ""];
      }),
      "Merging, precedence and globs: [Configuration](/docs/guide/linter/configuration).",
    ].join("\n"),
  ),
  "docs/vxlint.schema.json",
);

const optionRows = (id: string) =>
  (parts.get("Options") ?? "")
    .split("\n")
    .filter((l) => l.startsWith("| `") && l.split("|")[1]!.includes(`\`${id}\``))
    .map((l) => {
      const [, , what, def] = l.split(/(?<!\\)\|/).map((c) => c.trim());
      const at = what!.indexOf(": ");
      const text = what!.slice(at + 2);
      return `| ${what!.slice(0, at)} | ${text.charAt(0).toUpperCase()}${text.slice(1)} | ${def} |`;
    });
const categoryOf = (id: string) => {
  const row = (parts.get("Categories") ?? "").split("\n").map((l) => l.split("|").map((c) => c.trim())).find((c) => c[1] === `\`${id}\``);
  return row?.[2]?.replace(/`/g, "") ?? fail(`docs/configuration.md Categories has no row for ${id}`);
};
const recommendedBlock = /vxc:recommended` turns on[\s\S]*?```yaml\n([\s\S]*?)```/.exec(parts.get("Extends") ?? "")?.[1] ?? fail("docs/configuration.md Extends has no vxc:recommended block");
const recommended = new Map([...recommendedBlock.matchAll(/^\s+(\w+): (off|warn|error)$/gm)].map((m) => [m[1]!, m[2]!]));
const optIn = ["nolint-unused", "max-line-length", "blank-assign", "named-result", "import-policy", "file-header", "decl-groups"];
const defaultOf = (id: string) => (optIn.includes(id) || categoryOf(id) === "perf" ? "off" : "error");
const recommendedOf = (id: string) => recommended.get(categoryOf(id)) ?? fail(`vxc:recommended sets no level for ${categoryOf(id)}`);

const upstream: Record<string, { name: string; url: string }> = {
  "no-init": { name: "gochecknoinits", url: "https://github.com/leighmcculloch/gochecknoinits" },
  "forbid-call": { name: "forbidigo", url: "https://github.com/ashanbrown/forbidigo" },
  "deny-import": { name: "depguard", url: "https://github.com/OpenPeeDeeP/depguard" },
  "import-policy": { name: "depguard", url: "https://github.com/OpenPeeDeeP/depguard" },
  "max-line-length": { name: "lll", url: "https://golangci-lint.run/docs/linters/configuration/#lll" },
  "blank-assign": { name: "dogsled", url: "https://golangci-lint.run/docs/linters/configuration/#dogsled" },
  "named-result": { name: "nonamedreturns", url: "https://golangci-lint.run/docs/linters/configuration/#nonamedreturns" },
  "file-header": { name: "goheader", url: "https://golangci-lint.run/docs/linters/configuration/#goheader" },
  "decl-groups": { name: "grouper", url: "https://golangci-lint.run/docs/linters/configuration/#grouper" },
  "nolint-unused": { name: "nolintlint", url: "https://github.com/golangci/golangci-lint/tree/main/pkg/golinters/nolintlint" },
};

type Rule = { id: string; pkg: string; detail: string };

function goDoc(text: string, anchor: RegExp): string {
  const lines = text.split("\n");
  const at = lines.findIndex((l) => anchor.test(l));
  const doc: string[] = [];
  for (let i = at - 1; i >= 0 && lines[i]!.startsWith("//"); i--) doc.unshift(lines[i]!.replace(/^\/\/ ?/, ""));
  return doc.join(" ");
}

const firstSentence = (text: string) => text.split(/(?<=\.)\s/)[0]!.replace(/; the zero value.*$/, ".");

const rules: Rule[] = readdirSync(join(repo, "lint/rules"))
  .filter((d) => statSync(join(repo, "lint/rules", d)).isDirectory() && !["internal", "testdata"].includes(d) && existsSync(join(repo, "lint/rules", d, `${d}.go`)))
  .map((pkg) => {
    const text = read(`lint/rules/${pkg}/${pkg}.go`);
    const id = /^const Name = "([^"]+)"/m.exec(text)?.[1] ?? fail(`lint/rules/${pkg} has no Name`);
    return { id, pkg, detail: firstSentence(goDoc(text, /^type Rule /).replace(/^Rule reports/, "Reports")) };
  });

for (const id of ruleIds) if (id !== "nolint-unused" && !rules.some((r) => r.id === id)) fail(`schema rule ${id} has no package under lint/rules`);

function ruleDoc(id: string) {
  const path = `docs/rules/${id}.md`;
  const doc = sections(read(path), 2);
  const why = doc.get("Why")?.replace(/^## Why\n+/, "") ?? fail(`${path} has no Why section`);
  const fixtures = [...(doc.get("Examples") ?? "").matchAll(/^- (incorrect|correct): (\S+)$/gm)].map((m) => ({ kind: m[1]!, ref: m[2]! }));
  return { why, options: doc.get("Options")?.replace(/^## Options\n+/, ""), fixtures };
}

function fixtureCode(ref: string) {
  const [path, range] = ref.split(":") as [string, string | undefined];
  const all = readFileSync(join(repo, path), "utf8").trimEnd().split("\n");
  const [from, to] = range ? range.split("-").map(Number) as [number, number] : [1, all.length];
  if (!from || !to || to > all.length) fail(`${ref}: bad line range`);
  const want: { line: number; messages: string[] }[] = [];
  const code = all.slice(from - 1, to).map((line, i) => {
    const m = /^(.*?)\s*\/\/ want (.+)$/.exec(line);
    if (!m) return line;
    want.push({ line: from + i, messages: [...m[2]!.matchAll(/`([^`]+)`/g)].map((x) => x[1]!.replace(/\\(.)/g, "$1")) });
    return m[1]!;
  });
  const title = `${path.replace(/^lint\/rules\/[^/]+\/testdata\//, "")}${range ? `, lines ${from} to ${to}` : ""}`;
  return { block: [`\`\`\`go title="${title}"`, ...code, "```"].join("\n"), want, path };
}

function examples(fixtures: { kind: string; ref: string }[]): string[] {
  const bad = fixtures.filter((f) => f.kind === "incorrect").map((f) => fixtureCode(f.ref));
  const good = fixtures.filter((f) => f.kind === "correct").map((f) => fixtureCode(f.ref));
  if (!bad.length || bad.some((b) => !b.want.length)) fail(`an incorrect example has no // want line: ${fixtures.map((f) => f.ref).join(", ")}`);
  if (good.some((g) => g.want.length)) fail(`a correct example has a // want line: ${fixtures.map((f) => f.ref).join(", ")}`);
  return [
    "From the rule's test fixtures. The test fails if the rule's findings differ from these.",
    "",
    "### Incorrect",
    "",
    ...bad.flatMap((b) => [b.block, "", "| Line | Finding (pattern) |", "|---|---|", ...b.want.map((w) => `| ${w.line} | ${w.messages.map((m) => `\`${m.replace(/\|/g, "\\|")}\``).join(", ")} |`), ""]),
    ...(good.length ? ["### Correct", "", ...good.flatMap((g) => [g.block, ""])] : []),
  ];
}

function facts(id: string, options: string): string[] {
  const category = categoryOf(id);
  const up = upstream[id];
  return [
    "| Property | Value |",
    "|---|---|",
    `| Category | [\`${category}\`](/docs/guide/linter/configuration#categories) |`,
    `| Default level | \`${defaultOf(id)}\` |`,
    `| In \`vxc:recommended\` | \`${id === "nolint-unused" ? "off" : recommendedOf(id)}\` |`,
    `| Options | ${options} |`,
    "| Automatic fix | None |",
    ...(up ? [`| golangci-lint equivalent | [\`${up.name}\`](${up.url}) |`] : []),
  ];
}

for (const r of rules) {
  const options = optionRows(r.id);
  const doc = ruleDoc(r.id);
  const up = upstream[r.id];
  const body = [
    ...facts(r.id, options.length ? options.map((o) => o.split("|")[1]!.trim()).join(", ") : "None"),
    "",
    "## What it does",
    "",
    r.detail,
    "",
    "## Why",
    "",
    doc.why,
    "",
    "## Examples",
    "",
    ...examples(doc.fixtures),
    "## Options",
    "",
    ...(options.length ? ["| Option | What it does | Default |", "|---|---|---|", ...options, "", doc.options ?? fail(`docs/rules/${r.id}.md has options in docs/configuration.md but no Options section`), ""] : ["This rule has no options.", ""]),
    "## How to use",
    "",
    "In `.vxlint.yml`:",
    "",
    "```yaml",
    "rules:",
    `  ${r.id}: error`,
    "```",
    "",
    "For one run, only this rule:",
    "",
    "```sh",
    `vxlint -rules ${r.id} .`,
    "```",
    "",
    "## Silence one finding",
    "",
    "```go",
    `//nolint:${r.id} // the reason`,
    "```",
    "",
    ...(up && r.id !== "nolint-unused" ? [`The golangci-lint name works too: \`//nolint:${up.name}\`.`, ""] : []),
    "On the line of the finding, or on its own line above the declaration or statement. Every placement: [Inline ignore comments](/docs/guide/linter/ignore-comments).",
    "",
    "## References",
    "",
    `- Source: [\`lint/rules/${r.pkg}/${r.pkg}.go\`](https://github.com/versatile-sh/vxc/blob/main/lint/rules/${r.pkg}/${r.pkg}.go)`,
    `- Rationale and examples: [\`docs/rules/${r.id}.md\`](https://github.com/versatile-sh/vxc/blob/main/docs/rules/${r.id}.md)`,
    ...(up ? [`- golangci-lint equivalent: [${up.name}](${up.url})`] : []),
  ].join("\n");
  page(`guide/linter/rules/${r.id}`, { title: r.id, description: r.detail }, fromRepo(`lint/rules/${r.pkg}`, body), `lint/rules/${r.pkg}`);
}

const unused = (parts.get("nolint directives") ?? "").split("### Unused directives")[1]?.trim() ?? fail("no Unused directives section");
page(
  "guide/linter/rules/nolint-unused",
  { title: "nolint-unused", description: "Reports a //nolint directive that silences nothing. Off by default." },
  fromRepo(
    "docs/configuration.md",
    [
      ...facts("nolint-unused", "None"),
      "",
      "## What it does",
      "",
      unused,
      "",
      "## Why",
      "",
      ruleDoc("nolint-unused").why,
      "",
      "## Example",
      "",
      "In an example module, with this config:",
      "",
      shown("shop", "unused.yml", "yaml"),
      "",
      session("shop", "-config unused.yml internal/quiet"),
      "",
      "Line 35 holds `_ = time.Now() //nolint:env-root`: `env-root` reports nothing there and the directive does not name `clock-seam`, so the `clock-seam` finding is reported. The directive itself is not reported in this run, because `clock-seam` reports on the same line; with `-rules env-root,nolint-unused` it is. The file: [Inline ignore comments](/docs/guide/linter/ignore-comments#example).",
      "",
      "## How to use",
      "",
      "```yaml",
      "rules:",
      "  nolint-unused: warn",
      "```",
      "",
      "Only the configuration file turns it on: `-rules` does not accept it.",
    ].join("\n"),
  ),
  "docs/configuration.md",
);

const ordered = [...rules].sort((a, b) => ruleIds.indexOf(a.id) - ruleIds.indexOf(b.id));
const indexRow = (id: string, reports: string, options: boolean) =>
  `| [\`${id}\`](/docs/guide/linter/rules/${id}) | \`${categoryOf(id)}\` | \`${defaultOf(id)}\` | \`${id === "nolint-unused" ? "off" : recommendedOf(id)}\` | ${options ? "Yes" : "No"} | ${upstream[id] ? `\`${upstream[id]!.name}\`` : ""} | ${reports} |`;
page(
  "guide/linter/rules/index",
  { title: "Rules", description: "Every rule vxlint ships: category, default level, options and what it reports." },
  fromRepo(
    "lint/rules",
    [
      `vxlint ships ${ordered.length + 1} rules. Each one reads one parsed file and never sees types, so a run needs no build and no cache. With a \`.vxlint.yml\` or \`-rules\`, every rule runs at \`error\` except \`nolint-unused\`, \`max-line-length\`, \`blank-assign\`, \`named-result\`, \`import-policy\`, \`file-header\`, \`decl-groups\` and the \`perf\` rules, which a file or \`-rules\` turns on. With no configuration file at all, vxlint runs golangci-lint's default set and none of these rules. No rule has an automatic fix.`,
      "",
      "| Rule | Category | Default | `vxc:recommended` | Options | golangci-lint | Reports |",
      "|---|---|---|---|---|---|---|",
      ...ordered.map((r) => indexRow(r.id, r.detail, optionRows(r.id).length > 0)),
      indexRow("nolint-unused", "A `//nolint` directive that silences nothing.", false),
      "",
      "## Categories",
      "",
      "A category groups rules by intent, so a config can set them together: `categories: {restriction: warn}`. A rule's own entry under `rules` beats its category.",
      "",
      "| Category | Holds | Rules |",
      "|---|---|---|",
      ...[
        ["correctness", "Code that is wrong"],
        ["suspicious", "Code that is probably wrong or hides an input"],
        ["style", "How code is written, with no change in behaviour"],
        ["perf", "Code that is slower than it needs to be"],
        ["restriction", "A construct or a dependency the project bans"],
        ["pedantic", "Strict checks that can flag valid code"],
      ].map(([c, what]) => `| \`${c}\` | ${what} | ${[...ordered.map((r) => r.id), "nolint-unused"].filter((id) => categoryOf(id) === c).map((id) => `\`${id}\``).join(", ") || "None yet"} |`),
      "",
      "## golangci-lint names",
      "",
      "`no-init`, `forbid-call` and `deny-import` report the same findings as `gochecknoinits`, `forbidigo` and `depguard`, with the same message text, on the five corpora of the [benchmarks](/docs/guide/benchmarks). Those three golangci-lint names also work in `//nolint` directives. `blank-assign` reports what `dogsled` reports, with the same text, on the cases of its specification, and `//nolint:dogsled` works too. `max-line-length` reports what `lll` reports, with the same text, on the cases of its specification, and `//nolint:lll` works too. `named-result` reports what `nonamedreturns` reports, with the same text, on the cases of its specification, and `//nolint:nonamedreturns` works too. `import-policy` reports what `depguard` reports, with the same text, on the 115 cases of its specification except the 10 listed on its page, and `//nolint:depguard` silences it too. `file-header` reports what `goheader` reports, with the same text, on the cases of its specification, and `//nolint:goheader` works too. `decl-groups` reports what `grouper` reports, with the same text, on the cases of its specification, and `//nolint:grouper` works too. `nolint-unused` covers part of `nolintlint`: unused directives that name a vxlint rule.",
      "",
      "New rules: [Adding rules](/docs/contribute/adding-rules).",
    ].join("\n"),
  ),
  "lint/rules",
);

const rulesMeta = { title: "Rules", pages: [...ordered.map((r) => r.id), "nolint-unused"] };
writeFileSync(join(out, "guide/linter/rules/meta.json"), `${JSON.stringify(rulesMeta, null, 2)}\n`);
writeFileSync(join(out, "guide/linter/rules/meta.pt-br.json"), `${JSON.stringify({ ...rulesMeta, title: "Regras" }, null, 2)}\n`);

for (const r of linterReferences()) page(r.path, r.en, r.en.body, "lint/coverage", { fm: r.pt, body: r.pt.body });
writeFileSync(join(out, "guide/linter/linters/meta.json"), `${JSON.stringify(linterMeta(), null, 2)}\n`);
writeFileSync(join(out, "guide/linter/linters/meta.pt-br.json"), `${JSON.stringify(linterMeta(), null, 2)}\n`);

const stale = readdirSync(join(out, "guide/linter/rules")).filter((f) => f.endsWith(".mdx") && !f.endsWith(".pt-br.mdx") && !written.includes(`guide/linter/rules/${f}`));
for (const f of stale) rmSync(join(out, "guide/linter/rules", f));


type Data = {
  roadmap: { title: string; status: string; text: string }[];
  decisions: { title: string; text: string }[];
  tactics: { name: string; hypothesis: string; before: string; after: string; method: string; status: string; why: string }[];
};
const data = JSON.parse(read("docs/benchmarks/src/data.json")) as Data;
const cell = (s: string) => s.replace(/\|/g, "\\|").replace(/\n/g, " ");

page(
  "guide/roadmap",
  { title: "Roadmap", description: "What ships, what is planned and what is only research, as the benchmark report records it.", draft: true },
  fromRepo(
    "docs/benchmarks/src/data.json",
    ["| Item | Status | What |", "|---|---|---|", ...data.roadmap.map((r) => `| ${cell(r.title)} | ${cell(r.status)} | ${cell(r.text)} |`),].join("\n"),
  ),
  "docs/benchmarks/src/data.json",
);

page(
  "learn/performance",
  { title: "Performance", description: "Every optimization tried on vxlint, kept or reverted, with the numbers, and the design patterns behind the engine." },
  fromRepo(
    "docs/benchmarks/src/data.json",
    [
      "Each change to the engine is measured the way [Benchmark methodology](/docs/learn/benchmark-methodology) says, against the previous binary, with identical findings. Reverted levers stay listed: a measured no is a result.",
      "",
      "## How to read a tactic",
      "",
      "| Field | Holds |",
      "|---|---|",
      "| Status | Kept, reverted or not built, and why |",
      "| Hypothesis | What the change should save, and where the time went before it |",
      "| Before, After | The measurement of the previous binary and of the changed one, same corpus, same findings |",
      "| Method | The command, the cores, the number of runs and the statistic |",
      "",
      "A change is kept only when it is faster beyond the noise of the machine and the findings stay byte-identical.",
      "",
      "## Optimization tactics",
      "",
      ...data.tactics.flatMap((t) => [`### ${t.name}`, "", `**${t.status}.** ${t.why}`, "", `- Hypothesis: ${t.hypothesis}`, `- Before: ${t.before}`, `- After: ${t.after}`, `- Method: ${t.method}`, ""]),
      "## Design decisions",
      "",
      ...data.decisions.flatMap((d) => [`### ${d.title}`, "", d.text, ""]),
    ].join("\n"),
  ),
  "docs/benchmarks/src/data.json",
);
console.log(`generated ${written.length} pages in total`);

if (unresolvedProse.length) fail(`prose that names a hidden tool needs an entry in proseRewrites:\n${unresolvedProse.join("\n")}`);
