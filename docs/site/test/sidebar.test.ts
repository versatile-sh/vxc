import { expect, test } from "bun:test";
import { join } from "node:path";
import type * as PageTree from "fumadocs-core/page-tree";
import { docsTree } from "../app/lib/sections";
import { readPages } from "../src/pages";

const names = { introduction: "Introduction", configure: "Configure and integrate", features: "Features", migration: "Migration", reference: "Reference", resources: "Resources", contribute: "Contribute", overview: "Overview", rules: "Rules", linters: "Linters", results: "All benchmark results" };
const visible = readPages(join(import.meta.dir, "../content/docs")).filter((p) => p.lang === "en");
const tree: PageTree.Root = { name: "docs", children: visible.map((p) => ({ type: "page", name: p.title, url: p.url })) };
const sidebar = docsTree(tree, "", names);

function walk(nodes: PageTree.Node[], out: { label: string; url?: string }[] = []) {
  for (const n of nodes) {
    if (n.type === "page") out.push({ label: String(n.name), url: n.url });
    if (n.type === "folder") {
      out.push({ label: String(n.name), url: n.index?.url });
      walk(n.children, out);
    }
  }
  return out;
}

const entries = walk(sidebar.children);

test("every built docs page is in the sidebar exactly once", () => {
  const urls = entries.map((e) => e.url).filter(Boolean);
  expect(visible.map((p) => p.url).filter((u) => urls.filter((x) => x === u).length !== 1)).toEqual([]);
});

test("no label appears twice inside one group; groups may share labels such as Overview", () => {
  for (const group of sidebar.children.filter((n): n is PageTree.Folder => n.type === "folder")) {
    const labels = walk(group.children).map((e) => e.label);
    expect({ group: group.name, repeated: labels.filter((l, i) => labels.indexOf(l) !== i) }).toEqual({ group: group.name, repeated: [] });
  }
  const top = sidebar.children.filter((n) => n.type === "folder").map((n) => String(n.name));
  expect(top.filter((l, i) => top.indexOf(l) !== i)).toEqual([]);
});

test("the vxlint group holds every vxlint page and nothing else does", () => {
  const vxlint = sidebar.children.find((n) => n.type === "folder" && n.name === "vxlint") as PageTree.Folder;
  const inside = walk(vxlint.children).map((e) => e.url).filter(Boolean);
  const outside = walk(sidebar.children.filter((n) => n !== vxlint)).map((e) => e.url).filter(Boolean);
  expect(outside.filter((u) => u!.startsWith("/docs/guide/linter"))).toEqual([]);
  expect(inside.every((u) => u!.startsWith("/docs/guide/linter"))).toBe(true);
});
