import { expect, test } from "bun:test";
import { cpSync, mkdirSync, mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import pkg from "../package.json";

test("the static check requires exact direct pins and the full check requires the installed MDX patch", () => {
  const root = mkdtempSync(join(tmpdir(), "site-patches-"));
  const check = (...args: string[]) => Bun.spawnSync([process.execPath, "scripts/check-patches.ts", ...args], { cwd: root });
  try {
    for (const file of ["scripts/check-patches.ts", "bun.lock", "patches"]) {
      cpSync(join(import.meta.dir, "..", file), join(root, file), { recursive: true });
    }
    const manifest = join(root, "package.json");
    writeFileSync(manifest, JSON.stringify(pkg));
    expect(check("--static").exitCode).toBe(0);
    for (const [section, name] of [["devDependencies", "@react-router/dev"], ["dependencies", "fumadocs-mdx"]] as const) {
      writeFileSync(manifest, JSON.stringify({ ...pkg, [section]: { ...pkg[section], [name]: name === "fumadocs-mdx" ? "^1.0.0" : "0.0.0" } }));
      const result = check("--static");
      expect(result.exitCode).toBe(1);
      expect(result.stderr.toString()).toContain(name);
    }
    writeFileSync(manifest, JSON.stringify(pkg));
    const router = join(root, "node_modules/@react-router/dev/dist");
    const runtime = join(root, "node_modules/fumadocs-mdx/dist/runtime");
    mkdirSync(router, { recursive: true });
    mkdirSync(runtime, { recursive: true });
    writeFileSync(join(router, "vite.js"), "retryCount = 2, timeout = 6e4");
    const macro = join(runtime, "macro.js");
    writeFileSync(macro, "(reason) => Object.assign(promise, { status: 'rejected', reason })");
    expect(check().exitCode).toBe(1);
    writeFileSync(macro, "(reason) => void Object.assign(promise, { status: 'rejected', reason })");
    expect(check().exitCode).toBe(0);
  } finally {
    rmSync(root, { recursive: true, force: true });
  }
});
