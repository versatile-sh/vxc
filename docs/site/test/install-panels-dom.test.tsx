import { afterAll, beforeAll, describe, expect, test } from "bun:test";
import { GlobalRegistrator } from "@happy-dom/global-registrator";
import { readFileSync } from "node:fs";
import { join } from "node:path";

beforeAll(() => GlobalRegistrator.register({ width: 390, height: 800 }));
afterAll(() => GlobalRegistrator.unregister());

const css = readFileSync(join(import.meta.dir, "../app/app.css"), "utf8");
const TABS = { go: "go install", mise: "mise", script: "Install script", brew: "Homebrew", agent: "Agent" };
const NAMES = Object.keys(TABS);

function rulesOf(text: string, selector: string): string[] {
  const escaped = selector.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");
  return [...text.matchAll(new RegExp(`(?:^|[}\\n])\\s*${escaped}\\s*\\{([^{}]*)\\}`, "g"))].map((match) => match[1]!);
}

function cellProblems(text: string): string[] {
  const problems: string[] = [];
  const panels = rulesOf(text, ".install-panels").join(";");
  const panel = rulesOf(text, ".install-panel").join(";");
  const resting = rulesOf(text, ".install-panel:not([data-on])").join(";");
  const note = rulesOf(text, ".install-coming").join(";");
  if (!/display:\s*grid/.test(panels)) problems.push("the panel area is not a grid");
  if (!/grid-area:\s*1\s*\/\s*1/.test(panel)) problems.push("a panel does not take the one cell");
  if (!/visibility:\s*hidden/.test(resting)) problems.push("a panel that is not chosen is not hidden by visibility");
  if (/(?:^|[;\s])(?:min-height|height|max-height)\s*:/.test(panel)) problems.push("a panel sets its own height");
  if (/display:\s*none/.test(resting)) problems.push("a panel that is not chosen leaves the flow");
  if (/border|min-height|padding/.test(note)) problems.push("the note draws its own box instead of the command box's");
  return problems;
}

describe("the install block", () => {
  test("puts every panel in the one cell of a grid, so the block is as tall as the tallest panel at every tab", () => {
    expect(cellProblems(css)).toEqual([]);
  });

  test("is caught by the guard when a panel leaves the cell or draws a box of its own", () => {
    const bad = css.replace("grid-area: 1 / 1;", "").replace("visibility: hidden;", "display: none;").replace(".install-coming {\n  margin: 0;", ".install-coming {\n  border: 1px dashed gray;\n  margin: 0;");
    expect(cellProblems(bad)).toEqual(["a panel does not take the one cell", "a panel that is not chosen is not hidden by visibility", "a panel that is not chosen leaves the flow", "the note draws its own box instead of the command box's"]);
  });

  test("keeps all five panels in that cell whichever tab is chosen, one of them shown and the others hidden and inert", async () => {
    const React = await import("react");
    const { createRoot } = await import("react-dom/client");
    const { act } = await import("react");
    const { InstallTabs } = await import("../app/components/install-tabs");
    (globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true;
    const host = document.createElement("div");
    document.body.append(host);
    const root = createRoot(host);
    await act(() => root.render(React.createElement(InstallTabs, { lang: "en", label: "Install", tabs: TABS, coming: "Coming soon.", copy: "Copy", copied: "Copied" })));
    for (const chosen of [...NAMES, ...[...NAMES].reverse()]) {
      await act(() => host.querySelector<HTMLElement>(`[data-value="${chosen}"]`)!.click());
      const panels = [...host.querySelectorAll<HTMLElement>(".install-panels > .install-panel")];
      expect(panels).toHaveLength(NAMES.length);
      const shown = panels.filter((panel) => panel.hasAttribute("data-on"));
      expect(shown).toHaveLength(1);
      const tab = host.querySelector<HTMLElement>(`[data-value="${chosen}"]`)!;
      expect(shown[0]!.id).toBe(tab.getAttribute("aria-controls") ?? "");
      expect(shown[0]!.getAttribute("aria-labelledby")).toBe(tab.id);
      expect(shown[0]!.hasAttribute("aria-hidden")).toBe(false);
      expect(shown[0]!.hasAttribute("inert")).toBe(false);
      for (const panel of panels.filter((one) => one !== shown[0])) {
        expect(panel.getAttribute("aria-hidden")).toBe("true");
        expect(panel.hasAttribute("inert")).toBe(true);
      }
    }
    await act(() => root.unmount());
    host.remove();
  });

  test("draws every panel as the same box: the command box, the note as well, never a dashed one", async () => {
    const React = await import("react");
    const { renderToStaticMarkup } = await import("react-dom/server");
    const { InstallTabs } = await import("../app/components/install-tabs");
    const html = renderToStaticMarkup(React.createElement(InstallTabs, { lang: "en", label: "Install", tabs: TABS, coming: "Coming soon.", copy: "Copy", copied: "Copied" }));
    const panels = html.split('class="install-panel"').slice(1);
    expect(panels).toHaveLength(NAMES.length);
    for (const panel of panels) expect(panel).toMatch(/^[^>]*>(?:<div|<p) class="(?:install-coming )?command[ "]/);
    expect(html).toContain('class="install-coming command bubble"');
    expect(css).not.toMatch(/\.install-coming[^{]*\{[^}]*dashed/);
  });
});
