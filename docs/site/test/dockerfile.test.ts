import { expect, test } from "bun:test";
import { readFileSync } from "node:fs";
import { join } from "node:path";

const repo = join(import.meta.dir, "../../..");

function workspaceModules(): string[] {
  const work = readFileSync(join(repo, "go.work"), "utf8");
  const block = work.match(/^use \(([\s\S]*?)^\)/m)?.[1] ?? "";
  return block
    .split("\n")
    .map((line) => line.trim().replace(/^\.\//, ""))
    .filter((line) => line !== "" && !line.startsWith("//"));
}

function copiedPaths(): string[] {
  const dockerfile = readFileSync(join(repo, "docs/site/Dockerfile"), "utf8");
  return [...dockerfile.matchAll(/^COPY (?!--)(\S+) /gm)].map((m) => m[1]!);
}

test("the site image copies every go.work module the wasm build loads", () => {
  const modules = workspaceModules();
  expect(modules.length).toBeGreaterThan(0);
  const copied = copiedPaths();
  const missing = modules.filter((m) => !copied.some((c) => m === c || m.startsWith(`${c}/`)));
  expect(missing).toEqual([]);
});
