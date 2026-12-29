import { describe, expect, test } from "bun:test";
import { execFileSync } from "node:child_process";
import { mkdirSync, mkdtempSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { currentness, isShallow, shallowError, sourcePaths } from "../../benchmarks/src/current.mjs";

const root = join(import.meta.dir, "../../..");
const git = (...args: string[]) => execFileSync("git", args, { cwd: root, encoding: "utf8" }).trim();
const judge = currentness({ root });
const head = git("rev-parse", "--short", "HEAD");
const lintTree = (rev: string) => git("rev-parse", `${rev}:lint`);
const lintBefore = git("log", "-20", "--format=%h", "--", "lint").split("\n").find((rev) => lintTree(rev) !== lintTree("HEAD"));

describe("currentness", () => {
  test("lists a tool's module, the vxc modules it requires and the shared paths", () => {
    expect(sourcePaths(root, "fmt", ["cmd/vxc"])).toEqual(["cmd/vxc", "fmt", "kit", "parser"]);
  });

  test("counts a vxc record taken at HEAD", () => {
    expect(judge({ id: "a", tool: "vxlint", vxlint_commit: head }).current).toBe(true);
  });

  test("calls a vxc record stale once its tool's sources changed after its commit", () => {
    const r = judge({ id: "b", tool: "vxlint", vxlint_commit: lintBefore });
    expect(r.current).toBe(false);
    expect(r.why).toContain("changed since");
  });

  test("calls a record of an unknown commit, or of a tool it does not know, stale", () => {
    expect(judge({ id: "c", tool: "vxlint", vxlint_commit: "0000000" }).current).toBe(false);
    expect(judge({ id: "d", tool: "vxlint@main" }).current).toBe(false);
  });

  test("counts a peer record only at the pinned version", () => {
    expect(judge({ id: "e", tool: "golangci-lint", tool_version: "golangci-lint has version 2.16.0 built with go1.27.4" }).current).toBe(true);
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

  describe("in a clone holding objects outside its history", () => {
    const run = (cwd: string, ...args: string[]) => execFileSync("git", ["-c", "user.email=t@example.com", "-c", "user.name=t", ...args], { cwd, encoding: "utf8" }).trim();
    const spec = { current: { ours: { vxlint: "lint" }, peers: {}, shared: [] } };

    test("does not trust a commit that is not an ancestor of HEAD, even when its tree equals the HEAD tree", () => {
      const dir = mkdtempSync(join(tmpdir(), "history-"));
      run(dir, "init", "-q", "-b", "main");
      mkdirSync(join(dir, "lint"));
      writeFileSync(join(dir, "lint", "a.go"), "a");
      run(dir, "add", "-A");
      run(dir, "commit", "-q", "-m", "base");
      const base = run(dir, "rev-parse", "HEAD");
      run(dir, "switch", "-q", "-c", "replaced");
      writeFileSync(join(dir, "lint", "a.go"), "c");
      run(dir, "commit", "-q", "-am", "replaced history");
      const orphan = run(dir, "rev-parse", "--short", "HEAD");
      run(dir, "switch", "-q", "main");
      writeFileSync(join(dir, "lint", "a.go"), "c");
      run(dir, "commit", "-q", "-am", "main moves on");
      const judge = currentness({ root: dir, spec });
      const stale = judge({ id: "o", tool: "vxlint", vxlint_commit: orphan });
      expect(stale.current).toBe(false);
      expect(judge({ id: "b", tool: "vxlint", vxlint_commit: base }).why).toContain("changed since");
    });

    test("falls back to current.json in a shallow clone instead of judging by the commits it lacks", () => {
      const source = mkdtempSync(join(tmpdir(), "full-"));
      run(source, "init", "-q", "-b", "main");
      writeFileSync(join(source, "f"), "1");
      run(source, "add", "-A");
      run(source, "commit", "-q", "-m", "one");
      writeFileSync(join(source, "f"), "2");
      run(source, "commit", "-q", "-am", "two");
      const dir = join(mkdtempSync(join(tmpdir(), "shallow-")), "clone");
      run(tmpdir(), "clone", "-q", "--depth", "1", `file://${source}`, dir);
      expect(isShallow(dir)).toBe(true);
      expect(isShallow(source)).toBe(false);
      expect(shallowError(dir)).toContain("git fetch --unshallow");
      expect(shallowError(source)).toBeNull();
      writeFileSync(join(dir, "current.json"), JSON.stringify({ current: ["x"] }));
      const judge = currentness({ root: dir, spec, fallback: join(dir, "current.json") });
      expect(judge({ id: "x", tool: "vxlint" }).current).toBe(true);
      expect(judge({ id: "y", tool: "vxlint", vxlint_commit: run(dir, "rev-parse", "HEAD") }).current).toBe(false);
    });
  });
});
