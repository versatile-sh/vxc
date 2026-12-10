import { afterAll, beforeAll, describe, expect, test } from "bun:test";
import { GlobalRegistrator } from "@happy-dom/global-registrator";
import { join } from "node:path";
import { renderToString } from "react-dom/server";
import { buildSavings } from "../app/lib/race";
import { defaultTeam, project, type Savings, type Team } from "../app/lib/race-model";
import { savingsCopy } from "../app/lib/savings-copy";
import { FIELD_SPECS, num, stat, usd, usdYear, viewOf } from "../app/lib/savings-view";

beforeAll(() => GlobalRegistrator.register({ width: 1280, height: 800 }));
afterAll(() => GlobalRegistrator.unregister());

type Lang = "en" | "pt-br";

const bench = join(import.meta.dir, "../../benchmarks");
const data: Record<Lang, Savings> = { en: buildSavings(bench, "en", () => true), "pt-br": buildSavings(bench, "pt-br", () => true) };
const LABELS = ["engineers", "prsPerDay", "runsPerPr", "deploysPerDay", "days", "usdPerMinute"] as const;

type Scope = { requestAnimationFrame?: unknown; cancelAnimationFrame?: unknown; IS_REACT_ACT_ENVIRONMENT?: boolean };

async function mount(lang: Lang, options: { reduced?: boolean; savings?: Savings } = {}) {
  const React = await import("react");
  const { createRoot } = await import("react-dom/client");
  const { act } = await import("react");
  const { SavingsCalculator } = await import("../app/components/savings");
  const scope = globalThis as Scope;
  scope.IS_REACT_ACT_ENVIRONMENT = true;
  const realMedia = window.matchMedia;
  const realFrame = { request: scope.requestAnimationFrame, cancel: scope.cancelAnimationFrame };
  window.matchMedia = ((query: string) => ({ matches: Boolean(options.reduced) && query.includes("reduce"), media: query, onchange: null, addEventListener() {}, removeEventListener() {}, addListener() {}, removeListener() {}, dispatchEvent: () => false })) as typeof window.matchMedia;
  let queue = new Map<number, FrameRequestCallback>();
  let ids = 0;
  scope.requestAnimationFrame = (callback: FrameRequestCallback) => {
    ids += 1;
    queue.set(ids, callback);
    return ids;
  };
  scope.cancelAnimationFrame = (id: number) => void queue.delete(id);
  const savings = options.savings ?? data[lang];
  const host = document.createElement("div");
  document.body.append(host);
  const root = createRoot(host);
  await act(() => root.render(React.createElement(SavingsCalculator, { data: savings, lang })));
  const frame = (time: number) =>
    act(() => {
      const due = [...queue.values()];
      queue.clear();
      for (const callback of due) callback(time);
    });
  const set = (input: HTMLInputElement, value: string) =>
    act(() => {
      Object.getOwnPropertyDescriptor(window.HTMLInputElement.prototype, "value")!.set!.call(input, value);
      input.dispatchEvent(new window.Event("input", { bubbles: true }));
    });
  const click = (button: Element) => act(() => (button as HTMLElement).click());
  const pick = async (box: Element, index: number) => {
    await click(box.querySelector('[role="combobox"]')!);
    await click(box.querySelectorAll('[role="option"]')[index]!);
  };
  const custom = () => click(host.querySelector('.savings-pricing [data-value="custom"]')!);
  const fields = () => [...host.querySelectorAll<HTMLElement>(".savings-field")];
  const field = (id: (typeof LABELS)[number]) => fields()[LABELS.indexOf(id)]!;
  const number = (id: (typeof LABELS)[number]) => field(id).querySelector<HTMLInputElement>('input[type="number"]')!;
  const range = (id: (typeof LABELS)[number]) => field(id).querySelector<HTMLInputElement>('input[type="range"]')!;
  const text = (selector: string) => host.querySelector(selector)?.textContent ?? "";
  const finish = async () => {
    await act(() => root.unmount());
    host.remove();
    window.matchMedia = realMedia;
    scope.requestAnimationFrame = realFrame.request;
    scope.cancelAnimationFrame = realFrame.cancel;
  };
  return { host, act, frame, pending: () => queue.size, set, pick, custom, click, fields, field, number, range, text, finish, data: savings };
}

