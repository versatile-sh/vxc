import { expect, test } from "bun:test";
import { readFileSync } from "node:fs";
import { join } from "node:path";
import { numbers } from "../app/lib/ui";

const results = readFileSync(join(import.meta.dir, "../../benchmarks/results.md"), "utf8");

test("every number on the landing page is in the published results", () => {
  const claims = [
    ...numbers.golangci.flatMap((r) => [`${r.golangci.toFixed(3)} s`, `${r.vxlint.toFixed(3)} s`, r.ratio, r.cold, r.coldGolangci]),
    numbers.vlint.vxlint,
    numbers.vlint.vlintWarm,
    numbers.vlint.vlintCold,
    numbers.vlint.findings,
    `${numbers.vlint.warm} `,
    `about ${numbers.vlint.cold}`,
  ];
  expect(claims.filter((c) => !results.includes(c))).toEqual([]);
});
