import { readFileSync } from "node:fs";
import { join } from "node:path";
import { escapeMdx } from "../src/markdown";
import { linters as describe, reviveRules } from "./linter-descriptions";

const repo = join(import.meta.dir, "../../..");

type Lang = "en" | "pt";
type Check = { id: string; description?: string; tags?: string[] };
type Linter = { name: string; kind: string; module: string; license: string; deprecated: boolean; status: string; vxlint: string };
export type Reference = { path: string; en: Fields; pt: Fields };
type Fields = { title: string; description: string; body: string };

const inventory = JSON.parse(readFileSync(join(repo, "lint/coverage/golangci.json"), "utf8")) as { peer: string; linters: Linter[] };
const checks = JSON.parse(readFileSync(join(repo, "lint/coverage/checks.json"), "utf8")) as Record<string, Check[]>;
const rulePath = "/docs/guide/linter/rules";
const base = "guide/linter/linters";

const text: Record<Lang, Record<string, string>> = {
  en: {
    linter: "Linter", checks: "Checks", check: "Check", id: "Id", what: "What it checks", kind: "Kind", upstream: "Upstream", licence: "Licence", native: "Native", hosted: "Hosted", tags: "Tags", note: "Note",
    deprecated: "deprecated", nonDefault: "off by default", rule: "rule",
  },
  pt: {
    linter: "Linter", checks: "Verificações", check: "Verificação", id: "Id", what: "O que verifica", kind: "Tipo", upstream: "Projeto de origem", licence: "Licença", native: "Nativo", hosted: "Hospedado", tags: "Etiquetas", note: "Nota",
    deprecated: "descontinuado", nonDefault: "desligada por padrão", rule: "regra",
  },
};

const cell = (s: string) => escapeMdx(s).replace(/\|/g, "\\|").replace(/\n/g, " ");
const pick = (pair: [string, string], lang: Lang) => pair[lang === "en" ? 0 : 1];

const covered = inventory.linters.filter((l) => l.kind === "linter" && ["native", "hosted", "partial"].includes(l.status)).sort((a, b) => a.name.localeCompare(b.name));
const rules = new Set(
  readFileSync(join(repo, "docs/site/content/docs/guide/linter/rules/meta.json"), "utf8").match(/"([a-z-]+)"/g)!.map((s) => s.slice(1, -1)),
);

type Family = { linter: string; title: Record<Lang, string>; intro: Record<Lang, string>; groups?: { prefix: string; title: Record<Lang, string> }[]; columns: ("description" | "tags")[]; upstream: string; licence: string; source: Record<Lang, string> };

