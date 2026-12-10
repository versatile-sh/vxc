/** Decides which records of history.jsonl were taken on the current binary and the current peer version (the now-only rule of
 * methodology.md); every verdict, table and site number reads it. Without git, or in a shallow clone, it falls back to current.json, which verdicts.mjs writes. */
import { execFileSync } from "node:child_process";
import { existsSync, readFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";

const here = dirname(fileURLToPath(import.meta.url));
const defaultRoot = join(here, "..", "..", "..");
const MODULE = "github.com/versatile-sh/vxc/";

function git(root, args) {
  try {
    return execFileSync("git", args, { cwd: root, encoding: "utf8", stdio: ["ignore", "pipe", "ignore"] }).trim();
  } catch {
    return null;
  }
}

/** True when the clone at root holds only part of the history, so a record's commit cannot be resolved reliably. */
export function isShallow(root = defaultRoot) {
  return git(root, ["rev-parse", "--is-shallow-repository"]) === "true";
}

/** The message that refuses a verdict run in a shallow clone, or null when the history is complete. */
export function shallowError(root = defaultRoot) {
  return isShallow(root) ? "needs the full git history to judge which records are current: run git fetch --unshallow and retry" : null;
}

/** The vxc module paths a tool is built from: its module, the vxc modules its go.mod requires (transitively) and the shared paths. */
export function sourcePaths(root, module, shared) {
  const seen = new Set();
  const visit = (m) => {
    if (seen.has(m)) return;
    seen.add(m);
    const mod = join(root, m, "go.mod");
    if (!existsSync(mod)) return;
    for (const [, dep] of readFileSync(mod, "utf8").matchAll(new RegExp(`${MODULE.replace(/\//g, "\\/")}([a-z/]+) v`, "g"))) visit(dep);
  };
  visit(module);
  return [...new Set([...seen, ...shared])].sort();
}

const version = (s) => (/\d+\.\d+(\.\d+)?/.exec(String(s ?? "")) ?? [null])[0];

function pins(root) {
  const file = join(root, "kit", "peers", "peers.toml");
  if (!existsSync(file)) return {};
  const body = readFileSync(file, "utf8").split(/^\[/m).find((s) => s.startsWith("peers]")) ?? "";
  return Object.fromEntries([...body.matchAll(/^([\w-]+)\s*=\s*"([^"]+)"/gm)].map(([, k, v]) => [k, version(v)]));
}

const commitOf = (r) => r.vxlint_commit || r.gvlint_commit || (/^vxc@([0-9a-f]+)$/.exec(String(r.tool_version ?? "")) ?? [])[1] || null;

/** Returns judge(record) -> { current, why }: a vxc record is current when each source path of its tool has the same tree at its commit
 * (an ancestor of HEAD) as at HEAD; a peer record when its version is the pin. */
export function currentness({ root = defaultRoot, spec, fallback } = {}) {
  const cfg = (spec ?? JSON.parse(readFileSync(join(here, "verdict-spec.json"), "utf8"))).current;
  const head = git(root, ["rev-parse", "HEAD"]);
  if (!head || isShallow(root)) {
    const file = fallback ?? join(here, "current.json");
    const ids = new Set(existsSync(file) ? JSON.parse(readFileSync(file, "utf8")).current : []);
    return (r) => (ids.has(r.id) ? { current: true, why: "listed in current.json" } : { current: false, why: "not listed in current.json (no full git history to check)" });
  }
  const trees = new Map();
  const reachable = new Map();
  const inHistory = (rev) => {
    if (rev === "HEAD") return true;
    if (!reachable.has(rev)) reachable.set(rev, git(root, ["merge-base", "--is-ancestor", rev, "HEAD"]) !== null);
    return reachable.get(rev);
  };
  const treeAt = (rev, path) => {
    if (!inHistory(rev)) return null;
    const key = `${rev}:${path}`;
    if (!trees.has(key)) trees.set(key, git(root, ["rev-parse", "-q", "--verify", `${key}^{tree}`]) ?? git(root, ["rev-parse", "-q", "--verify", key]));
    return trees.get(key);
  };
  const paths = new Map();
  const pathsOf = (module) => {
    if (!paths.has(module)) paths.set(module, sourcePaths(root, module, cfg.shared));
    return paths.get(module);
  };
  const pinned = pins(root);
  return (r) => {
    const tool = String(r.tool ?? "");
    const module = cfg.ours[tool];
    if (module) {
      const commit = commitOf(r);
      if (!commit && !r.source_trees) return { current: false, why: "no commit recorded" };
      for (const p of pathsOf(module)) {
        const then = r.source_trees?.[p] ?? (commit ? treeAt(commit, p) : null);
        if (!then) return { current: false, why: `commit ${commit} unknown or without ${p}` };
        if (then !== treeAt("HEAD", p)) return { current: false, why: `${p} changed since ${commit}` };
      }
      return { current: true, why: `sources unchanged since ${commit ?? "the recorded trees"}` };
    }
    const peer = cfg.peers[tool];
    if (!peer) return { current: false, why: `tool "${tool}" is not a known current tool` };
    const got = version(r.tool_version);
    const want = pinned[peer];
    if (!got) return { current: false, why: "no peer version recorded" };
    return got === want ? { current: true, why: `${peer} ${got} is the pin` } : { current: false, why: `${peer} ${got}, pin ${want}` };
  };
}
