import { afterEach, beforeEach, describe, expect, mock, test } from "bun:test";
import { docAsync } from "fumadocs-mdx/runtime/macro";
import { reloadOnce, resolveDocsData } from "../src/docs-data";

const emptyResults = async () => ({ bench: null, grid: null, acceptance: null });

const navigation = {
  url: "https://site/docs/guide?from=home",
  version: "first",
  signal: new AbortController().signal,
  pageData: { title: "Guide" },
  results: undefined as (() => Promise<{ bench: unknown; grid: unknown; acceptance: unknown }>) | undefined,
  preload: async () => {},
};

test("catching a background MDX preload leaves no unhandled rejection", async () => {
  const error = new Error("missing MDX chunk");
  const docs = await docAsync({
    base: "",
    head: { "page.mdx": { frontmatter: { title: "Page" } } },
    body: { "page.mdx": async () => { throw error; } },
  });
  const page = docs.get("page.mdx")!;
  await page.preload().catch(() => {});
  await expect(page.preload()).rejects.toBe(error);
});

test("a page without results waits for its module alone", async () => {
  const ready = Promise.withResolvers<void>();
  const preload = mock(() => ready.promise);
  const result = resolveDocsData({ ...navigation, preload });
  await Promise.resolve();
  expect(preload).toHaveBeenCalledTimes(1);
  expect(Bun.peek.status(result)).toBe("pending");
  ready.resolve();
  expect(await result).toEqual({ title: "Guide", bench: null, grid: null, acceptance: null });
});

test("a page with results loads its module and its results chunk together", async () => {
  const data = { bench: { verdicts: [] }, grid: null, acceptance: null };
  const results = mock(async () => data);
  const preload = mock(navigation.preload);
  const result = await resolveDocsData({ ...navigation, results, preload });
  expect(results).toHaveBeenCalledTimes(1);
  expect(preload).toHaveBeenCalledTimes(1);
  expect(result).toEqual({ title: "Guide", ...data });
});

describe("recovery from a stale page module", () => {
  const original = Object.getOwnPropertyDescriptor(globalThis, "window");
  const assign = mock((_url: string) => {});

  const storage = mock(() => {});

  beforeEach(() => {
    storage.mockClear();
    assign.mockClear();
    const store = new Map<string, string>();
    const sessionStorage = {
      getItem: (key: string) => store.get(key) ?? null,
      setItem: (key: string, value: string) => store.set(key, value),
      removeItem: (key: string) => store.delete(key),
    };
    Object.defineProperty(globalThis, "window", { configurable: true, value: { get sessionStorage() { storage(); return sessionStorage; }, location: { assign } } });
  });

  afterEach(() => {
    if (original) Object.defineProperty(globalThis, "window", original);
    else Reflect.deleteProperty(globalThis, "window");
  });

  const missing = new Error("chunk missing");
  const failed = { ...navigation, preload: async () => { throw missing; } };

  test.each(["resolve", "reject"])("an abandoned preload cannot change storage or location on %s", async (outcome) => {
    const controller = new AbortController();
    const ready = Promise.withResolvers<void>();
    const result = resolveDocsData({ ...navigation, signal: controller.signal, preload: () => ready.promise });
    controller.abort();
    if (outcome === "reject") ready.reject(missing);
    else ready.resolve();
    await Promise.resolve();
    expect(assign).not.toHaveBeenCalled();
    await expect(result).rejects.toBe(controller.signal.reason);
    expect(storage).not.toHaveBeenCalled();
    void resolveDocsData(failed);
    await expect(resolveDocsData(failed)).rejects.toBe(missing);
    expect(assign.mock.calls).toEqual([[navigation.url]]);
  });

  test.each([
    ["/docs/guide", "?from=home", "#section"],
    ["/docs/other", "?from=home", ""],
    ["/docs/guide", "?from=other", ""],
  ])("recovery only takes the pending fragment for matching %s%s", async (pathname, search, expected) => {
    const location = { pathname, search, hash: "#section" };
    Object.assign(window, { __reactRouterDataRouter: { state: { navigation: { location } } } });
    void resolveDocsData(failed);
    await Promise.resolve();
    expect(assign.mock.calls).toEqual([[navigation.url + expected]]);
  });

  test.each(["guide/index.mdx", "guide/benchmarks.mdx"])("only a successful load of %s restores this version's retry", async (path) => {
    void resolveDocsData(failed);
    await expect(resolveDocsData(failed)).rejects.toBe(missing);
    await resolveDocsData({ ...navigation, version: "other" });
    await expect(resolveDocsData(failed)).rejects.toBe(missing);
    await resolveDocsData({ ...navigation, results: path === "guide/benchmarks.mdx" ? emptyResults : undefined });
    const retry = resolveDocsData(failed);
    await expect(resolveDocsData(failed)).rejects.toBe(missing);
    expect(Bun.peek.status(retry)).toBe("pending");
    expect(assign.mock.calls).toEqual([[navigation.url], [navigation.url]]);
  });

  test("the reload limit follows the manifest version across pages", () => {
    expect(reloadOnce("/first", "a")).toBe(true);
    expect(reloadOnce("/second", "a")).toBe(false);
    expect(reloadOnce("/third", "b")).toBe(true);
    expect(reloadOnce("/fourth", "a")).toBe(false);
    expect(assign.mock.calls).toEqual([["/first"], ["/third"]]);
  });

  test("blocked session storage leaves the import error visible without reloading", async () => {
    window.sessionStorage.setItem = () => { throw new Error("storage blocked"); };
    const preload = async () => { throw new Error("chunk missing"); };
    await expect(resolveDocsData({ ...navigation, preload })).rejects.toThrow("chunk missing");
    expect(assign).not.toHaveBeenCalled();
  });

  test("a missing results chunk reloads the document once, then rethrows", async () => {
    const results = async () => { throw missing; };
    const first = resolveDocsData({ ...navigation, results });
    await expect(resolveDocsData({ ...navigation, results })).rejects.toBe(missing);
    expect(assign.mock.calls).toEqual([[navigation.url]]);
    expect(Bun.peek.status(first)).toBe("pending");
  });

  test.each(["guide/index.mdx", "guide/benchmarks.mdx"])("a failed preload of %s leaves navigation pending during reload, then rethrows", async (path) => {
    const error = new Error("chunk missing");
    const failed = { ...navigation, results: path === "guide/benchmarks.mdx" ? emptyResults : undefined, preload: async () => { throw error; } };
    const first = resolveDocsData(failed);
    await expect(resolveDocsData(failed)).rejects.toBe(error);
    expect(assign.mock.calls).toEqual([[navigation.url]]);
    expect(Bun.peek.status(first)).toBe("pending");
  });
});