const families: Family[] = [
  {
    linter: "staticcheck",
    title: { en: "staticcheck checks", pt: "Verificações do staticcheck" },
    intro: {
      en: "vxlint runs every check of Staticcheck: the bug finders `SA`, the simplifications `S`, the style checks `ST` and the quick fixes `QF`. A check marked off by default runs only when a config enables it.",
      pt: "O vxlint executa todas as verificações do Staticcheck: os detectores de bugs `SA`, as simplificações `S`, as verificações de estilo `ST` e as correções rápidas `QF`. Uma verificação marcada como desligada por padrão só roda quando a configuração a liga.",
    },
    groups: [
      { prefix: "SA", title: { en: "SA: bugs and suspicious code", pt: "SA: bugs e código suspeito" } },
      { prefix: "S1", title: { en: "S: simplifications", pt: "S: simplificações" } },
      { prefix: "ST", title: { en: "ST: style", pt: "ST: estilo" } },
      { prefix: "QF", title: { en: "QF: quick fixes", pt: "QF: correções rápidas" } },
    ],
    columns: ["description"],
    upstream: "https://staticcheck.dev",
    licence: "MIT",
    source: { en: "The descriptions are the titles Staticcheck gives its checks (MIT licence).", pt: "As descrições são os títulos que o Staticcheck dá às suas verificações (licença MIT)." },
  },
  {
    linter: "govet",
    title: { en: "govet analyzers", pt: "Analisadores do govet" },
    intro: {
      en: "vxlint runs the analyzers of `go vet`. Which of them run for a given config follows the `govet` settings: `enable`, `disable`, `enable-all` and `disable-all`.",
      pt: "O vxlint executa os analisadores do `go vet`. Quais deles rodam em uma configuração segue as opções do `govet`: `enable`, `disable`, `enable-all` e `disable-all`.",
    },
    columns: ["description"],
    upstream: "https://pkg.go.dev/golang.org/x/tools/go/analysis/passes",
    licence: "BSD-3-Clause",
    source: { en: "The descriptions are the one-line summaries of the Go analysis passes (BSD-3-Clause licence).", pt: "As descrições são os resumos de uma linha dos passes de análise do Go (licença BSD-3-Clause)." },
  },
  {
    linter: "gocritic",
    title: { en: "gocritic checkers", pt: "Verificadores do gocritic" },
    intro: {
      en: "vxlint runs the checkers of go-critic. The tags say what a checker is for: `diagnostic` finds likely bugs, `style` and `opinionated` are matters of taste, `performance` finds slow code and `experimental` marks checks that may change. Which checkers run follows the `gocritic` settings: `enabled-checks`, `disabled-checks`, `enabled-tags` and `disabled-tags`.",
      pt: "O vxlint executa os verificadores do go-critic. As etiquetas dizem para que serve um verificador: `diagnostic` acha prováveis bugs, `style` e `opinionated` são questão de gosto, `performance` acha código lento e `experimental` marca verificações que podem mudar. Quais verificadores rodam segue as opções do `gocritic`: `enabled-checks`, `disabled-checks`, `enabled-tags` e `disabled-tags`.",
    },
    columns: ["description", "tags"],
    upstream: "https://github.com/go-critic/go-critic",
    licence: "MIT",
    source: { en: "The descriptions are the summaries go-critic gives its checkers (MIT licence).", pt: "As descrições são os resumos que o go-critic dá aos seus verificadores (licença MIT)." },
  },
  {
    linter: "gosec",
    title: { en: "gosec rules", pt: "Regras do gosec" },
    intro: {
      en: "vxlint runs the rules of gosec, `G1xx` to `G6xx`, and its taint analyzers, `G7xx`. Which of them run follows the `gosec` settings: `includes` and `excludes`.",
      pt: "O vxlint executa as regras do gosec, de `G1xx` a `G6xx`, e seus analisadores de fluxo de dados contaminados, `G7xx`. Quais delas rodam segue as opções do `gosec`: `includes` e `excludes`.",
    },
    columns: ["description"],
    upstream: "https://github.com/securego/gosec",
    licence: "Apache-2.0",
    source: { en: "The descriptions are the ones gosec gives its rules (Apache-2.0 licence).", pt: "As descrições são as que o gosec dá às suas regras (licença Apache-2.0)." },
  },
  {
    linter: "revive",
    title: { en: "revive rules", pt: "Regras do revive" },
    intro: {
      en: "vxlint runs the rules of revive. A rule runs when the `revive` settings list it, or when `enable-all-rules` is on.",
      pt: "O vxlint executa as regras do revive. Uma regra roda quando as opções do `revive` a listam, ou quando `enable-all-rules` está ligado.",
    },
    columns: ["description"],
    upstream: "https://github.com/mgechev/revive",
    licence: "MIT",
    source: { en: "revive publishes no description in its code, so these descriptions are written for this site.", pt: "O revive não publica descrição no código, então estas descrições foram escritas para este site." },
  },
];

function describeCheck(f: Family, c: Check, lang: Lang): string {
  if (f.linter === "revive") {
    const pair = reviveRules[c.id];
    if (!pair) throw new Error(`revive rule ${c.id} has no description in scripts/linter-descriptions.ts`);
    return pair[lang === "en" ? 0 : 1];
  }
  if (!c.description) throw new Error(`${f.linter} check ${c.id} has no description`);
  return c.description;
}

function familyPage(f: Family, lang: Lang): string {
  const t = text[lang];
  const list = checks[f.linter] ?? [];
  if (!list.length) throw new Error(`lint/coverage/checks.json has no checks for ${f.linter}`);
  const table = (rows: Check[]) => [
    `| ${t.id} | ${t.check} |${f.columns.includes("tags") ? ` ${t.tags} |` : ""}`,
    `|---|---|${f.columns.includes("tags") ? "---|" : ""}`,
    ...rows.map((c) => {
      const desc = cell(describeCheck(f, c, lang)) + (c.tags?.includes("non-default") ? ` (${t.nonDefault})` : "");
      const tags = f.columns.includes("tags") ? ` ${(c.tags ?? []).map((x) => `\`${x}\``).join(", ")} |` : "";
      return `| \`${c.id}\` | ${desc} |${tags}`;
    }),
  ];
  const head = [f.intro[lang], "", `${f.source[lang]} ${lang === "en" ? `Upstream: [${f.linter}](${f.upstream}), ${f.licence}.` : `Projeto de origem: [${f.linter}](${f.upstream}), ${f.licence}.`}`];
  if (!f.groups) return [...head, "", `## ${lang === "en" ? `${list.length} checks` : `${list.length} verificações`}`, "", ...table(list)].join("\n");
  const sections = f.groups.map((g) => {
    const rows = list.filter((c) => c.id.startsWith(g.prefix));
    return [`## ${g.title[lang]} (${rows.length})`, "", ...table(rows)].join("\n");
  });
  if (f.groups.reduce((n, g) => n + list.filter((c) => c.id.startsWith(g.prefix)).length, 0) !== list.length) throw new Error(`${f.linter}: a check matches no group`);
  return [...head, "", ...sections].join("\n\n");
}

