import { expect, test } from "bun:test";
import { markdown } from "../src/pages";
import { escapeMdx, rewriteLinks, sections, siteLink } from "../src/markdown";

test("a repository link becomes its site page, an unknown file its GitHub address", () => {
  expect(siteLink("../../ARCHITECTURE.md", "docs/rules/authoring.md")).toBe("/docs/learn/architecture");
  expect(siteLink("results.md#go", "docs/benchmarks/methodology.md")).toBe("/docs/guide/benchmarks#go");
  expect(siteLink("history.jsonl", "docs/benchmarks/results.md")).toBe("https://github.com/versatile-sh/vxc/blob/main/docs/benchmarks/history.jsonl");
  expect(siteLink("https://semver.org", "CHANGELOG.md")).toBe("https://semver.org");
});

test("links and MDX characters change only outside code", () => {
  expect(rewriteLinks("[a](CHANGELOG.md) `[b](CHANGELOG.md)`", "README.md")).toBe("[a](/docs/guide/releases) `[b](CHANGELOG.md)`");
  expect(escapeMdx("p < 0.05, {x} `{y}`\n```\n{z}\n```")).toBe("p \\< 0.05, \\{x\\} `{y}`\n```\n{z}\n```");
});

test("a document is cut at one heading level, never inside a fence", () => {
  const s = sections("# T\n\nintro\n\n## A\n\none\n\n```\n## not\n```\n\n## B\n\ntwo", 2);
  expect([...s.keys()]).toEqual(["", "A", "B"]);
  expect(s.get("A")).toContain("## not");
});

test("historical release notes name no internal linter", async () => {
  const { neutralNames } = await import("../src/markdown");
  expect(neutralNames("ported from go-lint v0.3.1, same as `vlint -doccomment` and vlint")).toBe("ported from the earlier Versatile rule set, same as the previous linter's doc-comment check and the previous linter");
  expect(neutralNames("joins it afterwards (oxlint does the same with tsgolint), so wall time")).toBe("joins it afterwards, so wall time");
});

test("Markdown omits custom heading IDs and preserves prose and code examples", () => {
  const body = "## Use `go` [#use-go]\nText [#text]\n```md\n## Example [#example]\n```";
  const text = markdown({ lang: "en", slug: "test", url: "/test", title: "Test", description: "Example", body });
  expect(text).toContain(body.replace(" [#use-go]", ""));
});
