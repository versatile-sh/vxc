import { expect, test } from "bun:test";
import { assemble, hollow, pending, protect, readSource, readTranslation, restore } from "../src/i18n";

const pt = `---
title: Arquitetura
description: Como as partes se ligam.
full: true
---

Texto de abertura.

## Rede

Três redes.

\`\`\`bash
# isto é código: ## não é título
docker network ls
\`\`\`

<Mermaid chart={\`
flowchart LR
  a[A<br/>B] --> c
\`} />

## Backup

Todo dia.
`;

test("a page is cut at its headings, never inside code, and its code and components are kept out of the translation", () => {
  const page = readSource(pt);
  expect(page.sections.map((s) => s.text.split("\n")[0])).toEqual(["Texto de abertura.", "## Rede", "## Backup"]);
  expect(page.rest).toEqual(["full: true"]);
  const { text, kept } = protect(page.sections[1]!.text);
  expect(text).toBe("## Rede\n\nTrês redes.\n\n⟦1⟧\n\n⟦2⟧");
  expect(kept[0]).toContain("docker network ls");
  expect(restore("## Network\n\nThree networks.\n\n⟦1⟧\n\n⟦2⟧", kept)).toContain("a[A<br/>B] --> c\n`} />");
  expect(() => restore("## Network\n\n⟦1⟧", kept)).toThrow("lost 1 of 2");
  expect(() => restore("⟦1⟧ ⟦2⟧ ⟦3⟧", kept)).toThrow("⟦3⟧");
});

test("a search title is translated separately from the page heading and invalidates only the metadata", () => {
  const source = readSource(pt.replace("full: true", "seoTitle: Arquitetura do vxc\nfull: true"));
  expect(source.meta.text).toContain("seoTitle: Arquitetura do vxc");
  expect(source.rest).toEqual(["full: true"]);
  const original = readSource(pt);
  const done = new Map([original.meta, ...original.sections].map((s) => [s.hash, s.text]));
  expect(pending(source, done)).toEqual([source.meta]);
});

test("only what changed is pending: editing one section asks for that section alone", () => {
  const page = readSource(pt);
  expect(pending(page, new Map()).length).toBe(4);
  const done = new Map<string, string>([
    [page.meta.hash, "title: Architecture\ndescription: How the parts connect."],
    [page.sections[0]!.hash, "Opening text."],
    [page.sections[1]!.hash, restore("## Network\n\nThree networks.\n\n⟦1⟧\n\n⟦2⟧", protect(page.sections[1]!.text).kept)],
    [page.sections[2]!.hash, "## Backup\n\nEvery day."],
  ]);
  const en = assemble(page, done);
  expect(en).toStartWith("---\ntitle: Architecture\ndescription: How the parts connect.\nfull: true\n---\n");
  expect(en).toContain("docker network ls");
  expect(pending(page, readTranslation(en))).toEqual([]);
  const edited = readSource(pt.replace("Todo dia.", "Todo dia, às 04:17."));
  expect(pending(edited, readTranslation(en)).map((s) => s.text)).toEqual(["## Backup\n\nTodo dia, às 04:17."]);
  expect(() => assemble(edited, readTranslation(en))).toThrow("1 section(s) have no translation");
});

test("a translation that keeps only the heading of a section with text is pending", () => {
  expect(hollow("### Added\n\n- one", "### Adicionado")).toBe(true);
  expect(hollow("### Added\n\n- one", "")).toBe(true);
  expect(hollow("### Added\n\n- one", "### Adicionado\n\n- um")).toBe(false);
  expect(hollow("### Added", "### Adicionado")).toBe(false);
  const page = readSource("Intro.\n\n### Added\n\n- one\n");
  const done = new Map<string, string>([[page.meta.hash, ""], [page.sections[0]!.hash, "Introdução."], [page.sections[1]!.hash, "### Adicionado"]]);
  expect(pending(page, done).map((s) => s.text)).toEqual(["### Added\n\n- one"]);
});
