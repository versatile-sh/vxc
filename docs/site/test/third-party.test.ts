import { expect, test } from "bun:test";
import { join } from "node:path";
import { productionPackages, thirdPartyLicences } from "../src/third-party";

const root = join(import.meta.dir, "..");

test("the notice covers every production package that ships a licence file", () => {
  const text = thirdPartyLicences(root);
  const names = productionPackages(root).map((p) => p.name);
  for (const name of ["react", "react-router", "zod", "lenis", "@fontsource-variable/geist", "@fontsource/instrument-serif"]) {
    expect(names).toContain(name);
    expect(text).toContain(`${name} `);
  }
});

test("the notice carries the Open Font License text of the served fonts", () => {
  const text = thirdPartyLicences(root);
  expect(text).toContain("SIL OPEN FONT LICENSE Version 1.1");
  for (const font of ["@fontsource-variable/geist", "@fontsource-variable/jetbrains-mono", "@fontsource/instrument-serif"]) {
    expect(text).toContain(font);
  }
});

test("the notice leaves out development-only tools", () => {
  const names = productionPackages(root).map((p) => p.name);
  expect(names).not.toContain("typescript");
  expect(names).not.toContain("lightningcss");
});
