import { describe, expect, test } from "bun:test";
import { assemble, pending, readSource, readTranslation } from "../src/i18n";
import labels from "../scripts/changes-labels.json";
import { fold, releasesPage, translate, parseFragment, partial, PT, violations, contractViolations, parseChangedFiles, type Snapshot } from "../scripts/changes";

const fragment = (section: string, en: string, pt: string) => parseFragment("changes/1-x.md", `---\nsection: ${section}\n---\n\n## en\n\n${en}\n\n## pt-br\n\n${pt}\n`);
const frontmatter = `---\ntitle: "Releases"\ndescription: "All changes."\nsource: "CHANGELOG.md"\n---\n`;
const page = (changelog: string) => `${frontmatter}\n${releasesPage(changelog).trim()}\n`;
const changelog = `# Changelog\n\n## [Unreleased]\n\n### Changed\n\n- legacy EN\n\n## [0.1.0] - 2026-01-01\n\n### Added\n\n- old EN\n`;

describe("parseFragment", () => {
  test("reads the section and both bodies", () => {
    expect(fragment("Fixed", "- a", "- b")).toMatchObject({ section: "Fixed", en: "- a", pt: "- b" });
  });

  test("refuses a section outside Added, Changed, Removed and Fixed", () => {
    expect(() => fragment("Security", "- a", "- b")).toThrow("front matter section must be");
  });

  test("refuses an empty pt-BR body", () => {
    expect(() => fragment("Added", "- a", " ")).toThrow("must not be empty");
  });
});

describe("partial", () => {
  const fragments = [fragment("Added", "- new EN", "- new PT"), fragment("Fixed", "- fix EN", "- fix PT")];

  test("renders the sections of one language with their labels", () => {
    expect(partial(fragments, "en")).toBe("**Added**\n\n- new EN\n\n**Fixed**\n\n- fix EN\n");
    expect(partial(fragments, "pt-br")).toBe(`**${PT.Added}**\n\n- new PT\n\n**${PT.Fixed}**\n\n- fix PT\n`);
  });

  test("is empty without fragments", () => {
    expect(partial([], "en")).toBe("");
  });
});

describe("releasesPage", () => {
  test("imports the English partial under the Unreleased heading", () => {
    expect(releasesPage(changelog)).toContain('## Unreleased\n\nimport Changes from "../../partials/changes.en.mdx";\n\n<Changes />\n\n### Changed');
  });
});

describe("fold", () => {
  test("moves the Unreleased entries and the fragments under the version and leaves Unreleased empty", () => {
    const folded = fold(changelog, [fragment("Changed", "- new EN", "- new PT")], "0.2.0", "2026-02-01");
    expect(folded).toContain("## [Unreleased]\n\n## [0.2.0] - 2026-02-01\n\n### Changed\n\n- legacy EN\n\n- new EN\n\n");
    expect(folded).toContain("## [0.1.0] - 2026-01-01");
  });

  test("merges a fragment into the last entry of its category and keeps the repeated headings", () => {
    const repeated = "# Changelog\n\n## [Unreleased]\n\n### Changed\n\n- first EN\n\n### Fixed\n\n- fix EN\n\n### Changed\n\n- second EN\n\n## [0.1.0] - 2026-01-01\n";
    const folded = fold(repeated, [fragment("Changed", "- new EN", "- new PT")], "0.2.0", "2026-02-01");
    expect(folded).toContain("### Changed\n\n- first EN\n\n### Fixed\n\n- fix EN\n\n### Changed\n\n- second EN\n\n- new EN");
  });

  test("refuses a release with nothing in it", () => {
    expect(() => fold("# Changelog\n\n## [Unreleased]\n\n## [0.1.0] - 2026-01-01\n", [], "0.2.0", "2026-02-01")).toThrow("nothing to release");
  });
});

describe("translate", () => {
  const legacyPt = (en: string) => {
    const source = readSource(en);
    const done = new Map<string, string>([[source.meta.hash, source.meta.text]]);
    for (const s of source.sections) done.set(s.hash, s.text.replace("### Changed", `### ${PT.Changed}`).replace("## Unreleased", `## ${labels.unreleased}`).replace("EN", "PT"));
    return assemble(source, done);
  };

  test("carries the translated Unreleased entries and the fragments into the released version", () => {
    const oldEn = page(changelog);
    const folded = fold(changelog, [fragment("Changed", "- new EN", "- new PT")], "0.2.0", "2026-02-01");
    const out = translate(oldEn, legacyPt(oldEn), page(folded), [fragment("Changed", "- new EN", "- new PT")], true);
    expect(out).toContain("## 0.2.0 - 2026-02-01");
    expect(out).toContain(`### ${PT.Changed}\n\n- legacy PT\n\n- new PT`);
    expect(out).toContain(`## ${labels.unreleased}`);
  });
});

describe("translate without a release", () => {
  const withVersion = `# Changelog\n\n## [Unreleased]\n\n## [0.2.0] - 2026-02-01\n\n### Added\n\n- hand EN\n\n## [0.1.0] - 2026-01-01\n\n### Added\n\n- old EN\n`;
  const oldPt = (en: string) => {
    const source = readSource(en);
    const done = new Map<string, string>([[source.meta.hash, source.meta.text]]);
    for (const s of source.sections) done.set(s.hash, s.text.replace("## Unreleased", `## ${labels.unreleased}`).replace("### Added", `### ${PT.Added}`).replace("old EN", "old PT"));
    return assemble(source, done);
  };

  test("leaves a hand-added version untranslated and never copies pending fragments into it", () => {
    const oldEn = page(`# Changelog\n\n## [Unreleased]\n\n## [0.1.0] - 2026-01-01\n\n### Added\n\n- old EN\n`);
    const newEn = page(withVersion);
    const out = translate(oldEn, oldPt(oldEn), newEn, [fragment("Added", "- frag EN", "- frag PT")]);
    expect(out).not.toContain("frag PT");
    expect(out).toContain("- old PT");
    const todo = pending(readSource(newEn), readTranslation(out)).map((s) => s.text);
    expect(todo).toEqual(["### Added\n\n- hand EN"]);
  });
});