const start = (savings: Savings): Team => ({ ...defaultTeam, usdPerMinute: savings.usdPerMinute });
const first = (savings: Savings) => savings.steps.filter((s) => s.options.length).map((s) => s.options[0]!.measured);

function expected(savings: Savings, change: Partial<Team> = {}, measured = first(savings)) {
  return viewOf({ ...start(savings), ...change }, measured, savings.wattsPerCpu);
}

const digits = (shown: string) => Number(shown.replace(/[^\d]/g, ""));

describe("the savings calculator", () => {
  test("recomputes every output from the inputs: change the engineers and the dollars, the year, the tiles and the bars follow the projection", async () => {
    const view = await mount("en", { reduced: true });
    const before = expected(view.data);
    expect(view.text(".savings-hero .sr-only")).toBe(`${usd("en", before.projection.usd)} ${savingsCopy.en.heroUnit}. ${savingsCopy.en.year(usdYear("en", before.yearUsd))}`);
    await view.set(view.number("engineers"), "250");
    const after = expected(view.data, { engineers: 250 });
    const p = after.projection;
    expect(p.usd).not.toBe(before.projection.usd);
    expect(view.text(".savings-hero .sr-only")).toBe(`${usd("en", p.usd)} ${savingsCopy.en.heroUnit}. ${savingsCopy.en.year(usdYear("en", p.usd * 12))}`);
    expect(view.text(".savings-hero-num")).toBe(usd("en", p.usd));
    expect(view.text(".savings-year")).toBe(savingsCopy.en.year(usdYear("en", p.usd * 12)));
    const tiles = [...view.host.querySelectorAll(".savings-tile")].map((tile) => tile.querySelector(".savings-tile-value")!.textContent);
    expect(tiles).toEqual([stat("en", p.ciMinutes), stat("en", p.waitHours), stat("en", p.cpuHours), stat("en", p.kwh)]);
    expect(view.text(".savings-note")).toBe(savingsCopy.en.pipelines(num("en", p.pipelines), num("en", p.prRuns)));
    await view.finish();
  });

  test("recomputes when a pipeline scenario is chosen, from the recorded run of that scenario", async () => {
    const view = await mount("en", { reduced: true });
    const step = view.data.steps.find((s) => s.options.length > 1)!;
    const other = step.options[1]!;
    const box = view.host.querySelector(`.savings-step:nth-child(${view.data.steps.filter((s) => s.options.length).indexOf(step) + 1}) .select`)!;
    const reserved = () => view.host.querySelector<HTMLElement>(".savings-hero")!.style.getPropertyValue("--hero-ch");
    const slot = reserved();
    expect(Number(slot)).toBeGreaterThanOrEqual(6);
    await view.pick(box, 1);
    expect(reserved()).toBe(slot);
    const measured = view.data.steps.filter((s) => s.options.length).map((s) => (s === step ? other.measured : s.options[0]!.measured));
    const after = expected(view.data, {}, measured);
    expect(after.projection.usd).not.toBe(expected(view.data).projection.usd);
    expect(view.text(".savings-hero-num")).toBe(usd("en", after.projection.usd));
    expect(view.text(".savings-tile-value")).toBe(stat("en", after.projection.ciMinutes));
    await view.set(view.number("engineers"), "9999");
    expect(reserved()).toBe(slot);
    await view.finish();
  });

  test("draws the bars from the projection: before is whole, after is its share, both in minutes a month", async () => {
    const view = await mount("en", { reduced: true });
    const check = () => {
      const bars = [...view.host.querySelectorAll<HTMLElement>(".savings-bar")];
      return bars.map((bar) => ({ side: bar.dataset.side, share: Number(bar.querySelector<HTMLElement>(".savings-bar-fill")!.style.getPropertyValue("--share")), value: bar.querySelector(".savings-bar-value")!.textContent }));
    };
    const v = expected(view.data);
    expect(check()).toEqual([
      { side: "before", share: 1, value: `${stat("en", v.beforeMinutes)} min` },
      { side: "after", share: v.afterShare, value: `${stat("en", v.afterMinutes)} min` },
    ]);
    expect(v.beforeMinutes - v.afterMinutes).toBeCloseTo(v.projection.ciMinutes, 6);
    await view.set(view.number("days"), "10");
    const w = expected(view.data, { days: 10 });
    expect(check()[1]!.share).toBeCloseTo(w.afterShare, 9);
    expect(check()[0]!.value).toBe(`${stat("en", w.beforeMinutes)} min`);
    await view.finish();
  });

  test("keeps the bars whole and empty, never NaN, when the team runs no pipeline", async () => {
    const view = await mount("en", { reduced: true });
    await view.set(view.number("engineers"), "0");
    await view.set(view.number("deploysPerDay"), "0");
    const shares = [...view.host.querySelectorAll<HTMLElement>(".savings-bar-fill")].map((fill) => fill.style.getPropertyValue("--share"));
    expect(shares).toEqual(["0", "0"]);
    expect(view.text(".savings-hero-num")).toBe("$0");
    await view.finish();
  });

  test("jumps to the new dollars under reduced motion, with no frame asked for", async () => {
    const view = await mount("en", { reduced: true });
    await view.set(view.number("engineers"), "400");
    expect(view.text(".savings-hero-num")).toBe(usd("en", expected(view.data, { engineers: 400 }).projection.usd));
    expect(view.pending()).toBe(0);
    await view.finish();
  });

  test("counts up to the new dollars otherwise: through values between the old and the new one, ending on the exact figure", async () => {
    const view = await mount("en");
    const from = expected(view.data).projection.usd;
    const to = expected(view.data, { engineers: 400 }).projection.usd;
    await view.set(view.number("engineers"), "400");
    expect(view.pending()).toBe(1);
    expect(view.text(".savings-hero-num")).toBe(usd("en", from));
    const shown: number[] = [];
    for (const at of [1000, 1100, 1250, 1400, 1550]) {
      await view.frame(at);
      shown.push(digits(view.text(".savings-hero-num")));
    }
    expect(Math.round(from)).toBeLessThanOrEqual(shown[0]!);
    for (let i = 1; i < shown.length; i += 1) expect(shown[i]!).toBeGreaterThanOrEqual(shown[i - 1]!);
    expect(shown.some((value) => value > Math.round(from) && value < Math.round(to))).toBe(true);
    await view.frame(1600);
    expect(view.text(".savings-hero-num")).toBe(usd("en", to));
    expect(view.pending()).toBe(0);
    await view.finish();
  });

  test("announces only the final figure: the live text is the end value from the first moment and never changes during the count", async () => {
    const view = await mount("en");
    const live = view.host.querySelector(".savings-hero")!;
    expect(live.getAttribute("aria-live")).toBe("polite");
    expect(live.getAttribute("aria-atomic")).toBe("true");
    await view.set(view.number("engineers"), "400");
    const final = `${usd("en", expected(view.data, { engineers: 400 }).projection.usd)} ${savingsCopy.en.heroUnit}. ${savingsCopy.en.year(usdYear("en", expected(view.data, { engineers: 400 }).yearUsd))}`;
    const announced = () => live.querySelector(".sr-only")!.textContent;
    expect(announced()).toBe(final);
    for (const at of [0, 150, 300, 450]) {
      await view.frame(at);
      expect(announced()).toBe(final);
    }
    const drawn = [...live.children].filter((node) => !node.classList.contains("sr-only"));
    expect(drawn.length).toBeGreaterThan(0);
    for (const node of drawn) expect(node.getAttribute("aria-hidden")).toBe("true");
    await view.finish();
  });

  test("restarts the count from where it had got to when another change arrives mid-way", async () => {
    const view = await mount("en");
    await view.set(view.number("engineers"), "400");
    await view.frame(0);
    await view.frame(200);
    const middle = digits(view.text(".savings-hero-num"));
    await view.set(view.number("engineers"), "50");
    expect(view.pending()).toBe(1);
    expect(digits(view.text(".savings-hero-num"))).toBe(middle);
    await view.frame(5000);
    await view.frame(5100);
    expect(digits(view.text(".savings-hero-num"))).toBeLessThan(middle);
    await view.frame(5600);
    expect(view.text(".savings-hero-num")).toBe(usd("en", expected(view.data, { engineers: 50 }).projection.usd));
    await view.finish();
  });

  describe("the slider and the number", () => {
    test("are one value: typing moves the slider and dragging fills the input", async () => {
      const view = await mount("en", { reduced: true });
      expect(view.range("engineers").value).toBe("100");
      expect(view.number("engineers").value).toBe("100");
      await view.set(view.number("engineers"), "250");
      expect(view.range("engineers").value).toBe("250");
      expect(view.field("engineers").querySelector<HTMLElement>(".savings-slider")!.style.getPropertyValue("--p")).toBe(String(249 / 499));
      await view.set(view.range("engineers"), "300");
      expect(view.number("engineers").value).toBe("300");
      expect(view.text(".savings-hero-num")).toBe(usd("en", expected(view.data, { engineers: 300 }).projection.usd));
      await view.custom();
      await view.set(view.range("usdPerMinute"), "0.02");
      expect(view.number("usdPerMinute").value).toBe("0.02");
      await view.finish();
    });

    test("let a typed value leave the range: the slider parks at its end and the input keeps the number", async () => {
      const view = await mount("en", { reduced: true });
      await view.set(view.number("engineers"), "9999");
      expect(view.number("engineers").value).toBe("9999");
      expect(view.range("engineers").value).toBe("500");
      expect(view.field("engineers").querySelector<HTMLElement>(".savings-slider")!.style.getPropertyValue("--p")).toBe("1");
      expect(view.text(".savings-hero-num")).toBe(usd("en", expected(view.data, { engineers: 9999 }).projection.usd));
      await view.finish();
    });

    test("have the range the brief names on every field", async () => {
      const view = await mount("en", { reduced: true });
      await view.custom();
      for (const id of LABELS) {
        const slider = view.range(id);
        expect([Number(slider.min), Number(slider.max), Number(slider.step)]).toEqual([FIELD_SPECS[id].min, FIELD_SPECS[id].max, FIELD_SPECS[id].step]);
      }
      await view.finish();
    });

    test("share one label, the one the input is tied to", async () => {
      for (const lang of ["en", "pt-br"] as const) {
        const view = await mount(lang, { reduced: true });
        await view.custom();
        for (const id of LABELS) {
          const field = view.field(id);
          const label = field.querySelector("label")!;
          expect(label.textContent).toBe(savingsCopy[lang].fields[id]);
          expect(label.getAttribute("for")).toBe(view.number(id).id);
          expect(view.range(id).getAttribute("aria-labelledby")).toBe(label.id);
          expect(view.range(id).id).toBe("");
        }
        await view.finish();
      }
    });

    test("say the price in dollars for a screen reader", async () => {
      const view = await mount("en", { reduced: true });
      await view.custom();
      expect(view.range("usdPerMinute").getAttribute("aria-valuetext")).toBe("$0.012");
      expect(view.range("engineers").hasAttribute("aria-valuetext")).toBe(false);
      await view.finish();
    });
  });

  describe("the price of a runner minute", () => {
    test("comes from a GitHub runner by default with no price slider, and from the reader's own price on the other tab", async () => {
      const view = await mount("en", { reduced: true });
      expect(view.host.querySelectorAll(".savings-field")).toHaveLength(5);
      expect(view.host.querySelector(".savings-pricing .select")).not.toBeNull();
      await view.custom();
      expect(view.host.querySelectorAll(".savings-field")).toHaveLength(6);
      expect(view.host.querySelector(".savings-pricing .select")).toBeNull();
      await view.finish();
    });
  });

  describe("an invalid text", () => {
    test("marks the field invalid, counts as 0 in the maths and says why for a screen reader", async () => {
      const view = await mount("en", { reduced: true });
      const input = view.number("engineers");
      expect(input.hasAttribute("aria-invalid")).toBe(false);
      await view.set(input, "");
      expect(input.getAttribute("aria-invalid")).toBe("true");
      expect(view.text(".savings-hero-num")).toBe(usd("en", expected(view.data, { engineers: 0 }).projection.usd));
      const hint = document.getElementById(input.getAttribute("aria-describedby")!);
      expect(hint?.textContent).toBe(savingsCopy.en.invalid);
      expect(hint?.classList.contains("sr-only")).toBe(true);
      expect(view.range("engineers").value).toBe("1");
      await view.set(input, "-3");
      expect(input.getAttribute("aria-invalid")).toBe("true");
      expect(view.text(".savings-hero-num")).toBe(usd("en", expected(view.data, { engineers: 0 }).projection.usd));
      await view.set(input, "80");
      expect(input.hasAttribute("aria-invalid")).toBe(false);
      expect(input.hasAttribute("aria-describedby")).toBe(false);
      expect(view.text(".savings-hero-num")).toBe(usd("en", expected(view.data, { engineers: 80 }).projection.usd));
      await view.finish();
    });

    test("does not crash the maths on a field that is empty at every input at once", async () => {
      const view = await mount("pt-br", { reduced: true });
      await view.custom();
      for (const id of LABELS) await view.set(view.number(id), "");
      expect(view.host.querySelectorAll('input[aria-invalid="true"]').length).toBe(6);
      expect(view.text(".savings-hero-num")).toBe(usd("pt-br", 0));
      expect(view.text(".savings-tile-value")).not.toContain("NaN");
      expect(view.text(".savings-bar-value")).not.toContain("NaN");
      await view.finish();
    });
  });

  describe("the stepper", () => {
    test("moves one step with no float drift, and stops at the minimum", async () => {
      const view = await mount("en", { reduced: true });
      await view.custom();
      const [minus, plus] = [...view.field("usdPerMinute").querySelectorAll("button")];
      await view.click(plus!);
      expect(view.number("usdPerMinute").value).toBe("0.013");
      await view.click(minus!);
      await view.click(minus!);
      expect(view.number("usdPerMinute").value).toBe("0.011");
      const [downDays] = [...view.field("days").querySelectorAll("button")];
      await view.set(view.number("days"), "1");
      expect(downDays!.getAttribute("aria-disabled")).toBe("true");
      await view.click(downDays!);
      expect(view.number("days").value).toBe("1");
      await view.finish();
    });

    test("names each button for its field and draws them at the 44 pixel button size", async () => {
      const view = await mount("pt-br", { reduced: true });
      const [minus, plus] = [...view.field("prsPerDay").querySelectorAll("button")];
      expect(minus!.getAttribute("aria-label")).toBe(savingsCopy["pt-br"].decrease(savingsCopy["pt-br"].fields.prsPerDay));
      expect(plus!.getAttribute("aria-label")).toBe(savingsCopy["pt-br"].increase(savingsCopy["pt-br"].fields.prsPerDay));
      for (const button of [minus!, plus!]) {
        expect(button.classList.contains("btn-md")).toBe(true);
        expect(button.getAttribute("type")).toBe("button");
      }
      await view.click(plus!);
      expect(view.number("prsPerDay").value).toBe("1.6");
      await view.finish();
    });

    test("turns an invalid text into a valid one at the minimum", async () => {
      const view = await mount("en", { reduced: true });
      await view.set(view.number("engineers"), "");
      const [, plus] = [...view.field("engineers").querySelectorAll("button")];
      await view.click(plus!);
      expect(view.number("engineers").value).toBe("1");
      expect(view.number("engineers").hasAttribute("aria-invalid")).toBe(false);
      await view.finish();
    });
  });

  describe("the groups", () => {
    test("are three fieldsets, each named by its legend, holding the fields the brief names", async () => {
      for (const lang of ["en", "pt-br"] as const) {
        const view = await mount(lang, { reduced: true });
        await view.custom();
        const sets = [...view.host.querySelectorAll("fieldset")];
        expect(sets.map((set) => set.querySelector("legend")!.textContent)).toEqual([savingsCopy[lang].groups.team, savingsCopy[lang].groups.pipeline, savingsCopy[lang].groups.cost]);
        expect(sets.map((set) => [...set.querySelectorAll("label")].map((label) => label.textContent))).toEqual([
          [savingsCopy[lang].fields.engineers, savingsCopy[lang].fields.prsPerDay],
          [savingsCopy[lang].fields.runsPerPr, savingsCopy[lang].fields.deploysPerDay],
          [savingsCopy[lang].fields.days, savingsCopy[lang].fields.usdPerMinute],
        ]);
        for (const set of sets) expect(set.querySelector("legend svg")?.getAttribute("aria-hidden")).toBe("true");
        await view.finish();
      }
    });

    test("keep the price source a quiet note under the Cost group", async () => {
      const view = await mount("en", { reduced: true });
      const cost = view.host.querySelectorAll("fieldset")[2]!;
      const link = cost.querySelector<HTMLAnchorElement>(".savings-source a")!;
      expect(link.getAttribute("href")).toBe(view.data.priceSource);
      expect(link.textContent).toBe(savingsCopy.en.price);
      expect(link.getAttribute("rel")).toBe("noopener noreferrer");
      expect(view.host.querySelectorAll(".savings-source").length).toBe(1);
      await view.finish();
    });
  });

  describe("the stat tiles", () => {
    test("are four, each focusable, named by its figure and label and described by a tooltip that says how it is computed", async () => {
      const view = await mount("en", { reduced: true });
      const tiles = [...view.host.querySelectorAll<HTMLElement>(".savings-tile")];
      expect(tiles.map((tile) => tile.dataset.key)).toEqual(["ciMinutes", "waitHours", "cpuHours", "kwh"]);
      const t = savingsCopy.en;
      const tips = [t.tips.ciMinutes, t.tips.waitHours, t.tips.cpuHours, t.tips.kwh(num("en", view.data.wattsPerCpu, 2))];
      for (const [i, tile] of tiles.entries()) {
        expect(tile.getAttribute("tabindex")).toBe("0");
        expect(tile.getAttribute("role")).toBe("group");
        const tip = document.getElementById(tile.getAttribute("aria-describedby")!)!;
        expect(tip.getAttribute("role")).toBe("tooltip");
        expect(tip.textContent).toBe(tips[i]!);
        const names = tile.getAttribute("aria-labelledby")!.split(" ").map((id) => document.getElementById(id)!.textContent);
        expect(names).toEqual([tile.querySelector(".savings-tile-value")!.textContent, [t.out.ciMinutes, t.out.waitHours, t.out.cpuHours, t.out.kwh][i]!]);
        expect(tile.querySelector("svg")?.getAttribute("aria-hidden")).toBe("true");
      }
      expect(tips[3]).toContain("3.76");
      await view.finish();
    });

    test("open their tooltip on keyboard focus and close it on Escape", async () => {
      const view = await mount("en", { reduced: true });
      const tile = view.host.querySelector<HTMLElement>(".savings-tile")!;
      const tip = document.getElementById(tile.getAttribute("aria-describedby")!)!;
      expect(tip.hasAttribute("data-open")).toBe(false);
      await view.act(() => tile.focus());
      expect(tip.hasAttribute("data-open")).toBe(true);
      await view.act(() => document.dispatchEvent(new window.KeyboardEvent("keydown", { key: "Escape", bubbles: true })));
      expect(tip.hasAttribute("data-open")).toBe(false);
      await view.finish();
    });
  });

  describe("the assumptions", () => {
    test("sit in a disclosure like the other ones, with the text unchanged and a link to the method page under the language's prefix", async () => {
      for (const [lang, href] of [["en", "/docs/learn/benchmark-methodology"], ["pt-br", "/pt-br/docs/learn/benchmark-methodology"]] as const) {
        const view = await mount(lang, { reduced: true });
        const details = view.host.querySelector("details")!;
        expect(details.classList.contains("acc-out")).toBe(true);
        expect(details.hasAttribute("open")).toBe(false);
        expect(details.querySelector("summary")!.textContent).toBe(savingsCopy[lang].assumptionsTitle);
        expect(details.querySelector("p")!.textContent).toBe(savingsCopy[lang].assumptions);
        expect(details.querySelector("a")!.getAttribute("href")).toBe(href);
        expect(details.querySelector("a")!.textContent).toBe(savingsCopy[lang].method);
        await view.finish();
      }
    });

    test("keep the wording the page had before the redesign", () => {
      expect(savingsCopy.en.assumptions).toStartWith("Each pipeline runs lint and format once, one after another, on a 4-core Linux runner;");
      expect(savingsCopy.en.assumptions).toEndWith("CPU energy is 3.76 W per busy vCPU, as the economics model states.");
      expect(savingsCopy["pt-br"].assumptions).toEndWith("A energia de CPU é 3,76 W por vCPU ocupada, como diz o modelo econômico.");
    });
  });

  describe("the pipeline steps", () => {
    test("stay below the result with a scenario select and the records of each step", async () => {
      const view = await mount("en", { reduced: true });
      const steps = view.data.steps.filter((s) => s.options.length);
      const rows = [...view.host.querySelectorAll(".savings-step")];
      expect(rows.length).toBe(steps.length);
      for (const [i, row] of rows.entries()) {
        expect(row.querySelectorAll('[role="option"]').length).toBe(steps[i]!.options.length);
        expect(row.querySelector(".savings-run")!.textContent).toContain("→");
        expect(row.querySelector(".savings-ids a")!.getAttribute("href")).toContain("/");
      }
      const result = view.host.querySelector(".savings-result")!;
      const list = view.host.querySelector(".savings-steps")!;
      expect(result.compareDocumentPosition(list) & 4).toBeTruthy();
      await view.finish();
    });

    test("draw dashes, no crash, when no step has a record", async () => {
      const view = await mount("en", { reduced: true, savings: { ...data.en, steps: [] } });
      expect(view.text(".savings-hero-num")).toBe("—");
      expect(view.text(".savings-year")).toBe("—");
      expect([...view.host.querySelectorAll(".savings-tile-value")].map((el) => el.textContent)).toEqual(["—", "—", "—", "—"]);
      await view.set(view.number("engineers"), "10");
      expect(view.text(".savings-hero-num")).toBe("—");
      await view.finish();
    });
  });

  describe("the languages", () => {
    const shape = (copy: unknown, path = ""): string[] => (typeof copy === "string" || typeof copy === "function" ? [path] : Object.entries(copy as object).flatMap(([key, value]) => shape(value, `${path}.${key}`)));
    const strings = (copy: unknown, path = ""): [string, string][] => (typeof copy === "string" ? [[path, copy]] : typeof copy === "function" ? [] : Object.entries(copy as object).flatMap(([key, value]) => strings(value, `${path}.${key}`)));

    test("have the same keys in English and Portuguese", () => {
      expect(shape(savingsCopy["pt-br"])).toEqual(shape(savingsCopy.en));
    });

    test("leave no English string on the Portuguese page, in its text or its labels", async () => {
      const view = await mount("pt-br", { reduced: true });
      const labels = [...view.host.querySelectorAll("[aria-label]")].map((el) => el.getAttribute("aria-label"));
      const page = `${view.host.textContent}\n${labels.join("\n")}`;
      const pt = new Map(strings(savingsCopy["pt-br"]));
      let checked = 0;
      for (const [path, english] of strings(savingsCopy.en)) {
        const portuguese = pt.get(path)!;
        if (portuguese.includes(english) || english.length < 4) continue;
        checked += 1;
        expect({ path, leftover: page.includes(english) }).toEqual({ path, leftover: false });
      }
      expect(checked).toBeGreaterThan(20);
      expect(page).toContain(savingsCopy["pt-br"].results);
      expect(page).toContain(savingsCopy["pt-br"].groups.cost);
      expect(page).toContain(savingsCopy["pt-br"].tips.kwh("3,76"));
      expect(view.text(".savings-hero-num")).toStartWith("US$");
      await view.finish();
    });

    test("write the English page in English, in its own separators", async () => {
      const view = await mount("en", { reduced: true });
      expect(view.text(".savings-hero-num")).toStartWith("$");
      expect(view.text(".savings-year")).toContain("a year");
      expect(view.host.textContent).toContain(savingsCopy.en.results);
      await view.finish();
    });
  });

  describe("on the server", () => {
    test("renders the final dollars in the first markup and hydrates it unchanged, in both languages", async () => {
      const React = await import("react");
      const { act } = await import("react");
      const { hydrateRoot } = await import("react-dom/client");
      const { SavingsCalculator } = await import("../app/components/savings");
      (globalThis as Scope).IS_REACT_ACT_ENVIRONMENT = true;
      for (const lang of ["en", "pt-br"] as const) {
        const make = () => React.createElement(SavingsCalculator, { data: data[lang], lang });
        const host = document.createElement("div");
        host.innerHTML = renderToString(make());
        document.body.append(host);
        expect(host.querySelector(".savings-hero-num")!.textContent).toBe(usd(lang, expected(data[lang]).projection.usd));
        const before = host.innerHTML;
        const problems: string[] = [];
        const log = console.error;
        console.error = (...args: unknown[]) => void problems.push(args.map(String).join(" ").slice(0, 160));
        await act(async () => {
          hydrateRoot(host, make(), { onRecoverableError: (error) => problems.push(String(error).slice(0, 160)) });
        });
        console.error = log;
        expect({ lang, same: host.innerHTML === before, problems }).toEqual({ lang, same: true, problems: [] });
        host.remove();
      }
    });
  });
});
