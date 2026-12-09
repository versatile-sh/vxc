import { afterAll, beforeAll, describe, expect, test } from "bun:test";
import { GlobalRegistrator } from "@happy-dom/global-registrator";
import { join } from "node:path";

beforeAll(() => GlobalRegistrator.register({ width: 390, height: 800 }));
afterAll(() => GlobalRegistrator.unregister());

const dir = join(import.meta.dir, "../../benchmarks");

describe("the cases view", () => {
  for (const lang of ["en", "pt-br"] as const) {
    test(`renders every case × scenario × repository in ${lang} without an error or a duplicate key`, async () => {
      const React = await import("react");
      const { createRoot } = await import("react-dom/client");
      const { act } = await import("react");
      const { buildBench } = await import("../app/lib/bench");
      const { CasesView } = await import("../app/components/cases-view");
      (globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true;
      window.matchMedia = ((q: string) => ({ matches: true, media: q })) as typeof window.matchMedia;
      const errors: string[] = [];
      const real = console.error;
      console.error = (...args: unknown[]) => errors.push(args.map(String).join(" "));
      const bench = buildBench(dir, lang);
      const host = document.createElement("div");
      document.body.append(host);
      const root = createRoot(host, { onUncaughtError: (e) => errors.push(String(e)), onCaughtError: (e) => errors.push(String(e)) });
      await act(() => root.render(React.createElement(CasesView, { bench, lang })));
      const group = (name: string) => host.querySelector<HTMLElement>(`[data-group="${name}"]`);
      const click = (name: string, value: string) => act(() => group(name)!.querySelector<HTMLElement>(`[data-value="${value}"]`)!.click());
      const values = (name: string) => [...(group(name)?.querySelectorAll<HTMLElement>("[data-value]") ?? [])].map((b) => b.dataset.value!);
      const caseGroup = "case";
      const cases = values(caseGroup);
      expect(cases.length).toBe(bench.cases.length);
      expect([...group(caseGroup)!.querySelectorAll(".segmented-label")].map((l) => l.textContent)).toEqual(cases.map((_, i) => `${lang === "en" ? "Case" : "Caso"} ${i + 1}`));
      let seen = 0;
      for (const c of cases) {
        await click(caseGroup, c);
        const scenarios = values("scenario");
        for (const s of scenarios.length ? scenarios : [""]) {
          if (s) await click("scenario", s);
          const corpora = values("corpus");
          expect(corpora[0]).toBe("all");
          for (const corpus of corpora) {
            await click("corpus", corpus);
            expect(host.querySelector(".case-description")?.textContent?.length).toBeGreaterThan(0);
            expect(host.querySelectorAll(".case-rows li").length).toBeGreaterThan(0);
            seen++;
          }
        }
      }
      await act(() => root.unmount());
      console.error = real;
      expect(errors).toEqual([]);
      expect(seen).toBeGreaterThan(cases.length);
    }, 60_000);
  }
});

describe("a section boundary", () => {
  test("shows a notice in place of a widget that throws and keeps its siblings", async () => {
    const React = await import("react");
    const { createRoot } = await import("react-dom/client");
    const { act } = await import("react");
    const { SectionBoundary } = await import("../app/components/boundary");
    const real = console.error;
    console.error = () => {};
    const Broken = () => {
      throw new Error("bad data");
    };
    const host = document.createElement("div");
    const root = createRoot(host);
    await act(() => root.render(React.createElement("div", null, React.createElement(SectionBoundary, { lang: "en" }, React.createElement(Broken)), React.createElement("p", { id: "sibling" }, "still here"))));
    console.error = real;
    expect(host.querySelector(".section-failed")?.textContent).toContain("could not be shown");
    expect(host.querySelector("#sibling")?.textContent).toBe("still here");
    await act(() => root.unmount());
  });
});

describe("the install tabs", () => {
  test("copy a command for the methods that work and say the others are coming", async () => {
    const React = await import("react");
    const { createRoot } = await import("react-dom/client");
    const { act } = await import("react");
    const { InstallTabs } = await import("../app/components/install-tabs");
    const host = document.createElement("div");
    const root = createRoot(host);
    const tabs = { go: "go install", mise: "mise", script: "Install script", brew: "Homebrew", agent: "Set up with your agent" };
    await act(() => root.render(React.createElement(InstallTabs, { lang: "en", label: "Install", tabs, coming: "Coming soon.", copy: "Copy", copied: "Copied" })));
    expect(host.querySelector(".install-panel .command code")?.textContent).toContain("go install vxc.versatile.sh/cmd/vxc@latest");
    await act(() => host.querySelector<HTMLElement>('[data-value="brew"]')!.click());
    expect(host.querySelector(".install-panel .command")!.getAttribute("data-kind")).toBe("coming");
    expect(host.querySelector(".install-panel .command code")?.textContent).toBe("Coming soon.");
    expect(host.querySelector<HTMLButtonElement>(".install-panel .swap")!.disabled).toBe(true);
    await act(() => root.unmount());
  });

  test("offer the prompt for a coding agent as the last choice, in the same one-line box as a command, without showing the prompt", async () => {
    const React = await import("react");
    const { createRoot } = await import("react-dom/client");
    const { act } = await import("react");
    const { InstallTabs } = await import("../app/components/install-tabs");
    const host = document.createElement("div");
    const root = createRoot(host);
    const tabs = { go: "go install", mise: "mise", script: "Install script", brew: "Homebrew", agent: "Set up with your agent" };
    await act(() => root.render(React.createElement(InstallTabs, { lang: "en", label: "Install", tabs, coming: "Coming soon.", copy: "Copy", copied: "Copied" })));
    const names = [...host.querySelectorAll('[role="tab"]')].map((tab) => tab.getAttribute("data-value"));
    expect(names).toEqual(["go", "mise", "script", "brew", "agent"]);
    expect(host.querySelector('[data-value="agent"]')?.textContent).toBe("Set up with your agent");
    await act(() => host.querySelector<HTMLElement>('[data-value="agent"]')!.click());
    const box = host.querySelector('.command[data-kind="agent"]')!;
    expect(box.classList.contains("command")).toBe(true);
    expect(box.querySelector("code")?.textContent).toBe("Copy a setup prompt for your coding agent");
    expect(box.querySelector(".swap .idle")?.textContent).toBe("Copy");
    expect(box.querySelector('[role="status"]')?.textContent).toBe("");
    expect(box.textContent).not.toContain("go install");
    expect(box.querySelector("textarea, [aria-expanded], .agent-text, .agent-more")).toBeNull();
    expect(box.children).toHaveLength(3);
    await act(() => root.unmount());
  });
});
