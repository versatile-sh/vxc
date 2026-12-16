const blob = "https://github.com/versatile-sh/vxc/blob/main/";

const routes: Record<string, string> = {
  "docs/configuration.md": "/docs/guide/linter/configuration",
  "ARCHITECTURE.md": "/docs/learn/architecture",
  "docs/benchmarks/results.md": "/docs/guide/benchmarks",
  "docs/benchmarks/methodology.md": "/docs/learn/benchmark-methodology",
  "docs/benchmarks/index.html": "/docs/guide/linter/benchmarks",
  "docs/rules/authoring.md": "/docs/contribute/adding-rules",
  "CONTRIBUTING.md": "/docs/contribute",
  "CHANGELOG.md": "/docs/guide/releases",
  "SECURITY.md": "/docs/contribute/security",
  "README.md": "/docs/guide",
};

/** Maps a link written in a repository file to its page on the site, or to the file on GitHub. */
export function siteLink(href: string, from: string): string {
  if (/^([a-z]+:|#|\/)/.test(href)) return href;
  const [path, anchor] = href.split("#") as [string, string | undefined];
  const target = decodeURI(new URL(path, `file:///${from}`).pathname.slice(1));
  const route = routes[target];
  if (route) return anchor && route.startsWith("/docs") ? `${route}#${anchor}` : route;
  return `${blob}${target}${anchor ? `#${anchor}` : ""}`;
}

/** Rewrites every Markdown link target outside code. */
export function rewriteLinks(text: string, from: string): string {
  return outsideCode(text, (chunk) => chunk.replace(/\]\(([^)\s]+)\)/g, (_, href: string) => `](${siteLink(href, from)})`));
}

/** Escapes the characters MDX reads as JSX or expressions, outside code. */
export function escapeMdx(text: string): string {
  return outsideCode(text, (chunk) => chunk.replace(/[{}<>]/g, (c) => `\\${c}`));
}

/** Drops the lines that are only an HTML comment (the record markers of results.md), which MDX cannot hold. */
export function stripComments(text: string): string {
  return text.replace(/^<!--.*-->(\n|$)/gm, "");
}

/** Drops the first `# Title` line. */
export function stripTitle(text: string): string {
  return text.replace(/^# [^\n]*\n+/, "");
}

/** Cuts a document at headings of one level: heading text to the section with its heading; "" is what comes before the first. */
export function sections(text: string, level: number): Map<string, string> {
  const map = new Map<string, string>();
  const mark = `${"#".repeat(level)} `;
  let name = "";
  let current: string[] = [];
  let fence = false;
  const flush = () => map.set(name, current.join("\n").trim());
  for (const line of stripTitle(text).split("\n")) {
    if (/^\s*(```|~~~)/.test(line)) fence = !fence;
    if (!fence && line.startsWith(mark)) {
      flush();
      name = line.slice(mark.length).trim();
      current = [];
    }
    current.push(line);
  }
  flush();
  return map;
}

function outsideCode(text: string, edit: (chunk: string) => string): string {
  return outsideFences(text, (line) => line.split(/(`+[^`]*`+)/).map((part, i) => (i % 2 ? part : edit(part))).join(""));
}

/** Edit Markdown one line at a time, preserving fenced code examples. */
export function outsideFences(text: string, edit: (line: string) => string): string {
  const out: string[] = [];
  let fence = false;
  for (const line of text.split("\n")) {
    if (/^\s*(```|~~~)/.test(line)) {
      fence = !fence;
      out.push(line);
      continue;
    }
    out.push(fence ? line : edit(line));
  }
  return out.join("\n");
}

/** Keeps the site about Go: drops sections whose heading names TypeScript, and paragraphs or rows about JavaScript linters. */
export function goOnly(text: string): string {
  const keep = sections(`# x\n\n${text}`, 2);
  const body = [...keep].filter(([name]) => !/typescript/i.test(name)).map(([, v]) => v).join("\n\n");
  return body
    .replace(/, `RAYON_NUM_THREADS=4`, oxlint `--threads 4`/g, ", `RAYON_NUM_THREADS=4`")
    .replace(/; a tool that spawns a helper \(oxlint `--type-aware` runs `tsgolint`\) is under-reported/g, "; a tool that spawns a helper process is under-reported")
    .split(/\n{2,}/)
    .filter((block) => !/\b(oxlint|oxc|eslint)\b/i.test(block))
    .join("\n\n");
}

/** Rewrites the names of Versatile's internal linter in historical text to neutral wording, for the public release notes. */
export function neutralNames(text: string): string {
  return text
    .replace(/`vlint -doccomment`/g, "the previous linter's doc-comment check")
    .replace(/`vlint -<rule>`/g, "the previous linter")
    .replace(/`vlint ([^`]*)`/g, "the previous linter")
    .replace(/`vlint`/g, "the previous linter")
    .replace(/\bvlint\b/g, "the previous linter")
    .replace(/go-lint v?\d+(\.\d+)*/g, "the earlier Versatile rule set")
    .replace(/\bgo-lint\b/g, "the earlier Versatile rule set")
    .replace(/ \([^()]*\b(?:oxc|oxlint|eslint)\b[^()]*\)/gi, "");
}