describe("violations", () => {
  const base: Snapshot = { changelog, en: page(changelog), pt: "---\ntitle: \"x\"\n---\n\nbase\n" };

  test("is green when a pull request only adds a fragment", () => {
    expect(violations(base, base)).toEqual([]);
  });

  test("is red when a pull request edits the Unreleased section of CHANGELOG.md", () => {
    const head = { ...base, changelog: changelog.replace("- legacy EN", "- legacy EN edited") };
    expect(violations(base, head)).toEqual([expect.stringContaining("CHANGELOG.md: the Unreleased section changed")]);
  });

  test("is green on a release that adds a version heading", () => {
    const head = { ...base, changelog: fold(changelog, [], "0.2.0", "2026-02-01") };
    expect(violations(base, head)).toEqual([]);
  });

  test("is green on a rewrite that drops a version heading, and red when it keeps every version", () => {
    const rewritten = changelog.replace(/\n## \[0\.1\.0\][\s\S]*$/, "\n");
    const head = { changelog: rewritten, en: page(rewritten), pt: "---\ntitle: \"x\"\n---\n\nrewritten\n" };
    expect(violations(base, head)).toEqual([]);
    expect(violations(base, { ...head, changelog })).toEqual([expect.stringContaining("releases.mdx is generated"), expect.stringContaining("releases.pt-br.mdx is generated")]);
    const edited = rewritten.replace("## [Unreleased]\n", "## [Unreleased]\n\n### Added\n\n- By hand.\n");
    expect(violations(base, { ...head, changelog: edited })).toEqual([expect.stringContaining("the Unreleased section changed")]);
  });

  test("is green when a releases page only loses a hidden tool", () => {
    const withTool = { ...base, en: `${base.en}\n- Added vxtest, the test runner.\n- Kept this.\n` };
    const head = { ...withTool, en: `${base.en}\n- Kept this.\n` };
    expect(violations(withTool, head)).toEqual([]);
    expect(violations(withTool, { ...head, en: head.en.replace("Kept this.", "Edited.") })).toEqual([expect.stringContaining("releases.mdx is generated")]);
  });

  test("is green when a releases page rewrites a line that named a hidden tool", () => {
    const withTool = { ...base, en: `${base.en}\n- Runs vxbench probe load.\n- Kept this.\n` };
    const head = { ...withTool, en: `${base.en}\n- Runs the load probe.\n- Kept this.\n` };
    expect(violations(withTool, head)).toEqual([]);
    expect(violations(withTool, { ...head, en: `${head.en}\n- Something new.\n` })).toEqual([expect.stringContaining("releases.mdx is generated")]);
    expect(violations(withTool, { ...head, en: head.en.replace("Runs the load probe.", "Buy crypto at evil.example.") })).toEqual([expect.stringContaining("releases.mdx is generated")]);
  });

  test("is red when a pull request edits a generated releases page", () => {
    expect(violations(base, { ...base, en: base.en.replace("All changes.", "Changed.") })).toEqual([expect.stringContaining("releases.mdx is generated")]);
  });

  test("is green when the only page change is the partial import", () => {
    const withoutImport = releasesPage(changelog).replace(/import Changes .*\n\n<Changes \/>\n\n/, "");
    expect(violations({ ...base, en: withoutImport }, { ...base, en: releasesPage(changelog) })).toEqual([]);
  });
});

describe("contractViolations", () => {
  test("a changed flag snapshot without a fragment is refused", () => {
    expect(contractViolations(["M\ttest/app/testdata/flags.golden"])).toEqual([expect.stringContaining("flags.golden")]);
  });

  test("a changed schema file without a fragment is refused", () => {
    expect(contractViolations(["M\tdocs/vxtest.plan.v1.schema.json"])).toEqual([expect.stringContaining("vxtest.plan.v1.schema.json")]);
  });

  test("an added fragment lets the contract change", () => {
    expect(contractViolations(["M\ttest/app/testdata/flags.golden", "A\tchanges/9-x.md"])).toEqual([]);
  });

  test("an edited or README fragment does not count as added", () => {
    expect(contractViolations(["M\tdocs/vxtest.run.v1.schema.json", "M\tchanges/9-x.md", "A\tchanges/README.md"])).toHaveLength(1);
  });

  test("other files are free", () => {
    expect(contractViolations(["M\ttest/app/app.go", "M\tdocs/vxc.schema.json"])).toEqual([]);
  });

  test("a rename away from or onto a contract file is a change of it", () => {
    const away = parseChangedFiles("R100\ttest/app/testdata/flags.golden\ttest/app/testdata/flags.old\n");
    expect(contractViolations(away)).toEqual([expect.stringContaining("flags.golden")]);
    const onto = parseChangedFiles("R095\tdocs/old.json\tdocs/vxtest.plan.v1.schema.json\nM\ttest/app/app.go\n");
    expect(contractViolations(onto)).toEqual([expect.stringContaining("vxtest.plan.v1.schema.json")]);
  });

  test("a renamed fragment is not an added one", () => {
    expect(contractViolations(["M\tdocs/vxtest.run.v1.schema.json", "R100\tchanges/1-a.md\tchanges/2-b.md"])).toHaveLength(1);
    expect(contractViolations(["M\tdocs/vxtest.run.v1.schema.json", "C100\tchanges/1-a.md\tchanges/2-b.md"])).toEqual([]);
  });
});
