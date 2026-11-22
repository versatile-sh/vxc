import { mkdirSync, readdirSync, readFileSync, rmSync, statSync, writeFileSync } from "node:fs";
import { dirname, join, relative } from "node:path";
import { spawnSync } from "node:child_process";
import { escapeMdx, goOnly, rewriteLinks, sections, stripTitle } from "../src/markdown";

const repo = join(import.meta.dir, "../../..");
const out = join(import.meta.dir, "../content/docs");
const read = (path: string) => readFileSync(join(repo, path), "utf8");
const written: string[] = [];

function page(path: string, fm: { title: string; description: string; status?: string; draft?: boolean }, body: string, from: string) {
  const lines = ["---", `title: ${JSON.stringify(fm.title)}`, `description: ${JSON.stringify(fm.description)}`];
  if (fm.status) lines.push(`status: ${fm.status}`);
  if (fm.draft) lines.push("draft: true");
  lines.push(`source: ${JSON.stringify(from)}`, "---", "", body.trim(), "");
  const file = join(out, `${path}.mdx`);
  mkdirSync(dirname(file), { recursive: true });
  writeFileSync(file, lines.join("\n"));
  written.push(relative(out, file));
}

function fromRepo(source: string, text: string): string {
  return escapeMdx(rewriteLinks(text, source));
}

const config = read("docs/configuration.md");
const parts = sections(config, 2);
const take = (...names: string[]) => names.map((n) => parts.get(n) ?? fail(`docs/configuration.md has no section "${n}"`)).join("\n\n");

function fail(message: string): never {
  throw new Error(message);
}

page(
  "guide/linter/configuration",
  { title: "Configuration", description: "Configure vxlint with a .vxlint.yml: rule levels, options, overrides and excluded files." },
  fromRepo("docs/configuration.md", [parts.get("")!, take("Where the file is", "An example", "Keys", "Categories", "Extends", "Overrides", "Settings", "Globs", "Options", "Precedence")].join("\n\n")),
  "docs/configuration.md",
);

