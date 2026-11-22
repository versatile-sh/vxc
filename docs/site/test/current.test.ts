import { describe, expect, test } from "bun:test";
import { execFileSync } from "node:child_process";
import { mkdtempSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { currentness, sourcePaths } from "../../benchmarks/src/current.mjs";

const root = join(import.meta.dir, "../../..");
const git = (...args: string[]) => execFileSync("git", args, { cwd: root, encoding: "utf8" }).trim();
const judge = currentness({ root });
const head = git("rev-parse", "--short", "HEAD");
const lintTouched = git("log", "-1", "--format=%h", "HEAD~1", "--", "lint");

describe("currentness", () => {
  test("lists a tool's module, the vxc modules it requires and the shared paths", () => {
    expect(sourcePaths(root, "fmt", ["cmd/vxc"])).toEqual(["cmd/vxc", "fmt", "kit", "parser"]);
  });

  test("counts a vxc record taken at HEAD", () => {
    expect(judge({ id: "a", tool: "vxlint", vxlint_commit: head }).current).toBe(true);
  });

  test("calls a vxc record stale once its tool's sources changed after its commit", () => {
    const old = git("rev-list", "-1", `${lintTouched}~1`);
    const r = judge({ id: "b", tool: "vxlint", vxlint_commit: old });
    expect(r.current).toBe(false);
    expect(r.why).toContain("changed since");
  });

  test("calls a record of an unknown commit, or of a tool it does not know, stale", () => {
    expect(judge({ id: "c", tool: "vxlint", vxlint_commit: "0000000" }).current).toBe(false);
    expect(judge({ id: "d", tool: "vxlint@main" }).current).toBe(false);
  });

  test("counts a peer record only at the pinned version", () => {
    expect(judge({ id: "e", tool: "golangci-lint", tool_version: "golangci-lint has version 2.15.0 built with go1.27.3" }).current).toBe(true);
    expect(judge({ id: "f", tool: "go list", tool_version: "go1.27.4" }).current).toBe(false);
    expect(judge({ id: "g", tool: "gofmt", tool_version: "" }).current).toBe(false);
  });

  describe("without git", () => {
    test("trusts only the ids current.json lists", () => {
      const dir = mkdtempSync(join(tmpdir(), "current-"));
      writeFileSync(join(dir, "current.json"), JSON.stringify({ current: ["x"] }));
      const offline = currentness({ root: dir, fallback: join(dir, "current.json") });
      expect(offline({ id: "x", tool: "vxlint" }).current).toBe(true);
      expect(offline({ id: "y", tool: "vxlint", vxlint_commit: head }).current).toBe(false);
    });
  });
});
