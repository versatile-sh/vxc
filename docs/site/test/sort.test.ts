import { describe, expect, test } from "bun:test";
import { ariaSortOf, compareValues, nextSort, sortBy, type Direction, type SortState } from "../app/lib/sort";

type Item = { id: string; n: number | null; name: string };
type Key = "n" | "name";

const items: Item[] = [
  { id: "a", n: 2, name: "pear" },
  { id: "b", n: 1, name: "Apple" },
  { id: "c", n: 2, name: "fig" },
  { id: "d", n: null, name: "kiwi" },
  { id: "e", n: 1, name: "apple" },
];
const valueOf = (item: Item, key: Key) => item[key];
const ids = (sort: SortState<Key>) => sortBy(items, sort, valueOf).map((item) => item.id);

describe("sortBy", () => {
  test("orders numbers by size in either direction, keeping the order of equal values", () => {
    expect(ids({ key: "n", dir: "asc" })).toEqual(["b", "e", "a", "c", "d"]);
    expect(ids({ key: "n", dir: "desc" })).toEqual(["a", "c", "b", "e", "d"]);
  });

  test("puts a missing value last whichever way the column is sorted", () => {
    expect(ids({ key: "n", dir: "asc" }).at(-1)).toBe("d");
    expect(ids({ key: "n", dir: "desc" }).at(-1)).toBe("d");
  });

  test("orders text by locale, so a letter case does not decide between other words", () => {
    const asc = ids({ key: "name", dir: "asc" });
    expect(new Set(asc.slice(0, 2))).toEqual(new Set(["b", "e"]));
    expect(asc.slice(2)).toEqual(["c", "d", "a"]);
    const desc = ids({ key: "name", dir: "desc" });
    expect(desc.slice(0, 3)).toEqual(["a", "d", "c"]);
    expect(new Set(desc.slice(3))).toEqual(new Set(["b", "e"]));
  });

  test("leaves the input as it was and returns a new array", () => {
    const before = items.map((item) => item.id);
    const out = sortBy(items, { key: "n", dir: "asc" }, valueOf);
    expect(items.map((item) => item.id)).toEqual(before);
    expect(out).not.toBe(items);
  });

  test("breaks a tie with the second order before the order of the input", () => {
    const out = sortBy(items, { key: "n", dir: "asc" }, valueOf, (x, y) => y.id.localeCompare(x.id)).map((item) => item.id);
    expect(out).toEqual(["e", "b", "c", "a", "d"]);
  });
});

describe("compareValues", () => {
  test("is zero for two missing values and for two equal ones", () => {
    expect(compareValues(null, null, 1)).toBe(0);
    expect(compareValues(3, 3, -1)).toBe(0);
    expect(compareValues("a", "a", 1)).toBe(0);
  });
});

describe("nextSort", () => {
  const first: Record<Key, Direction> = { n: "desc", name: "asc" };

  test("flips the direction of the column that is already sorted", () => {
    expect(nextSort({ key: "n", dir: "desc" }, "n", first)).toEqual({ key: "n", dir: "asc" });
    expect(nextSort({ key: "n", dir: "asc" }, "n", first)).toEqual({ key: "n", dir: "desc" });
  });

  test("starts another column in its own first direction", () => {
    expect(nextSort({ key: "n", dir: "asc" }, "name", first)).toEqual({ key: "name", dir: "asc" });
    expect(nextSort({ key: "name", dir: "asc" }, "n", first)).toEqual({ key: "n", dir: "desc" });
  });
});

describe("ariaSortOf", () => {
  test("names the direction of the sorted column and none for the others", () => {
    expect(ariaSortOf({ key: "n", dir: "asc" }, "n")).toBe("ascending");
    expect(ariaSortOf({ key: "n", dir: "desc" }, "n")).toBe("descending");
    expect(ariaSortOf({ key: "n", dir: "desc" }, "name")).toBe("none");
  });
});
