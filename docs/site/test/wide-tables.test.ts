import { describe, expect, test } from "bun:test";
import type { Root } from "mdast";
import { remarkWideTables } from "../src/remark-wide-tables";

const table = (columns: number, rows: number) => {
  const row = { type: "tableRow", children: Array.from({ length: columns }, () => ({ type: "tableCell", children: [] })) };
  return { type: "table", children: Array.from({ length: rows + 1 }, () => row) };
};

const written = (...children: object[]) => {
  const tree = { type: "root", children } as Root;
  remarkWideTables()(tree);
  return tree.children as { type: string; name?: string; attributes?: { name: string; value: string }[]; children: object[] }[];
};

describe("remarkWideTables", () => {
  test("folds a table of many columns and says how many rows it has", () => {
    const wide = table(15, 29);
    const [fold] = written(wide);
    expect(fold).toMatchObject({ name: "WideTable", attributes: [{ name: "rows", value: "29" }] });
    expect(fold!.children).toEqual([wide]);
  });

  test("leaves a table that a reader can follow, and the text around it", () => {
    const around = [{ type: "paragraph", children: [] }, table(8, 3)];
    expect(written(...around)).toEqual(around as never);
  });
});
