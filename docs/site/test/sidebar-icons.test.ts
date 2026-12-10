import { describe, expect, test } from "bun:test";
import type * as PageTree from "fumadocs-core/page-tree";
import { FileText, Rocket, ScanSearch } from "lucide-react";
import type { ReactElement } from "react";
import { docsTree } from "../app/lib/sections";
import { pageIcon, sectionIcon } from "../app/lib/sidebar-icons";
import { ui } from "../app/lib/ui";

const page = (url: string): PageTree.Item => ({ type: "page", name: url, url });

const tree: PageTree.Root = {
  name: "vxc",
  children: ["/docs/guide", "/docs/guide/getting-started", "/docs/guide/linter", "/docs/guide/linter/quickstart", "/docs/guide/linter/rules/errcheck", "/docs/guide/linter/something-new", "/docs/contribute"].map(page),
};

function folders(nodes: PageTree.Node[]): PageTree.Folder[] {
  return nodes.flatMap((node) => (node.type === "folder" ? [node, ...folders(node.children)] : []));
}

function pages(nodes: PageTree.Node[]): PageTree.Item[] {
  return nodes.flatMap((node) => (node.type === "folder" ? pages(node.children) : node.type === "page" ? [node] : []));
}

describe("the sidebar icons", () => {
  describe("sectionIcon", () => {
    test("is the icon of the section", () => {
      expect((sectionIcon("vxlint") as ReactElement).type).toBe(ScanSearch);
    });
  });

  describe("pageIcon", () => {
    test("is the icon of the last segment of the path", () => {
      expect((pageIcon("/docs/guide/linter/quickstart") as ReactElement).type).toBe(Rocket);
    });

    test("with a page the map does not know falls back to the plain page icon", () => {
      expect((pageIcon("/docs/guide/linter/something-new") as ReactElement).type).toBe(FileText);
    });

    test("with a generated rule or linter page has none", () => {
      expect(pageIcon("/docs/guide/linter/rules/errcheck")).toBeUndefined();
      expect(pageIcon("/docs/guide/linter/linters/gosec")).toBeUndefined();
    });
  });

  describe("docsTree", () => {
    const built = docsTree(tree, "", ui.en.sidebar);

    test("gives every section an icon", () => {
      const all = folders(built.children);
      expect(all.length).toBeGreaterThan(0);
      for (const folder of all) expect(folder.icon).toBeDefined();
    });

    test("gives every page an icon except the generated rule pages", () => {
      for (const item of pages(built.children)) {
        if (item.url.includes("/rules/")) expect(item.icon).toBeUndefined();
        else expect(item.icon).toBeDefined();
      }
    });
  });
});
