#!/usr/bin/env bun
import { mkdirSync, readFileSync, writeFileSync } from "node:fs";
import { execFileSync } from "node:child_process";

type Key = { path: string; type: string; enums: string[] };

async function enumerate(file: string): Promise<Key[]> {
  const root = await Bun.file(file).json();
  const resolve = (n: any): any => {
    while (n && n.$ref) {
      let x: any = root;
      for (const k of n.$ref.replace("#/", "").split("/")) x = x[k];
      n = { ...x, ...Object.fromEntries(Object.entries(n).filter(([k]) => k !== "$ref")) };
    }
    return n;
  };
  const typeOf = (r: any): string =>
    r.type || (r.enum ? "enum" : r.anyOf ? r.anyOf.map((a: any) => resolve(a).type).join("|") : "?");
  const enumsOf = (r: any): string[] => {
    const out = [...(r.enum ?? [])];
    for (const a of r.anyOf ?? []) out.push(...(resolve(a).enum ?? []));
    if (r.type === "array" && r.items) out.push(...(resolve(r.items).enum ?? []));
    return out.map(String);
  };
  const out = new Map<string, Key>();
  const walk = (node: any, path: string, depth: number) => {
    const n = resolve(node);
    if (!n || depth > 12) return;
    for (const alt of n.anyOf || n.oneOf || []) {
      const r = resolve(alt);
      if (r.properties || r.patternProperties || r.items) walk(r, path, depth + 1);
    }
    const props: [string, any][] = Object.entries(n.properties || {});
    for (const v of Object.values<any>(n.patternProperties || {})) props.push(["<k>", v]);
    if (n.additionalProperties && typeof n.additionalProperties === "object") props.push(["<k>", n.additionalProperties]);
    for (const [k, v] of props) {
      const r = resolve(v);
      const p = path ? `${path}.${k}` : k;
      if (!out.has(p)) out.set(p, { path: p, type: typeOf(r), enums: enumsOf(r) });
      walk(r, p, depth + 1);
    }
    const it = n.items && resolve(n.items);
    if (it && (it.properties || it.patternProperties || it.anyOf)) walk(it, `${path}[]`, depth + 1);
  };
  walk(root, "", 0);
  return [...out.values()];
}

const [checkout, dir] = Bun.argv.slice(2);
if (!checkout || !dir) {
  console.error("usage: bun tools/golangci-keys.ts <golangci-lint checkout> <out dir>\n  the module cache works as a source: $(go env GOMODCACHE)/github.com/golangci/golangci-lint/v2@v<pin>");
  process.exit(2);
}
const pin = /^golangci-lint\s*=\s*"([^"]+)"/m.exec(readFileSync(new URL("../mise.toml", import.meta.url), "utf8"))?.[1];
if (!pin) {
  console.error("mise.toml has no golangci-lint pin");
  process.exit(2);
}
const found =
  /@v([^/]+)\/?$/.exec(checkout)?.[1] ??
  (() => {
    try {
      return execFileSync("git", ["-C", checkout, "describe", "--tags", "--exact-match"], { encoding: "utf8" }).trim().replace(/^v/, "");
    } catch {
      return undefined;
    }
  })();
if (found !== pin) {
  console.error(`refusing ${checkout}: version ${found ?? "unknown"}, mise.toml pins golangci-lint ${pin}`);
  process.exit(2);
}
const schemas = `${checkout}/jsonschema`;
const merge = (lists: Key[][]): Key[] => {
  const m = new Map<string, Key>();
  for (const l of lists) for (const k of l) {
    const e = m.get(k.path);
    m.set(k.path, e ? { ...e, enums: [...new Set([...e.enums, ...k.enums])] } : k);
  }
  return [...m.values()].sort((a, b) => a.path.localeCompare(b.path));
};
const render = (keys: Key[], head: string) =>
  `# ${head}\n# path<TAB>type<TAB>enum values; key names only, no descriptions\n` +
  keys.map((k) => `${k.path}\t${k.type}\t${k.enums.join("|")}`).join("\n") + "\n";
const v2 = merge([await enumerate(`${schemas}/golangci.jsonschema.json`)]);
const v1 = merge(await Promise.all(["1.57", "1.58", "1.59", "1.60", "1.61", "1.62", "1.63", "1.64"].map((v) => enumerate(`${schemas}/golangci.v${v}.jsonschema.json`))));
mkdirSync(dir, { recursive: true });
writeFileSync(`${dir}/keys-v2.tsv`, render(v2, `golangci-lint ${pin} configuration schema`));
writeFileSync(`${dir}/keys-v1.tsv`, render(v1, "golangci-lint 1.57 to 1.64 configuration schemas, union"));
console.log(`v2 ${v2.length} paths, v1 ${v1.length} paths`);
