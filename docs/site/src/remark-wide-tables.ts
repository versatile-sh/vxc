import type { Root, RootContent, Table } from "mdast";

const readable = 8;

const folded = (table: Table) =>
  ({
    type: "mdxJsxFlowElement",
    name: "WideTable",
    attributes: [{ type: "mdxJsxAttribute", name: "rows", value: String(table.children.length - 1) }],
    children: [table],
  }) as unknown as RootContent;

/** A remark plugin that folds a table with more columns than a reader can follow. Its title says how many rows wait inside. */
export const remarkWideTables = () => (tree: Root) => {
  tree.children = tree.children.map((node) => (node.type === "table" && (node.children[0]?.children.length ?? 0) > readable ? folded(node) : node));
};
