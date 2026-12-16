import { afterAll, beforeEach, expect, test } from "bun:test";
import { mkdirSync, mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { dirname, join } from "node:path";
import { identify } from "./licence-gate";

const MIT = "MIT License\n\nCopyright (c) 2026 X\n\nPermission is hereby granted, free of charge, to any person obtaining a copy of this software, to deal in the Software without restriction, including without limitation the rights to use, copy, modify, merge, publish, distribute, sublicense, and/or sell.\n\nTHE SOFTWARE IS PROVIDED \"AS IS\"";
const GPL = "GNU GENERAL PUBLIC LICENSE\nVersion 3, 29 June 2007\n\nEveryone is permitted to copy and distribute verbatim copies of this license document.";
const APACHE = "Apache License\nVersion 2.0, January 2004\nhttp://www.apache.org/licenses/";
const BSD3 = "Redistribution and use in source and binary forms, with or without modification, are permitted provided that the following conditions are met:\nNeither the name of the copyright holder nor the names of its contributors may be used to endorse or promote products derived from this software";
const BSD2 = "Redistribution and use in source and binary forms, with or without modification, are permitted provided that the following conditions are met:\n1. Redistributions of source code must retain the above copyright notice.";
const ISC = "Permission to use, copy, modify, and/or distribute this software for any purpose with or without fee is hereby granted, provided that the above copyright notice and this permission notice appear in all copies.";
const ZERO = "Permission to use, copy, modify, and/or distribute this software for any purpose with or without fee is hereby granted.";
const UNLICENSE = "This is free and unencumbered software released into the public domain.";

const scratch = mkdtempSync(join(tmpdir(), "licence-gate-"));
afterAll(() => rmSync(scratch, { recursive: true, force: true }));

let root = "";
let seq = 0;
type Fake = { name: string; files: Record<string, string>; version?: string; linked?: string[] };

function setup(opts: { modules: Fake[]; notice?: string; copied?: Record<string, string>; exceptions?: unknown[]; manifest?: string[]; sources?: Record<string, string> }) {
  root = join(scratch, `case-${seq++}`);
  mkdirSync(root, { recursive: true });
  writeFileSync(join(root, "NOTICE"), opts.notice ?? "vxc\n");
  for (const [file, text] of Object.entries(opts.sources ?? {})) {
    mkdirSync(dirname(join(root, file)), { recursive: true });
    writeFileSync(join(root, file), text);
  }
  for (const [dir, text] of Object.entries(opts.copied ?? {})) {
    mkdirSync(join(root, dir), { recursive: true });
    writeFileSync(join(root, dir, "LICENSE"), text);
  }
  const mods = opts.modules.map((m, i) => {
    const dir = join(scratch, `mods-${seq}`, `m${i}`);
    mkdirSync(dir, { recursive: true });
    for (const [f, text] of Object.entries(m.files)) {
      mkdirSync(dirname(join(dir, f)), { recursive: true });
      writeFileSync(join(dir, f), text);
    }
    return { path: m.name, version: m.version ?? "v1.0.0", dir, pkgDirs: (m.linked ?? []).map((d) => join(dir, d)) };
  });
  writeFileSync(join(root, "modules.json"), JSON.stringify(mods));
  if (opts.exceptions) writeFileSync(join(root, "exceptions.json"), JSON.stringify(opts.exceptions));
  if (opts.manifest) {
    mkdirSync(join(root, "tools"), { recursive: true });
    writeFileSync(join(root, "tools", "vendored-code.json"), JSON.stringify({ components: opts.manifest.map((path) => ({ path })) }));
  }
}

function run() {
  const args = ["--root", root, "--modules", join(root, "modules.json")];
  if (Bun.file(join(root, "exceptions.json")).size) args.push("--exceptions", join(root, "exceptions.json"));
  const r = Bun.spawnSync(["bun", join(import.meta.dir, "licence-gate.ts"), ...args]);
  return { code: r.exitCode, out: r.stdout.toString(), err: r.stderr.toString() };
}

beforeEach(() => {
  root = "";
});

test("a permissive module and a covered copied folder pass", () => {
  setup({ modules: [{ name: "example.com/ok", files: { LICENSE: MIT } }], notice: "vxc\nlint/copied/ is example.com/up, MIT.\n", copied: { "lint/copied": MIT } });
  const r = run();
  expect(r.err).toBe("");
  expect(r.code).toBe(0);
  expect(r.out).toContain("MIT=1");
});

test("a GPL module fails the gate", () => {
  setup({ modules: [{ name: "example.com/gpl", files: { LICENSE: GPL } }] });
  const r = run();
  expect(r.code).toBe(1);
  expect(r.err).toContain("example.com/gpl@v1.0.0: licence GPL-family in LICENSE is not allowed");
});

test("a module without a licence file fails the gate", () => {
  setup({ modules: [{ name: "example.com/none", files: { "README.md": "hi" } }] });
  const r = run();
  expect(r.code).toBe(1);
  expect(r.err).toContain("licence MISSING is not allowed");
});

test("a copied folder with a LICENSE that NOTICE does not mention fails the gate", () => {
  setup({ modules: [], copied: { "lint/copied": MIT, "lint/other": MIT }, notice: "vxc\nlint/copied/ is example.com/up.\n" });
  const r = run();
  expect(r.code).toBe(1);
  expect(r.err).toContain("lint/other: holds a LICENSE file but NOTICE does not mention this folder");
  expect(r.err).not.toContain("lint/copied:");
});

test("a changelog fragment named like a licence file is not a copied folder", () => {
  setup({ modules: [] });
  mkdirSync(join(root, "changes"), { recursive: true });
  writeFileSync(join(root, "changes", "licence-gate.md"), "---\nsection: Added\n---\n\n## en\n\nA licence gate.\n");
  const r = run();
  expect(r.err).toBe("");
  expect(r.code).toBe(0);
});

test("NOTICE brace lists and licence file paths cover a folder", () => {
  setup({ modules: [], copied: { "lint/n/a": MIT, "lint/n/b": MIT, "lint/n/c": MIT }, notice: "vxc\nlint/n/{a,b}/ are ports. lint/n/c/LICENSE is the text.\n" });
  expect(run().code).toBe(0);
});

test("a reviewed exception admits a module, and a stale one fails", () => {
  const exceptions = [{ module: "example.com/gpl", version: "v1.0.0", licence: "GPL-3.0 build tool only", reason: "not linked into a shipped binary" }];
  setup({ modules: [{ name: "example.com/gpl", files: { LICENSE: GPL } }], exceptions });
  expect(run().code).toBe(0);
  setup({ modules: [{ name: "example.com/ok", files: { LICENSE: MIT } }], exceptions });
  const r = run();
  expect(r.code).toBe(1);
  expect(r.err).toContain("stale exception example.com/gpl@v1.0.0");
});

test("an exception without a reason fails", () => {
  setup({ modules: [], exceptions: [{ module: "example.com/gpl", version: "v1.0.0", licence: "GPL-3.0", reason: "" }] });
  expect(run().err).toContain("needs module, version, licence and reason");
});

test("a NOTICE file of a linked module must be reproduced in NOTICE", () => {
  const mod = { name: "example.com/apache", files: { LICENSE: APACHE, NOTICE: "Example product\nCopyright 2012 Example Authors" } };
  setup({ modules: [mod] });
  const r = run();
  expect(r.code).toBe(1);
  expect(r.err).toContain("its NOTICE file is not reproduced in NOTICE");
  setup({ modules: [mod], notice: "vxc\n\nexample.com/apache NOTICE:\n    Example product\n    Copyright 2012 Example Authors\n" });
  expect(run().code).toBe(0);
});

test("a pointer file beside an MIT file does not make the module unknown", () => {
  setup({ modules: [{ name: "example.com/dual", files: { "LICENSE-MIT": MIT, UNLICENSE: UNLICENSE, COPYING: "This project is dual licensed under the Unlicense and MIT licenses." } }] });
  expect(run().code).toBe(0);
});

test("a copied folder whose LICENSE is GPL fails even when NOTICE names it", () => {
  setup({ modules: [], copied: { "lint/copied": GPL }, notice: "vxc\nlint/copied/ is example.com/up.\n" });
  const r = run();
  expect(r.code).toBe(1);
  expect(r.err).toContain("lint/copied: licence file is GPL-family, which is not allowed");
});

test("a reviewed local exception admits a copied folder", () => {
  const exceptions = [{ module: "lint/copied", version: "local", licence: "GPL-3.0", reason: "test data only" }];
  setup({ modules: [], copied: { "lint/copied": GPL }, notice: "vxc\nlint/copied/ is example.com/up.\n", exceptions });
  expect(run().code).toBe(0);
});

test("a GPL licence file in a linked package directory fails under an MIT root", () => {
  setup({ modules: [{ name: "example.com/deep", files: { LICENSE: MIT, "sub/pkg/LICENSE": GPL }, linked: ["sub/pkg"] }] });
  const r = run();
  expect(r.code).toBe(1);
  expect(r.err).toContain("example.com/deep@v1.0.0: licence GPL-family in sub/pkg/LICENSE is not allowed");
});

test("a GPL licence file in a directory with no linked package is not scanned", () => {
  setup({ modules: [{ name: "example.com/deep", files: { LICENSE: MIT, "other/LICENSE": GPL, "sub/pkg/x.go": "package x" }, linked: ["sub/pkg"] }] });
  expect(run().code).toBe(0);
});

test("a GPL licence file in a parent of a linked package fails", () => {
  setup({ modules: [{ name: "example.com/deep", files: { LICENSE: MIT, "sub/LICENSE": GPL, "sub/pkg/x.go": "package x" }, linked: ["sub/pkg"] }] });
  expect(run().code).toBe(1);
});

test("a NOTICE file in a linked subdirectory must be reproduced", () => {
  setup({ modules: [{ name: "example.com/deep", files: { LICENSE: MIT, "sub/NOTICE": "Sub product notice" }, linked: ["sub"] }] });
  expect(run().err).toContain("sub/NOTICE file is not reproduced");
});

test("a pointer file beside a recognised licence must not name a copyleft licence", () => {
  setup({ modules: [{ name: "example.com/ptr", files: { LICENSE: MIT, COPYING: "See the GNU GPL." } }] });
  expect(run().code).toBe(1);
});

test("a pointer file that names no licence fails even beside a recognised one", () => {
  setup({ modules: [{ name: "example.com/ptr", files: { LICENSE: MIT, COPYING: "dual licensed" } }] });
  const r = run();
  expect(r.code).toBe(1);
  expect(r.err).toContain("COPYING");
});

test("a pointer file alone is unknown", () => {
  setup({ modules: [{ name: "example.com/ptr", files: { COPYING: "This project is licensed under the MIT license." } }] });
  expect(run().code).toBe(1);
});

test("identify tells the allowed licences apart", () => {
  expect(identify(MIT)).toEqual(["MIT"]);
  expect(identify(APACHE)).toEqual(["Apache-2.0"]);
  expect(identify(BSD3)).toEqual(["BSD-3-Clause"]);
  expect(identify(BSD2)).toEqual(["BSD-2-Clause"]);
  expect(identify(ISC)).toEqual(["ISC"]);
  expect(identify(ZERO)).toEqual(["0BSD"]);
  expect(identify(UNLICENSE)).toEqual(["Unlicense"]);
  expect(identify(GPL)).toEqual(["GPL-family"]);
  expect(identify("Mozilla Public License Version 2.0")).toEqual(["MPL"]);
  expect(identify("all rights reserved")).toEqual(["UNKNOWN"]);
});

test("a copied folder the vendored-code manifest lists passes", () => {
  setup({ modules: [], notice: "vxc\nlint/copied/ is example.com/up, MIT.\n", copied: { "lint/copied": MIT }, manifest: ["lint/copied"] });
  const r = run();
  expect(r.err).toBe("");
  expect(r.code).toBe(0);
});

test("a copied folder missing from the vendored-code manifest fails", () => {
  setup({ modules: [], notice: "vxc\nlint/copied/ is example.com/up, MIT.\n", copied: { "lint/copied": MIT }, manifest: [] });
  const r = run();
  expect(r.code).toBe(1);
  expect(r.err).toContain("lint/copied: holds a LICENSE file but tools/vendored-code.json does not list it");
});

test("a vendored-code manifest entry without a licence folder fails", () => {
  setup({ modules: [], notice: "vxc\n", manifest: ["lint/gone"] });
  const r = run();
  expect(r.code).toBe(1);
  expect(r.err).toContain("tools/vendored-code.json: lint/gone holds no licence file");
});

const GO_HEADER = "// Copyright 2009 The Go Authors. All rights reserved.\n// Use of this source code is governed by a BSD-style\n// license that can be found in the LICENSE file.\n\npackage p\n";

test("Go Authors code with no licence file in its folder or a parent fails", () => {
  setup({ modules: [], notice: "vxc\n", manifest: [], sources: { "fmt/internal/diff/diff.go": GO_HEADER } });
  const r = run();
  expect(r.code).toBe(1);
  expect(r.err).toContain("fmt/internal/diff: diff.go carries a Go Authors copyright but no licence file");
});

test("Go Authors code under a listed folder with the Go licence passes, nested folders included", () => {
  setup({
    modules: [],
    notice: "vxc\nfmt/internal/align/LICENSE is the Go licence.\n",
    copied: { "fmt/internal/align": BSD3 },
    manifest: ["fmt/internal/align"],
    sources: { "fmt/internal/align/align.go": GO_HEADER, "fmt/internal/align/aligntest/a.go": "// Code generated; DO NOT EDIT.\n" + GO_HEADER },
  });
  const r = run();
  expect(r.err).toBe("");
  expect(r.code).toBe(0);
});

test("the exempt folder and a Go Authors mention outside the header pass", () => {
  setup({
    modules: [],
    notice: "vxc\n",
    manifest: [],
    sources: { "tools/release/sbom/main.go": GO_HEADER, "kit/x/x.go": 'package x\n\nconst c = "Copyright 2009 The Go Authors"\n' },
  });
  const r = run();
  expect(r.err).toBe("");
  expect(r.code).toBe(0);
});
