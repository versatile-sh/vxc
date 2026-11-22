import { expect, test } from "bun:test";
import { join } from "node:path";
import { readPages } from "../src/pages";

const pages = readPages(join(import.meta.dir, "../content/docs"));

test("visible pages never name JavaScript toolchains: vxc is about Go", () => {
  expect(pages.filter((p) => /\b(oxc|oxlint|eslint)\b/i.test(p.body)).map((p) => p.url)).toEqual([]);
});

test("no page of something unreleased is built", () => {
  expect(pages.filter((p) => /\/(formatter|test-runner|parser|type-checker|resolver|transformer|minifier|roadmap)\b/.test(p.url)).map((p) => p.url)).toEqual([]);
});
