import { describe, expect, test } from "bun:test";
import { defaultSort, noFilters } from "../app/lib/grid-model";
import { defaultQuery, isDefaultQuery, readQuery, writeQuery, type GridChoices } from "../app/lib/grid-query";

const choices: GridChoices = {
  tool: ["all", "vxlint", "vxfmt"],
  tier: ["all", "S"],
  useCase: ["all", "rules", "inner-loop"],
  corpus: ["all", "cobra", "prometheus"],
  mode: ["all", "warm", "cold"],
};

describe("the grid query", () => {
  test("an empty query is the default state", () => {
    expect(readQuery("", choices)).toEqual(defaultQuery);
    expect(isDefaultQuery(defaultQuery)).toBe(true);
    expect(writeQuery("", defaultQuery)).toBe("");
  });

  test("reads filters and a sort, with the first direction of a key when none is given", () => {
    const query = readQuery("?tool=vxfmt&repo=cobra&scenario=cold&use=rules&tier=S&sort=latency", choices);
    expect(query.filters).toEqual({ tool: "vxfmt", tier: "S", useCase: "rules", corpus: "cobra", mode: "cold" });
    expect(query.sort).toEqual({ key: "latency", dir: "asc" });
    expect(readQuery("?sort=tool", choices).sort).toEqual({ key: "tool", dir: "asc" });
    expect(readQuery("?dir=asc", choices).sort).toEqual({ key: "ratio", dir: "asc" });
    expect(readQuery("?sort=scenario&dir=desc", choices).sort).toEqual({ key: "scenario", dir: "desc" });
  });

  test("ignores a value the page does not offer, and a sort it does not know", () => {
    const query = readQuery("?tool=nope&repo=&scenario=hot&sort=bogus&dir=sideways", choices);
    expect(query).toEqual(defaultQuery);
  });

  test("writes only what differs from the default, so the default sort leaves no trace", () => {
    expect(writeQuery("", { filters: { ...noFilters, corpus: "cobra" }, sort: defaultSort })).toBe("?repo=cobra");
    expect(writeQuery("", { filters: noFilters, sort: { key: "latency", dir: "asc" } })).toBe("?sort=latency");
    expect(writeQuery("", { filters: noFilters, sort: { key: "latency", dir: "desc" } })).toBe("?sort=latency&dir=desc");
    expect(writeQuery("", { filters: noFilters, sort: { key: "ratio", dir: "asc" } })).toBe("?dir=asc");
    expect(isDefaultQuery({ filters: { ...noFilters, mode: "warm" }, sort: defaultSort })).toBe(false);
  });

  test("keeps the parameters that are not the grid's and rewrites the grid's own", () => {
    expect(writeQuery("?utm=x&tool=vxlint&sort=tool", { filters: noFilters, sort: defaultSort })).toBe("?utm=x");
    expect(writeQuery("?utm=x", { filters: { ...noFilters, tool: "vxfmt" }, sort: defaultSort })).toBe("?utm=x&tool=vxfmt");
  });

  test("what is written is read back unchanged", () => {
    const query = { filters: { tool: "vxlint", tier: "all", useCase: "inner-loop", corpus: "prometheus", mode: "warm" }, sort: { key: "scenario" as const, dir: "desc" as const } };
    expect(readQuery(writeQuery("", query), choices)).toEqual(query);
  });
});
