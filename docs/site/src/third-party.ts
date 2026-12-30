import { existsSync, readdirSync, readFileSync } from "node:fs";
import { dirname, join } from "node:path";

type Pkg = { name: string; version: string; license?: string; dir: string; dependencies?: Record<string, string> };

const LICENCE_FILE = /^(licen[cs]e|copying)([-._].*)?$/i;
const SOURCE_EXT = /\.(js|ts|json|mjs|cjs|css)$/i;

function resolve(from: string, name: string): string | undefined {
  for (let dir = from; ; dir = dirname(dir)) {
    const candidate = join(dir, "node_modules", name);
    if (existsSync(join(candidate, "package.json"))) return candidate;
    if (dirname(dir) === dir) return undefined;
  }
}

function load(dir: string): Pkg {
  return { ...JSON.parse(readFileSync(join(dir, "package.json"), "utf8")), dir };
}

/** Returns the production dependency closure of the package at root, sorted by name. */
export function productionPackages(root: string): Pkg[] {
  const seen = new Map<string, Pkg>();
  const visit = (pkg: Pkg) => {
    for (const dep of Object.keys(pkg.dependencies ?? {})) {
      const dir = resolve(pkg.dir, dep);
      if (!dir) continue;
      const found = load(dir);
      const key = `${found.name}@${found.version}`;
      if (seen.has(key)) continue;
      seen.set(key, found);
      visit(found);
    }
  };
  visit(load(root));
  return [...seen.values()].sort((a, b) => a.name.localeCompare(b.name) || a.version.localeCompare(b.version));
}

/** Returns the licence notice served with the site: every production package with its licence texts, fonts included. */
export function thirdPartyLicences(root: string): string {
  const parts = [
    "Third-party software served with this site. Each package is listed with the licence texts it ships.",
    "The fonts (Space Grotesk, Noto Sans, JetBrains Mono) are served under the SIL Open Font License 1.1.",
  ];
  for (const pkg of productionPackages(root)) {
    const texts = readdirSync(pkg.dir)
      .filter((f) => LICENCE_FILE.test(f) && !SOURCE_EXT.test(f))
      .sort()
      .map((f) => readFileSync(join(pkg.dir, f), "utf8").trim());
    parts.push([`${pkg.name} ${pkg.version} (${pkg.license ?? "see below"})`, ...texts].join("\n\n"));
  }
  const fonts = join(root, "app/kit/fonts");
  for (const file of readdirSync(fonts).filter((f) => /^OFL-.*\.txt$/.test(f)).sort()) {
    parts.push([file.replace(/^OFL-(.*)\.txt$/, "$1"), readFileSync(join(fonts, file), "utf8").trim()].join("\n\n"));
  }
  return parts.join("\n\n----------------------------------------\n\n") + "\n";
}
