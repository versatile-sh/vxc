import { expect, test } from "bun:test";
import { handle } from "../src/main";

const get = (path: string, method = "GET") => handle(new Request(`http://site${path}`, { method }));

test("the health check answers without a build", async () => {
  expect(await (await get("/up")).text()).toBe("ok");
});

test("a path that leaves the build directory is never served", async () => {
  const res = await get("/..%2f..%2fpackage.json");
  expect(res.status).toBe(404);
});

test("only GET and HEAD are served, and /docs opens the guide", async () => {
  expect((await get("/", "POST")).status).toBe(405);
  const res = await get("/docs");
  expect(res.status).toBe(301);
  expect(res.headers.get("location")).toBe("http://site/docs/guide");
});