page(
  "guide/linter/ignore-comments",
  { title: "Inline ignore comments", description: "Silence a finding with a //nolint comment, with the semantics of golangci-lint." },
  fromRepo("docs/configuration.md", take("nolint directives").replace(/^## nolint directives\n+/, "")),
  "docs/configuration.md",
);

page(
  "guide/linter/migrate",
  { title: "Migrate", description: "vxlint migrate reads a golangci-lint, revive, staticcheck or go-lint config and writes the .vxlint.yml that reproduces it." },
  fromRepo("docs/configuration.md", take("Migrating").replace(/^## Migrating\n+/, "")),
  "docs/configuration.md",
);

const output = take("Output and exit codes").replace(/^## Output and exit codes\n+/, "");
const [formats, codes] = [output.slice(0, output.indexOf("| Exit code")), output.slice(output.indexOf("| Exit code"))];
page(
  "guide/linter/exit-codes",
  { title: "Exit codes", description: "What each exit status of vxlint means, and what counts as a failure." },
  fromRepo("docs/configuration.md", codes),
  "docs/configuration.md",
);

page(
  "guide/linter/output-formats",
  { title: "Output formats", description: "Text, JSON, SARIF 2.1.0 and GitHub Actions annotations: what -format prints." },
  fromRepo("docs/configuration.md", formats) +
    "\n\n" +
    [
      "## Text",
      "",
      "```text",
      "args.go:22:6: exported PositionalArgs has no doc comment",
      "```",
      "",
      "A finding at `warn` level carries `warning:` after the position. The totals go to standard error:",
      "",
      "```text",
      "files=36 excluded=1 bytes=511547 findings=576 errors=0 warnings=0",
      "```",
      "",
      "## JSON",
      "",
      "```sh",
      "vxlint -format json . > findings.json",
      "```",
      "",
      "One array of objects with `file`, `line`, `col`, `rule`, `severity` and `message`. This is the format for scripts and coding agents: see [Coding agents](/docs/guide/linter/coding-agents).",
      "",
      "## SARIF",
      "",
      "```sh",
      "vxlint -full-parse -format sarif . > vxlint.sarif",
      "```",
      "",
      "SARIF 2.1.0, for code-scanning tools that read it.",
      "",
      "## GitHub Actions",
      "",
      "```sh",
      "vxlint -full-parse -format github .",
      "```",
      "",
      "Each finding becomes a workflow command such as `::error file=...,line=...,col=...,title=rule::message`, which GitHub shows on the changed lines. See [CI](/docs/guide/linter/ci).",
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
  fromRepo("CONTRIBUTING.md", stripTitle(read("CONTRIBUTING.md"))),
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
  { title: "Architecture", description: "The tiers, the Tier S engine, the schedules, the probes and the code layout of vxc." },
  fromRepo("ARCHITECTURE.md", stripTitle(read("ARCHITECTURE.md"))),
  "ARCHITECTURE.md",
);

page(
  "guide/benchmarks",
  { title: "Benchmarks", description: "Every measured result of vxlint, with its corpus, versions and caveats. Same findings before any ratio." },
  fromRepo("docs/benchmarks/results.md", `The sortable tables, the chart and the parity table are in the [benchmark report](/benchmarks/report.html). How each number is measured: [Benchmark methodology](/docs/learn/benchmark-methodology).\n\n${goOnly(stripTitle(read("docs/benchmarks/results.md")))}`),
  "docs/benchmarks/results.md",
);

page(
  "learn/benchmark-methodology",
  { title: "Benchmark methodology", description: "The procedure every published number follows: equal work, pinned cores, warm-up, medians and the statistics." },
  fromRepo("docs/benchmarks/methodology.md", goOnly(stripTitle(read("docs/benchmarks/methodology.md")))),
  "docs/benchmarks/methodology.md",
);

page(
  "guide/releases",
  { title: "Releases", description: "Every notable change to vxc, newest first, in the Keep a Changelog format." },
  fromRepo("CHANGELOG.md", stripTitle(read("CHANGELOG.md")).replace(/^\[[^\]]+\]: \S+$/gm, "").replace(/^## \[([^\]]+)\]/gm, "## $1")),
  "CHANGELOG.md",
);

function usage(...args: string[]) {
  const help = spawnSync("go", ["run", "./lint/cmd/vxlint", ...args, "-h"], { cwd: repo, encoding: "utf8" }).stderr.replace(/\(default \d+\)/, "(default GOMAXPROCS)");
  const flags = [...help.matchAll(/^ {2}-(\S+)(?: (\S+))?\n\s+(.+)$/gm)].map(([, name, arg, text]) => ({ name: name!, arg: arg ?? "", text: text! }));
  if (flags.length < 3) fail(`vxlint ${args.join(" ")} -h listed ${flags.length} flags`);
  return ["| Flag | Argument | What it does |", "|---|---|---|", ...flags.map((f) => `| \`-${f.name}\` | ${f.arg ? `\`${f.arg}\`` : ""} | ${f.text.replace(/\|/g, "\\|")} |`)];
}
page(
  "guide/linter/cli",
  { title: "CLI reference", description: "Every flag of vxlint, read from the binary's own help." },
  fromRepo(
    "README.md",
    [
      "```text",
      `usage: vxlint [flags] [dir]`,
      "```",
      "",
      "`dir` defaults to the current folder. The run covers the files `go list ./...` would see under it, against the nearest `go.mod`.",
      "",
      ...usage(),
      "",
      "Build constraints come from the environment: `GOOS`, `GOARCH` and `GOFLAGS=-tags=...`, read the way `go/build` reads them. `-tags` replaces the tags of `GOFLAGS`.",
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
      "What it reads and how each setting maps: [Migrate](/docs/guide/linter/migrate).",
    ].join("\n"),
  ),
  "vxlint -h",
);

type Schema = { properties: Record<string, { description?: string; properties?: Record<string, unknown> }>; definitions: { levels: { propertyNames: { enum: string[] } } } };
const schema = JSON.parse(read("docs/vxlint.schema.json")) as Schema;
const ruleIds = schema.definitions.levels.propertyNames.enum;

page(
  "guide/linter/config-file-reference",
  { title: "Config file reference", description: "Every key of .vxlint.yml, read from the JSON Schema that editors use." },
  fromRepo(
    "docs/vxlint.schema.json",
    [
      "Add this line at the top of `.vxlint.yml` for completion and validation in editors that use the YAML language server:",
      "",
      "```yaml",
      "# yaml-language-server: $schema=https://raw.githubusercontent.com/versatile-sh/vxc/main/docs/vxlint.schema.json",
      "```",
      "",
      "## Top-level keys",
      "",
      "| Key | What it holds |",
      "|---|---|",
      ...Object.entries(schema.properties).map(([key, v]) => `| \`${key}\` | ${v.description ?? (key === "options" ? "Options of one rule, under the rule id; see below" : "")} |`),
      "",
      "## Rule ids",
      "",
      "`rules` and `overrides[].rules` take these ids, each set to `off`, `warn` or `error`:",
      "",
      ...ruleIds.map((id) => `- [\`${id}\`](/docs/guide/linter/rules/${id})`),
      "",
      "## Options",
      "",
      "| Rule | Option | Description |",
      "|---|---|---|",
      ...Object.entries((schema.definitions as unknown as { ruleOptions: { properties: Record<string, unknown> } }).ruleOptions.properties as Record<string, { properties?: Record<string, { description?: string }>; $ref?: string }>).flatMap(([rule, v]) => {
        const props = v.properties ?? (v.$ref ? (schema.definitions as unknown as Record<string, { properties: Record<string, { description?: string }> }>)[v.$ref.split("/").pop()!]!.properties : {});
        return Object.entries(props).map(([opt, o]) => `| \`${rule}\` | \`${opt}\` | ${o.description ?? ""} |`);
      }),
      "",
      "Defaults and examples: [Configuration](/docs/guide/linter/configuration).",
    ].join("\n"),
  ),
  "docs/vxlint.schema.json",
);

const optionRows = (id: string) => (parts.get("Options") ?? "").split("\n").filter((l) => l.startsWith("| `") && l.split("|")[1]!.includes(`\`${id}\``));
const categoryOf = (id: string) => {
  const row = (parts.get("Categories") ?? "").split("\n").map((l) => l.split("|").map((c) => c.trim())).find((c) => c[1] === `\`${id}\``);
  return { category: row?.[2]?.replace(/`/g, "") ?? fail(`docs/configuration.md Categories has no row for ${id}`), why: row?.[3] ?? "" };
};
const golangci: Record<string, string> = { "no-init": "gochecknoinits", "forbid-call": "forbidigo", "deny-import": "depguard" };

type Rule = { id: string; pkg: string; summary: string; detail: string; fixture: string | null };

function goDoc(text: string, anchor: RegExp): string {
  const lines = text.split("\n");
  const at = lines.findIndex((l) => anchor.test(l));
  const doc: string[] = [];
  for (let i = at - 1; i >= 0 && lines[i]!.startsWith("//"); i--) doc.unshift(lines[i]!.replace(/^\/\/ ?/, ""));
  return doc.join(" ");
}

function fixture(dir: string): string | null {
  const files: string[] = [];
  const walk = (d: string) => {
    for (const name of readdirSync(d)) {
      const full = join(d, name);
      if (statSync(full).isDirectory()) walk(full);
      else if (name.endsWith(".go") && !name.endsWith("_test.go")) files.push(full);
    }
  };
  try {
    walk(join(dir, "testdata"));
  } catch {
    return null;
  }
  const scored = files.map((f) => ({ f, text: readFileSync(f, "utf8") })).map((x) => ({ ...x, n: (x.text.match(/\/\/ want /g) ?? []).length })).filter((x) => x.n > 0 && x.text.split("\n").length <= 60);
  scored.sort((a, b) => b.n - a.n || a.f.localeCompare(b.f));
  return scored[0] ? relative(repo, scored[0].f) : null;
}

const rules: Rule[] = readdirSync(join(repo, "lint/rules"))
  .filter((d) => statSync(join(repo, "lint/rules", d)).isDirectory() && !["internal", "testdata"].includes(d))
  .map((pkg) => {
    const text = read(`lint/rules/${pkg}/${pkg}.go`);
    const id = /^const Name = "([^"]+)"/m.exec(text)?.[1] ?? fail(`lint/rules/${pkg} has no Name`);
    return { id, pkg, summary: goDoc(text, /^package /), detail: goDoc(text, /^type Rule /).replace(/^Rule reports/, "Reports"), fixture: fixture(join(repo, "lint/rules", pkg)) };
  });

for (const id of ruleIds) if (id !== "nolint-unused" && !rules.some((r) => r.id === id)) fail(`schema rule ${id} has no package under lint/rules`);

function example(path: string): string {
  const want: { line: number; messages: string[] }[] = [];
  const code = readFileSync(join(repo, path), "utf8")
    .trimEnd()
    .split("\n")
    .map((line, i) => {
      const m = /^(.*?)\s*\/\/ want (.+)$/.exec(line);
      if (!m) return line;
      want.push({ line: i + 1, messages: [...m[2]!.matchAll(/`([^`]+)`/g)].map((x) => x[1]!.replace(/\\(.)/g, "$1")) });
      return m[1]!;
    })
    .join("\n");
  return [
    `From the rule's test fixtures, \`${path}\`:`,
    "",
    "```go",
    code,
    "```",
    "",
    "| Line | Reported (message pattern) |",
    "|---|---|",
    ...want.map((w) => `| ${w.line} | ${w.messages.map((m) => `\`${m.replace(/\|/g, "\\|")}\``).join(", ")} |`),
  ].join("\n");
}

for (const r of rules) {
  const options = optionRows(r.id);
  const { category, why } = categoryOf(r.id);
  const body = [
    `\`${r.id}\` · package \`lint/rules/${r.pkg}\` · category \`${category}\` · on at \`error\` by default`,
    "",
    `Category \`${category}\`: ${why.charAt(0).toLowerCase()}${why.slice(1)}. [Categories](/docs/guide/linter/configuration#categories).`,
    "",
    "## What it reports",
    "",
    `${r.detail}`,
    "",
    `${r.summary.replace(/^Package \w+ is /, "It is ")}`,
    "",
    ...(golangci[r.id] ? [`In a \`//nolint\` directive, the golangci-lint name \`${golangci[r.id]}\` also selects this rule.`, ""] : []),
    "## Configure",
    "",
    "```yaml",
    "rules:",
    `  ${r.id}: warn`,
    "```",
    "",
    ...(options.length ? ["| Rule | Option | Default |", "|---|---|---|", ...options, ""] : ["This rule has no options.", ""]),
    "## Silence one finding",
    "",
    "```go",
    `//nolint:${r.id} // the reason`,
    "```",
    "",
    "On the line of the finding, or on its own line above the declaration or statement. Every placement: [Inline ignore comments](/docs/guide/linter/ignore-comments).",
    "",
    ...(r.fixture ? ["## Example", "", example(r.fixture)] : []),
  ].join("\n");
  page(`guide/linter/rules/${r.id}`, { title: r.id, description: r.detail.split(/(?<=\.)\s/)[0]!.replace(/\.$/, ".") }, fromRepo(`lint/rules/${r.pkg}`, body), `lint/rules/${r.pkg}`);
}

const unused = (parts.get("nolint directives") ?? "").split("### Unused directives")[1]?.trim() ?? fail("no Unused directives section");
page(
  "guide/linter/rules/nolint-unused",
  { title: "nolint-unused", description: "Reports a //nolint directive that silences nothing, like nolintlint. Off by default." },
  fromRepo("docs/configuration.md", [`\`nolint-unused\` · package \`kit/nolint\` · category \`pedantic\` · off by default`, "", "## What it reports", "", unused, "", "## Configure", "", "```yaml", "rules:", "  nolint-unused: warn", "```", "", "It is set only by the configuration file: `-rules` does not turn it on."].join("\n")),
  "docs/configuration.md",
);

const ordered = [...rules].sort((a, b) => ruleIds.indexOf(a.id) - ruleIds.indexOf(b.id));
page(
  "guide/linter/rules/index",
  { title: "Rules", description: "Every rule vxlint ships, what it reports and where it comes from." },
  fromRepo(
    "lint/rules",
    [
      "Every rule is a Tier S syntax rule: it reads one parsed file and never sees types. Each one is on at `error` unless a [configuration](/docs/guide/linter/configuration) says otherwise, except `nolint-unused`, which is off.",
      "",
      "| Rule | Reports | Ported from |",
      "|---|---|---|",
      ...ordered.map((r) => `| [\`${r.id}\`](/docs/guide/linter/rules/${r.id}) | ${r.detail.split(/(?<=\.)\s/)[0]} | ${golangci[r.id] ? `golangci-lint \`${golangci[r.id]}\`` : "go-lint"} |`),
      "| [`nolint-unused`](/docs/guide/linter/rules/nolint-unused) | A `//nolint` directive that silences nothing | golangci-lint `nolintlint` |",
      "",
      "Each ported rule is checked against its original by the parity test: the same findings on real modules. How to write a new one: [Adding rules](/docs/contribute/adding-rules).",
    ].join("\n"),
  ),
  "lint/rules",
);

const rulesMeta = { title: "Rules", pages: [...ordered.map((r) => r.id), "nolint-unused"] };
writeFileSync(join(out, "guide/linter/rules/meta.json"), `${JSON.stringify(rulesMeta, null, 2)}\n`);
writeFileSync(join(out, "guide/linter/rules/meta.pt-br.json"), `${JSON.stringify({ ...rulesMeta, title: "Regras" }, null, 2)}\n`);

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
    ["| Item | Status | What |", "|---|---|---|", ...data.roadmap.map((r) => `| ${cell(r.title)} | ${cell(r.status)} | ${cell(r.text)} |`), "", "The same list is in the Overview tab of the [benchmark report](/benchmarks/report.html)."].join("\n"),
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
