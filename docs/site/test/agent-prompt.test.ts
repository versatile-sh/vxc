import { describe, expect, test } from "bun:test";
import { agentPrompt, agentPromptWords, agentScopeOf, toolModules } from "../app/lib/agent-prompt";

describe("the agent prompt", () => {
  test("installs both tools from the module paths of the guide and names the docs and the agent index", () => {
    const prompt = agentPrompt("en", "both");
    expect(prompt).toContain("go install github.com/versatile-sh/vxc/lint/cmd/vxlint@latest");
    expect(prompt).toContain("go install github.com/versatile-sh/vxc/fmt/cmd/vxfmt@latest");
    expect(prompt).toContain("mise use go:github.com/versatile-sh/vxc/lint/cmd/vxlint@latest");
    expect(prompt).toContain("https://vxc.versatile.sh/docs");
    expect(prompt).toContain("https://vxc.versatile.sh/llms.txt");
    expect(prompt).toContain("golangci-lint");
  });

  test("numbers the four steps in order", () => {
    const steps = agentPrompt("en", "both").split("\n").filter((line) => /^\d\. /.test(line));
    expect(steps.map((line) => line[0])).toEqual(["1", "2", "3", "4"]);
  });

  test("is scoped to one tool without the other", () => {
    const lint = agentPrompt("en", "vxlint");
    expect(lint).toContain(toolModules.vxlint);
    expect(lint).not.toContain(toolModules.vxfmt);
    expect(lint).not.toContain("vxfmt");
    const fmt = agentPrompt("en", "vxfmt");
    expect(fmt).toContain(toolModules.vxfmt);
    expect(fmt).not.toContain("vxlint");
    expect(fmt).not.toContain("golangci-lint");
  });

  test("keeps every command and address verbatim in pt-br", () => {
    const prompt = agentPrompt("pt-br", "both");
    expect(prompt).toContain(`go install ${toolModules.vxlint}@latest`);
    expect(prompt).toContain(`go install ${toolModules.vxfmt}@latest`);
    expect(prompt).toContain("https://vxc.versatile.sh/llms.txt");
    expect(prompt).toContain("vxfmt -l .");
    expect(prompt).not.toBe(agentPrompt("en", "both"));
  });

  test("has no hole in any language or scope", () => {
    for (const lang of ["en", "pt-br"] as const) {
      for (const scope of ["both", "vxlint", "vxfmt"] as const) {
        expect(agentPrompt(lang, scope)).not.toMatch(/undefined|\[object|\$\{/);
      }
    }
  });

  test("has the words of the button in both languages", () => {
    expect(agentPromptWords("en")).toEqual({ button: "Set up with your agent", copy: "Copy the prompt", copied: "Copied: paste it into your agent", more: "Show the whole prompt", less: "Show less" });
    for (const key of ["button", "copy", "copied", "more", "less"] as const) expect(agentPromptWords("pt-br")[key]).not.toBe(agentPromptWords("en")[key]);
  });
});

describe("the pages that carry the prompt", () => {
  test("maps the tool pages and the getting-started guide in either language", () => {
    expect(agentScopeOf("guide/linter/index.mdx")).toBe("vxlint");
    expect(agentScopeOf("guide/linter/index.pt-br.mdx")).toBe("vxlint");
    expect(agentScopeOf("guide/formatter/index.mdx")).toBe("vxfmt");
    expect(agentScopeOf("guide/getting-started.pt-br.mdx")).toBe("both");
  });

  test("leaves every other page without one", () => {
    expect(agentScopeOf("guide/linter/quickstart.mdx")).toBeNull();
    expect(agentScopeOf("guide/benchmarks.mdx")).toBeNull();
  });
});