const multi = new Map(families.map((f) => [f.linter, f]));

function indexPage(lang: Lang): string {
  const t = text[lang];
  const native = covered.filter((l) => l.status === "native").length;
  const intro =
    lang === "en"
      ? `vxlint runs ${covered.length} of the linters of ${inventory.peer}: ${native} native, written for vxlint, and ${covered.length - native} hosted, whose upstream analyzers run unmodified. Each linter keeps its golangci-lint name, so a \`.golangci.yml\` and \`//nolint:name\` comments keep working. A linter with several checks lists them on its own page.`
      : `O vxlint executa ${covered.length} dos linters do ${inventory.peer}: ${native} nativos, escritos para o vxlint, e ${covered.length - native} hospedados, cujos analisadores de origem rodam sem alteração. Cada linter mantém o nome do golangci-lint, então um \`.golangci.yml\` e os comentários \`//nolint:nome\` continuam valendo. Um linter com várias verificações as lista na própria página.`;
  const rows = covered.map((l) => {
    const pair = describe[l.name];
    if (!pair) throw new Error(`linter ${l.name} has no description in scripts/linter-descriptions.ts`);
    const fam = multi.get(l.name);
    const name = fam ? `[\`${l.name}\`](/docs/${base}/${l.name})` : `\`${l.name}\``;
    const kind = l.status === "native" ? t.native : t.hosted;
    const rule = l.status === "native" && rules.has(l.vxlint) ? ` ([\`${l.vxlint}\`](${rulePath}/${l.vxlint}), ${t.rule})` : "";
    const count = fam ? `[${checks[l.name]!.length}](/docs/${base}/${l.name})` : "";
    const flag = l.deprecated ? ` (${t.deprecated})` : "";
    return `| ${name}${flag} | ${cell(pick(pair, lang))} | ${kind}${rule} | ${count} | ${l.module.includes(" ") ? `\`${l.module}\`` : `[${l.module}](https://pkg.go.dev/${l.module})`} | ${l.license} |`;
  });
  const unknown = Object.keys(describe).filter((n) => !covered.some((l) => l.name === n));
  if (unknown.length) throw new Error(`scripts/linter-descriptions.ts describes linters that vxlint does not run: ${unknown.join(", ")}`);
  const stale = Object.keys(reviveRules).filter((n) => !checks.revive!.some((c) => c.id === n));
  if (stale.length) throw new Error(`scripts/linter-descriptions.ts describes revive rules that do not exist: ${stale.join(", ")}`);
  const note =
    lang === "en"
      ? "Descriptions on this site are written for vxlint or come from each linter's own permissive upstream, never from the golangci-lint documentation. The licence column is the upstream's. A GPL upstream is reimplemented from its documented behaviour, never hosted."
      : "As descrições deste site foram escritas para o vxlint ou vêm do próprio projeto de origem de cada linter, de licença permissiva, nunca da documentação do golangci-lint. A coluna de licença é a do projeto de origem. Um projeto de origem GPL é reimplementado a partir do comportamento documentado, nunca hospedado.";
  return [
    intro,
    "",
    `## ${lang === "en" ? "All linters" : "Todos os linters"}`,
    "",
    `| ${t.linter} | ${t.what} | ${t.kind} | ${t.checks} | ${t.upstream} | ${t.licence} |`,
    "|---|---|---|---|---|---|",
    ...rows,
    "",
    `## ${lang === "en" ? "Sources of the descriptions" : "Origem das descrições"}`,
    "",
    note,
  ].join("\n");
}

export function linterReferences(): Reference[] {
  const out: Reference[] = [
    {
      path: `${base}/index`,
      en: { title: "Linters", description: "Every golangci-lint linter vxlint runs, native or hosted, with its upstream and licence.", body: indexPage("en") },
      pt: { title: "Linters", description: "Todos os linters do golangci-lint que o vxlint executa, nativos ou hospedados, com o projeto de origem e a licença.", body: indexPage("pt") },
    },
  ];
  for (const f of families) {
    const n = checks[f.linter]!.length;
    out.push({
      path: `${base}/${f.linter}`,
      en: { title: f.title.en, description: `Every ${f.linter} check vxlint runs: ${n} checks with one line each.`, body: familyPage(f, "en") },
      pt: { title: f.title.pt, description: `Todas as verificações do ${f.linter} que o vxlint executa: ${n} verificações com uma linha cada.`, body: familyPage(f, "pt") },
    });
  }
  return out;
}

export const linterMeta = () => ({ title: "Linters", pages: families.map((f) => f.linter) });
