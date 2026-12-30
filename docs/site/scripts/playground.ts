import { brotliCompressSync, constants } from "node:zlib";
import { copyFileSync, existsSync, mkdirSync, readFileSync, rmSync, statSync, writeFileSync } from "node:fs";
import { join } from "node:path";

const repo = join(import.meta.dir, "../../..");
const out = join(import.meta.dir, "../public/playground");
const wasm = join(out, "vxc.wasm");
mkdirSync(out, { recursive: true });

const go = Bun.which("go") ? Bun.spawnSync(["go", "env", "GOROOT"], { stdout: "pipe", stderr: "pipe" }) : null;
if (go?.exitCode === 0) {
  const root = go.stdout.toString().trim();
  const shim = [join(root, "lib/wasm/wasm_exec.js"), join(root, "misc/wasm/wasm_exec.js")].find(existsSync);
  if (!shim) throw new Error(`playground: wasm_exec.js not found under ${root}`);
  rmSync(join(out, "wasm_exec.js"), { force: true });
  copyFileSync(shim, join(out, "wasm_exec.js"));
  const build = Bun.spawnSync(["go", "build", "-trimpath", "-ldflags=-s -w", "-o", wasm, "./cmd/vxplay"], {
    cwd: join(repo, "lint"),
    env: { ...process.env, GOOS: "js", GOARCH: "wasm" },
    stdout: "inherit",
    stderr: "inherit",
  });
  if (build.exitCode !== 0) process.exit(build.exitCode ?? 1);
} else if (!existsSync(wasm) || !existsSync(join(out, "wasm_exec.js"))) {
  console.error("playground: the go command is not on PATH and public/playground holds no prebuilt vxc.wasm and wasm_exec.js");
  process.exit(1);
}

const raw = readFileSync(wasm);
const packed = brotliCompressSync(raw, { params: { [constants.BROTLI_PARAM_QUALITY]: 11, [constants.BROTLI_PARAM_SIZE_HINT]: raw.length } });
writeFileSync(`${wasm}.br`, packed);
console.log(`playground: vxc.wasm ${(statSync(wasm).size / 1048576).toFixed(1)} MiB, ${(packed.length / 1048576).toFixed(1)} MiB with brotli`);
