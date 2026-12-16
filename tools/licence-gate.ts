#!/usr/bin/env bun
import { closeSync, existsSync, openSync, readdirSync, readFileSync, readSync } from "node:fs";
import { basename, dirname, join, relative, resolve } from "node:path";
import { spawnSync } from "node:child_process";

type Mod = { path: string; version: string; dir: string; pkgDirs?: string[] };
type Exception = { module: string; version: string; licence: string; reason: string };

const ALLOWED = new Set(["MIT", "BSD-2-Clause", "BSD-3-Clause", "Apache-2.0", "ISC", "Unlicense", "0BSD"]);
const TARGETS = ["./cmd/vxc", "./cmd/vxc/vxc-typed", "./lint/cmd/vxlint", "./fmt/cmd/vxfmt", "./test/cmd/vxtest"];
const PLATFORMS = ["linux", "darwin", "windows"];
const SOURCE_EXT = /\.(go|ts|tsx|js|mjs|cjs|json|sh|py|rs|yml|yaml|toml|svg|css|html)$/i;
const LICENCE_NAME = /^(licen[cs]e|copying|unlicense)([-._].*)?$/i;
const isLicenceFile = (name: string) => LICENCE_NAME.test(name) && !SOURCE_EXT.test(name);
const NOTICE_FILE = /^notice([-._].*)?$/i;
const SKIP_DIRS = new Set([".git", "node_modules", ".bin", "target", "build"]);
const FRAGMENTS = "changes";
const MANIFEST = "tools/vendored-code.json";
const GO_AUTHORS = /^\/\/ Copyright (?:\d{4} )?The Go Authors\b/m;
const GO_AUTHORS_EXEMPT = ["tools/release/sbom"];

