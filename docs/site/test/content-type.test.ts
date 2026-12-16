import { expect, test } from "bun:test";
import { contentType } from "../src/content-type";

test.each([
  ["index.html", "text/html; charset=utf-8"],
  ["guide.data", "text/x-script"],
  ["vxc.wasm", "application/wasm"],
])("%s has the expected content type", (path, type) => {
  expect(contentType(path)).toBe(type);
});
