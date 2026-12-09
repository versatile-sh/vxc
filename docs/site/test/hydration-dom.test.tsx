import { afterAll, beforeAll, describe, expect, test } from "bun:test";
import { GlobalRegistrator } from "@happy-dom/global-registrator";
import { renderToString } from "react-dom/server";
import type { ReactElement } from "react";

beforeAll(() => GlobalRegistrator.register({ width: 390, height: 800 }));
afterAll(() => GlobalRegistrator.unregister());

const LATE = / data-(?:draw|ready|state)="[^"]*"/g;

async function hydrated(make: () => ReactElement) {
  const { act } = await import("react");
  const { hydrateRoot } = await import("react-dom/client");
  (globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true;
  const host = document.createElement("div");
  host.innerHTML = renderToString(make());
  document.body.append(host);
  const before = host.innerHTML.replace(LATE, "");
  const problems: string[] = [];
  const log = console.error;
  console.error = (...args: unknown[]) => void problems.push(args.map(String).join(" ").slice(0, 160));
  await act(async () => {
    hydrateRoot(host, make(), { onRecoverableError: (error) => problems.push(String(error).slice(0, 160)) });
  });
  console.error = log;
  const after = host.innerHTML.replace(LATE, "");
  host.remove();
  return { before, after, problems };
}

async function surfaces(): Promise<Record<string, () => ReactElement>> {
  const React = await import("react");
  const { markWord } = await import("../app/components/mark");
  const { Gopher } = await import("../app/components/gopher");
  const { InstallTabs } = await import("../app/components/install-tabs");
  const { AgentPromptButton } = await import("../app/components/agent-prompt");
  const { CopyCommand } = await import("../app/components/copy");
  const { ProductIllustration } = await import("../app/components/product-illustration");
  const { Segmented } = await import("../app/components/segmented");
  const tabs = { go: "go install", mise: "mise", script: "Install script", brew: "Homebrew", agent: "Agent" };
  const h = React.createElement;
  return {
    "the hero headline line, with its mark and its gopher": () => h("h1", { className: "display" }, h("span", { className: "roman" }, markWord("High-performance Go tools.", "Go", h(Gopher)))),
    "the hero headline line in Portuguese": () => h("h1", { className: "display" }, h("span", { className: "roman" }, markWord("Ferramentas Go rápidas.", "Go", h(Gopher)))),
    "the install block with the agent tab": () => h(InstallTabs, { lang: "en", label: "Install", tabs, coming: "Coming soon.", copy: "Copy", copied: "Copied" }),
    "the quiet agent link": () => h(AgentPromptButton, { lang: "pt-br", scope: "both" }),
    "the typed install command": () => h(CopyCommand, { command: "go install x", label: "Copy", done: "Copied", typed: true }),
    "an isometric illustration": () => h(ProductIllustration, { id: "vtc" }),
    "a segmented control": () => h(Segmented, { label: "Label", value: "a", options: ["a", "b"], names: { a: "A", b: "B" }, onChange: () => {} }),
  };
}

describe("hydration of the first screen", () => {
  test("keeps the markup the server sent, so no width changes when the page wakes up", async () => {
    const found = await surfaces();
    for (const [name, make] of Object.entries(found)) {
      const result = await hydrated(make);
      expect({ name, same: result.before === result.after, problems: result.problems }).toEqual({ name, same: true, problems: [] });
    }
  });

  test("sees a mismatch when there is one, so the guard cannot pass by being blind", async () => {
    const React = await import("react");
    let renders = 0;
    const Unstable = () => React.createElement("p", null, `render ${++renders}`);
    const result = await hydrated(() => React.createElement(Unstable));
    expect(result.before === result.after && result.problems.length === 0).toBe(false);
  });
});