const norm = (s: string) => s.replace(/^[\s>#*/]+/gm, "").replace(/\s+/g, " ").trim().toLowerCase();

/** Returns the SPDX identifiers whose standard text a licence file carries, or "UNKNOWN" when none is recognised. */
export function identify(text: string): string[] {
  const t = norm(text);
  const found = new Set<string>();
  if (/gnu (affero )?general public license|gnu lesser general public license|gnu library general public license/.test(t)) found.add("GPL-family");
  if (/mozilla public license/.test(t)) found.add("MPL");
  if (/eclipse public license|common development and distribution license|server side public license|commons clause/.test(t)) found.add("copyleft-other");
  if (/apache license/.test(t) && /version 2\.0/.test(t)) found.add("Apache-2.0");
  if (/permission is hereby granted, free of charge/.test(t) && /without limitation the rights to use/.test(t)) found.add("MIT");
  if (/permission to use, copy, modify, (and\/or )?distribute this software for any purpose with or without fee/.test(t)) {
    found.add(/provided that the above copyright notice and this permission notice appear in all copies/.test(t) ? "ISC" : "0BSD");
  }
  if (/redistribution and use in source and binary forms, with or without modification/.test(t)) {
    found.add(/neither the name|endorse or promote|used to endorse/.test(t) ? "BSD-3-Clause" : "BSD-2-Clause");
  }
  if (/this is free and unencumbered software released into the public domain/.test(t)) found.add("Unlicense");
  return found.size ? [...found].sort() : ["UNKNOWN"];
}

function readDir(dir: string, pattern: (name: string) => boolean): string[] {
  return readdirSync(dir, { withFileTypes: true })
    .filter((e) => e.isFile() && pattern(e.name))
    .map((e) => join(dir, e.name))
    .sort();
}

function goModules(root: string): Mod[] {
  const seen = new Map<string, Mod>();
  for (const goos of PLATFORMS) {
    const r = spawnSync("go", ["list", "-deps", "-json=Standard,Module,Dir", ...TARGETS], {
      cwd: root,
      env: { ...process.env, CGO_ENABLED: "0", GOOS: goos, GOARCH: "amd64", GOTOOLCHAIN: "local" },
      maxBuffer: 1 << 28,
      encoding: "utf8",
    });
    if (r.status !== 0) throw new Error(`go list failed for ${goos}: ${r.stderr}`);
    for (const chunk of r.stdout.split(/^}\s*$/m)) {
      if (!chunk.trim()) continue;
      const pkg = JSON.parse(chunk + "}");
      const m = pkg.Module;
      if (pkg.Standard || !m || m.Main) continue;
      const src = m.Replace ?? m;
      const dir = src.Dir ? resolve(root, src.Dir) : "";
      const key = `${m.Path}@${m.Version ?? ""}`;
      const mod = seen.get(key) ?? { path: m.Path, version: m.Version ?? "", dir, pkgDirs: [] };
      if (pkg.Dir) mod.pkgDirs!.push(resolve(pkg.Dir));
      seen.set(key, mod);
    }
  }
  return [...seen.values()].sort((a, b) => a.path.localeCompare(b.path));
}

/** Returns the allowed-or-not identifiers of one licence file; a short pointer file passes only beside a recognised licence file it names. */
function classifyFile(file: string): string[] {
  const text = readFileSync(file, "utf8");
  const ids = identify(text);
  if (ids[0] !== "UNKNOWN" || text.length >= 400) return ids;
  const siblings = readDir(dirname(file), isLicenceFile).filter((f) => f !== file);
  const recognised = siblings.some((f) => identify(readFileSync(f, "utf8")).every((id) => ALLOWED.has(id)));
  const t = norm(text);
  const words = new Set(t.split(/[^\w.-]+/).map((w) => w.replace(/[.-]+$/, "")));
  const names = siblings.some((f) => words.has(basename(f).toLowerCase())) || /\b(mit|apache|bsd|isc|unlicense|0bsd)\b/.test(t);
  const copyleft = /gpl|mpl|copyleft|\bgnu\b/.test(t);
  return recognised && names && !copyleft ? [] : ids;
}

function scanDirs(m: Mod): string[] {
  const dirs = new Set<string>([m.dir]);
  for (const d of m.pkgDirs ?? []) {
    for (let cur = d; cur.startsWith(m.dir); cur = dirname(cur)) {
      dirs.add(cur);
      if (cur === m.dir) break;
    }
  }
  return [...dirs].filter((d) => existsSync(d)).sort();
}

function expandBraces(s: string): string[] {
  const m = /\{([^{}]*)\}/.exec(s);
  if (!m) return [s];
  return m[1].split(",").flatMap((alt) => expandBraces(s.slice(0, m.index) + alt.trim() + s.slice(m.index + m[0].length)));
}

function noticePaths(notice: string): Set<string> {
  const out = new Set<string>();
  for (const tok of notice.split(/[\s(),;:"'`]+(?![^{]*\})/)) {
    if (!tok.includes("/") && !tok.includes("{")) continue;
    for (const p of expandBraces(tok.replace(/[.]+$/, ""))) {
      const path = p.replace(/\/+$/, "");
      out.add(path);
      const slash = path.lastIndexOf("/");
      if (slash > 0 && isLicenceFile(path.slice(slash + 1))) out.add(path.slice(0, slash));
    }
  }
  return out;
}

function copiedFolders(root: string): string[] {
  const dirs: string[] = [];
  const walk = (dir: string) => {
    for (const e of readdirSync(dir, { withFileTypes: true })) {
      if (e.isDirectory()) {
        if (!SKIP_DIRS.has(e.name) && !(dir === root && e.name === FRAGMENTS)) walk(join(dir, e.name));
      } else if (e.isFile() && dir !== root && isLicenceFile(e.name)) {
        dirs.push(relative(root, dir));
      }
    }
  };
  walk(root);
  return [...new Set(dirs)].sort();
}

function head(file: string): string {
  const buf = Buffer.alloc(1024);
  const fd = openSync(file, "r");
  try {
    return buf.toString("utf8", 0, readSync(fd, buf, 0, buf.length, 0));
  } finally {
    closeSync(fd);
  }
}

function goAuthorsDirs(root: string): Map<string, string> {
  const out = new Map<string, string>();
  const walk = (dir: string) => {
    for (const e of readdirSync(dir, { withFileTypes: true })) {
      const path = join(dir, e.name);
      if (e.isDirectory()) {
        if (!SKIP_DIRS.has(e.name) && !(dir === root && e.name === FRAGMENTS)) walk(path);
      } else if (e.isFile() && /\.(go|s)$/.test(e.name) && !out.has(relative(root, dir)) && GO_AUTHORS.test(head(path))) {
        out.set(relative(root, dir), e.name);
      }
    }
  };
  walk(root);
  return out;
}

export function check(root: string, modulesFile?: string, exceptionsFile?: string, verbose = false): number {
  const problems: string[] = [];
  const mods: Mod[] = modulesFile ? JSON.parse(readFileSync(modulesFile, "utf8")) : goModules(root);
  const excPath = exceptionsFile ?? join(root, "tools/licence-exceptions.json");
  const exceptions: Exception[] = existsSync(excPath) ? JSON.parse(readFileSync(excPath, "utf8")) : [];
  for (const e of exceptions) {
    if (!e.module || !e.version || !e.licence || !e.reason) problems.push(`exception ${JSON.stringify(e)} needs module, version, licence and reason`);
  }
  const noticePath = join(root, "NOTICE");
  const notice = existsSync(noticePath) ? readFileSync(noticePath, "utf8") : "";
  if (!notice) problems.push("NOTICE is missing or empty");
  const noticeNorm = norm(notice);

  const counts = new Map<string, number>();
  const rows: string[] = [];
  const usedExceptions = new Set<Exception>();
  for (const m of mods) {
    const dirs = m.dir ? scanDirs(m) : [];
    const files = dirs.flatMap((d) => readDir(d, isLicenceFile));
    const ids = new Set<string>();
    for (const f of files) for (const id of classifyFile(f)) ids.add(id);
    if (files.length === 0) ids.add("MISSING");
    const exc = exceptions.find((e) => e.module === m.path && e.version === m.version);
    const bad = [...ids].filter((id) => !ALLOWED.has(id));
    let label = [...ids].sort().join("+");
    if (bad.length) {
      if (exc) {
        usedExceptions.add(exc);
        label = `${exc.licence} (exception)`;
      } else {
        const where = files.filter((f) => classifyFile(f).some((id) => !ALLOWED.has(id))).map((f) => relative(m.dir, f)).join(", ");
        problems.push(`${m.path}@${m.version}: licence ${bad.sort().join("+")}${where ? ` in ${where}` : ""} is not allowed; fix the dependency or add a reviewed entry to tools/licence-exceptions.json`);
      }
    }
    counts.set(label, (counts.get(label) ?? 0) + 1);
    rows.push(`${m.path}@${m.version}\t${label}`);
    {
      for (const nf of dirs.flatMap((d) => readDir(d, (n) => NOTICE_FILE.test(n)))) {
        const body = norm(readFileSync(nf, "utf8"));
        if (body && !noticeNorm.includes(body)) problems.push(`${m.path}@${m.version}: its ${relative(m.dir, nf)} file is not reproduced in NOTICE`);
      }
    }
  }

  const mentioned = noticePaths(notice);
  const mentionedList = [...mentioned];
  const folders = copiedFolders(root);
  for (const d of folders) {
    const exc = exceptions.find((e) => e.module === d && e.version === "local");
    const bad = readDir(join(root, d), isLicenceFile).flatMap((f) => classifyFile(f)).filter((id) => !ALLOWED.has(id));
    if (bad.length) {
      if (exc) usedExceptions.add(exc);
      else problems.push(`${d}: licence file is ${[...new Set(bad)].sort().join("+")}, which is not allowed; review it and add an entry to tools/licence-exceptions.json (version "local")`);
    }
    const covered = mentioned.has(d) || mentionedList.some((p) => p.split("/").length >= 2 && d.endsWith("/" + p));
    if (!covered) problems.push(`${d}: holds a LICENSE file but NOTICE does not mention this folder`);
  }

  const manifestPath = join(root, MANIFEST);
  if (existsSync(manifestPath)) {
    const listed = new Set<string>();
    for (const c of (JSON.parse(readFileSync(manifestPath, "utf8")) as { components?: { path?: string }[] }).components ?? []) {
      if (!c.path) problems.push(`${MANIFEST}: an entry has no path`);
      else listed.add(c.path);
    }
    for (const d of folders) if (!listed.has(d)) problems.push(`${d}: holds a LICENSE file but ${MANIFEST} does not list it`);
    for (const d of listed) if (!folders.includes(d)) problems.push(`${MANIFEST}: ${d} holds no licence file; remove the entry or restore the folder`);
  }

  for (const [d, file] of goAuthorsDirs(root)) {
    if (GO_AUTHORS_EXEMPT.some((x) => d === x || d.startsWith(x + "/"))) continue;
    if (!folders.some((f) => d === f || d.startsWith(f + "/"))) {
      problems.push(`${d}: ${file} carries a Go Authors copyright but no licence file in this folder or a parent covers it; add the upstream LICENSE, then list the folder in ${MANIFEST} and NOTICE`);
    }
  }

  for (const e of exceptions) {
    if (!usedExceptions.has(e)) problems.push(`stale exception ${e.module}@${e.version}: no linked module needs it, remove it from tools/licence-exceptions.json`);
  }

  if (verbose) console.log(rows.join("\n"));
  const summary = [...counts.entries()].sort().map(([k, v]) => `${k}=${v}`).join(" ");
  console.log(`licence-gate: ${mods.length} linked modules (${summary}); ${folders.length} copied-code folders checked against NOTICE`);
  for (const p of problems) console.error(`licence-gate: FAIL ${p}`);
  return problems.length === 0 ? 0 : 1;
}

if (import.meta.main) {
  const args = process.argv.slice(2);
  const opt = (name: string) => {
    const i = args.indexOf(name);
    return i >= 0 ? args[i + 1] : undefined;
  };
  const root = resolve(opt("--root") ?? spawnSync("git", ["rev-parse", "--show-toplevel"], { encoding: "utf8" }).stdout.trim());
  process.exit(check(root, opt("--modules"), opt("--exceptions"), args.includes("--verbose")));
}
