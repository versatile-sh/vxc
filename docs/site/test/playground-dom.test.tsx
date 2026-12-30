import { afterAll, beforeAll, describe, expect, test } from "bun:test";
import { GlobalRegistrator } from "@happy-dom/global-registrator";

beforeAll(() => GlobalRegistrator.register({ url: "http://vxc.test/playground" }));
afterAll(() => GlobalRegistrator.unregister());

describe("the state of the playground", () => {
  test("is restored from the URL fragment and then follows what the reader changes", async () => {
    const React = await import("react");
    const { act } = React;
    const { createRoot } = await import("react-dom/client");
    const { encode, useShared } = await import("../app/components/playground/share");
    (globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true;
    const start = { code: "start", mode: "format" as const, simplify: true, fumpt: true, imports: true };
    window.location.hash = encode({ ...start, code: "linked", mode: "lint" });

    let set: ReturnType<typeof useShared>[1] | undefined;
    function Probe() {
      const [state, change] = useShared(start);
      set = change;
      return <p>{`${state.mode}:${state.code}`}</p>;
    }
    const host = document.createElement("div");
    const root = createRoot(host);
    await act(() => root.render(<Probe />));
    expect(host.textContent).toBe("lint:linked");
    await act(() => set!({ code: "typed" }));
    expect(host.textContent).toBe("lint:typed");
    await act(() => root.unmount());
    window.location.hash = "";
  });
});
