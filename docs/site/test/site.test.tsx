import { afterAll, beforeAll, describe, expect, test } from "bun:test";
import { GlobalRegistrator } from "@happy-dom/global-registrator";
import type { ReactElement } from "react";
import { RootProvider } from "fumadocs-ui/provider/react-router";
import { i18nProvider } from "fumadocs-ui/i18n";
import { agentPrompt } from "../app/lib/agent-prompt";
import { homeCopy } from "../app/lib/home-copy";
import { prefix, type Lang } from "../app/lib/i18n";
import { translations } from "../app/lib/layout.shared";
import { withGo } from "../app/lib/shared";
import Home, { loader, meta } from "../app/routes/home";
import NotFound from "../app/routes/not-found";
import { hiddenTools, isToolListed, previewTools } from "../src/visibility";
import { give } from "./choices";

const copied: string[] = [];

beforeAll(async () => {
  GlobalRegistrator.register({ width: 1280, height: 800 });
  await import("../app/home/savings");
  Object.defineProperty(navigator, "clipboard", { configurable: true, value: { writeText: (text: string) => Promise.resolve(void copied.push(text)) } });
});
afterAll(() => GlobalRegistrator.unregister());

async function mount(view: ReactElement, lang: Lang, path = prefix(lang) || "/") {
  const { act } = await import("react");
  const { createRoot } = await import("react-dom/client");
  const { createMemoryRouter, RouterProvider } = await import("react-router");
  (globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true;
  const element = <RootProvider theme={{ enabled: false }} i18n={i18nProvider(translations, lang)}>{view}</RootProvider>;
  const router = createMemoryRouter([{ path: lang === "en" ? "*" : ":lang/*", element }], { initialEntries: [path] });
  const host = document.createElement("div");
  document.body.append(host);
  const root = createRoot(host);
  await act(() => root.render(<RouterProvider router={router} />));
  const click = (el: Element) => act(async () => void (el as HTMLElement).click());
  const fill = (control: HTMLInputElement, value: string) => act(async () => give(control, value));
  const unmount = async () => {
    await act(() => root.unmount());
    host.remove();
    router.dispose();
  };
  return { host, click, fill, unmount };
}

const home = (lang: Lang) => {
  const data = loader({ params: { lang: lang === "en" ? undefined : lang } });
  return { data, view: <Home loaderData={data} /> };
};

for (const lang of ["en", "pt-br"] as const) {
  describe(`the ${lang} home`, () => {
    test("has one first heading and shows the numbers of its loader", async () => {
      const { data, view } = home(lang);
      const page = await mount(view, lang);
      expect(page.host.querySelectorAll("h1")).toHaveLength(1);
      expect(page.host.querySelectorAll(".vxc-lanes > div")).toHaveLength(data.races[0]!.bars.length);
      const counts = [...page.host.querySelectorAll(".vxc-counts dd")].map((cell) => Number(cell.textContent));
      expect(counts).toEqual([data.same!.identical, data.same!.known, data.same!.different]);
      expect(page.host.querySelectorAll(".vxc-cells > span")).toHaveLength(data.same!.total);
      await page.unmount();
    });

    test("asks the questions its search metadata lists", async () => {
      const { data, view } = home(lang);
      const faq = JSON.stringify(meta({ loaderData: data } as unknown as Parameters<typeof meta>[0]));
      const listed = [...faq.matchAll(/"@type":"Question","name":("(?:\\.|[^"\\])*")/g)].map((match) => JSON.parse(match[1]!) as string);
      const page = await mount(view, lang);
      const asked = [...page.host.querySelectorAll(".vxc-questions summary")].map((summary) => withGo(summary.textContent!));
      expect(asked.length).toBeGreaterThan(0);
      expect(asked).toEqual(listed);
      await page.unmount();
    });

    test("never shows a hidden tool, and marks a tool in preview with a badge", async () => {
      const { view } = home(lang);
      const page = await mount(view, lang);
      for (const id of hiddenTools.filter((tool) => !isToolListed(tool))) expect(page.host.textContent).not.toContain(id);
      for (const id of previewTools.filter(isToolListed)) {
        const card = [...page.host.querySelectorAll("ul.vxc-tools a.vxc-tool")].find((link) => link.querySelector("b")!.textContent!.startsWith(id))!;
        expect(card.querySelector(".k-badge")?.textContent).toBe(homeCopy[lang].tools.preview);
      }
      await page.unmount();
    });
  });
}

describe("the race", () => {
  test("stands in the first screen, draws both tools on one scale and keeps its elements when it runs again", async () => {
    const { data, view } = home("en");
    const page = await mount(view, "en");
    const bars = data.races[0]!.bars;
    const slowest = Math.max(...bars.map((bar) => bar.seconds));
    const shares = [...page.host.querySelectorAll<HTMLElement>(".vxc-lanes > div")].map((lane) => Number(lane.style.getPropertyValue("--share")));
    expect(shares).toEqual(bars.map((bar) => bar.seconds / slowest));
    const lanes = page.host.querySelector(".vxc-lanes");
    expect(page.host.querySelector(".vxc-hero")!.contains(lanes)).toBe(true);
    await page.click(page.host.querySelector(".vxc-pick > button")!);
    expect(page.host.querySelector(".vxc-lanes")).toBe(lanes);
    await page.unmount();
  });
});

describe("the install choices", () => {
  test("each copy the command they show, and the agent choice copies the whole prompt", async () => {
    const { view } = home("en");
    const page = await mount(view, "en");
    const close = page.host.querySelector(".vxc-close")!;
    const words = homeCopy.en.install;
    for (const way of ["go", "mise", "script", "agent"] as const) {
      await page.click([...close.querySelectorAll(".k-segment")].find((segment) => segment.textContent === words[way])!.querySelector("input")!);
      const open = close.querySelector(".k-swap > :not([inert])")!;
      await page.click(open.querySelector(".k-copy")!);
      const shown = open.querySelector(".k-command code")!.textContent!;
      expect(copied.at(-1)).toBe(way === "agent" ? agentPrompt("en", "both") : shown);
    }
    await page.unmount();
  });
});

describe("the month of waiting", () => {
  test("changes its sum when a slider moves", async () => {
    const { view } = home("en");
    const page = await mount(view, "en");
    const sum = () => page.host.querySelector(".vxc-sum")!.textContent!;
    const before = sum();
    const engineers = page.host.querySelector<HTMLInputElement>(".vxc-month input[type='range']")!;
    await page.fill(engineers, engineers.max);
    expect(sum()).not.toBe(before);
    await page.unmount();
  });

  test("keeps every input: a key and a slider for each number, the runner, the own price and the scenario of a step", async () => {
    const { data, view } = home("en");
    const page = await mount(view, "en");
    const typed = () => [...page.host.querySelectorAll<HTMLInputElement>(".vxc-field input[type='number']")];
    expect(typed()).toHaveLength(6);
    const [engineers] = typed();
    const before = Number(engineers!.value);
    await page.click(engineers!.nextElementSibling!);
    expect(Number(engineers!.value)).toBe(before + 1);
    expect(page.host.querySelectorAll(".vxc-price select option").length).toBeGreaterThan(10);
    expect(page.host.querySelectorAll(".vxc-steps select")).toHaveLength(data.savings.steps.filter(({ options }) => options.length).length);
    await page.unmount();
  });
});

describe("the header", () => {
  test("marks the page the reader is on and no other", async () => {
    const { SiteHeader } = await import("../app/components/site-header");
    for (const [path, label] of [["/playground", "Playground"], ["/resources", "Resources"], ["/docs/guide/linter", "Guide"], ["/docs/guide/benchmarks", "Benchmarks"]] as const) {
      const page = await mount(<SiteHeader />, "en", path);
      expect([...page.host.querySelectorAll('.k-nav [aria-current="page"]')].map((link) => link.textContent)).toEqual([label]);
      await page.unmount();
    }
  });

  test("keeps a way to the tools and to the sponsor page", async () => {
    const { SiteHeader } = await import("../app/components/site-header");
    const page = await mount(<SiteHeader />, "en", "/resources");
    expect(page.host.querySelector('.vxc-extra button[aria-haspopup="menu"]')!.textContent).toBe("Tools");
    expect(page.host.querySelector('.vxc-extra a[href="/sponsor"]')).not.toBeNull();
    await page.unmount();
  });
});

describe("a page that does not exist", () => {
  for (const lang of ["en", "pt-br"] as const) {
    test(`leads back to the ${lang} docs`, async () => {
      const page = await mount(<NotFound />, lang, `${prefix(lang)}/nope`);
      expect(page.host.querySelectorAll("h1")).toHaveLength(1);
      expect(page.host.querySelector(`main a[href="${prefix(lang)}/docs/guide"]`)).not.toBeNull();
      await page.unmount();
    });
  }
});
