import { afterAll, beforeAll, describe, expect, test } from "bun:test";
import { GlobalRegistrator } from "@happy-dom/global-registrator";
import { renderToString } from "react-dom/server";
import type { ReactElement } from "react";

beforeAll(() => GlobalRegistrator.register({ width: 390, height: 800 }));
afterAll(() => GlobalRegistrator.unregister());

async function hydrated(make: () => ReactElement) {
  const { act } = await import("react");
  const { hydrateRoot } = await import("react-dom/client");
  (globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true;
  const host = document.createElement("div");
  host.innerHTML = renderToString(make());
  document.body.append(host);
  const before = host.textContent;
  const problems: string[] = [];
  const log = console.error;
  console.error = (...args: unknown[]) => void problems.push(args.map(String).join(" ").slice(0, 160));
  await act(async () => {
    hydrateRoot(host, make(), { onRecoverableError: (error) => problems.push(String(error).slice(0, 160)) });
  });
  console.error = log;
  const after = host.textContent;
  host.remove();
  return { before, after, problems };
}

describe("hydration of the first screen", () => {
  test("keeps the text the server sent, so nothing moves when the page wakes up", async () => {
    const { Hero } = await import("../app/home/hero");
    const { AgentPromptButton } = await import("../app/components/agent-prompt");
    const { homeCopy } = await import("../app/lib/home-copy");
    const { loader } = await import("../app/routes/home");
    const { races } = loader({ params: {} });
    const { createMemoryRouter, RouterProvider } = await import("react-router");
    for (const lang of ["en", "pt-br"] as const) {
      for (const view of [<Hero lang={lang} words={homeCopy[lang]} races={races} />, <AgentPromptButton lang={lang} />]) {
        const result = await hydrated(() => <RouterProvider router={createMemoryRouter([{ path: "*", element: view }])} />);
        expect(result.problems).toEqual([]);
        expect(result.after).toBe(result.before);
      }
    }
  });

  test("sees a mismatch when there is one, so the guard cannot pass by being blind", async () => {
    let renders = 0;
    const Unstable = () => <p>{`render ${++renders}`}</p>;
    const result = await hydrated(() => <Unstable />);
    expect(result.before === result.after && result.problems.length === 0).toBe(false);
  });
});
