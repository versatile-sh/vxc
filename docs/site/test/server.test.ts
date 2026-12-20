import { expect, test } from "bun:test";
import { copyFileSync, existsSync, mkdirSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { installScript } from "../src/install";
import { cacheControl, edgeCache, handle } from "../src/main";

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
  expect(res.headers.get("location")).toBe("/docs/guide");
});

test("a redirect keeps the query and never names a scheme or another host", async () => {
  for (const [from, to] of [["/resources/", "/resources"], ["/docs/guide/?a=1", "/docs/guide?a=1"], ["//example.com/", "/example.com"], ["///", "/"]] as const) {
    const res = await get(from);
    expect(res.status).toBe(301);
    expect(res.headers.get("location")).toBe(to);
  }
});

test("a Markdown copy names its HTML page as canonical", async () => {
  const path = "/docs/server-test-copy.md";
  const file = join(import.meta.dir, "../build/client", path);
  mkdirSync(dirname(file), { recursive: true });
  writeFileSync(file, "# Copy", { flag: "wx" });
  try {
    expect((await get(path)).headers.get("link")).toBe('<https://vxc.versatile.sh/docs/server-test-copy>; rel="canonical"');
  } finally {
    rmSync(file);
  }
});

test("?go-get=1 answers the go-import and go-source tags on any path, before the static files", async () => {
  for (const path of ["/cmd/vxc", "/", "/lint/app", "/docs/guide"]) {
    const res = await get(`${path}?go-get=1`);
    expect(res.status).toBe(200);
    expect(res.headers.get("content-type")).toBe("text/html; charset=utf-8");
    const body = await res.text();
    expect(body).toContain('<meta name="go-import" content="vxc.versatile.sh git https://github.com/versatile-sh/vxc">');
    expect(body).toContain('<meta name="go-source" content="vxc.versatile.sh https://github.com/versatile-sh/vxc https://github.com/versatile-sh/vxc/tree/main{/dir} https://github.com/versatile-sh/vxc/blob/main{/dir}/{file}#L{line}">');
  }
  expect((await get("/cmd/vxc?go-get=0")).status).not.toBe(200);
});

test("route data is served as text/x-script and kept at the edge for five minutes", async () => {
  const path = "/server-test.data";
  const file = join(import.meta.dir, "../build/client", path);
  mkdirSync(dirname(file), { recursive: true });
  writeFileSync(file, "route data", { flag: "wx" });
  try {
    const res = await get(path);
    expect(res.status).toBe(200);
    expect(res.headers.get("content-type")).toBe("text/x-script");
    expect(res.headers.get("cache-control")).toBe("public, max-age=300, must-revalidate");
    expect(await res.text()).toBe("route data");
  } finally {
    rmSync(file);
  }
});

test("a missing asset returns an uncached plain 404", async () => {
  const res = await get("/assets/x.js");
  expect(res.status).toBe(404);
  expect(res.headers.get("cache-control")).toBe("no-store");
  expect(res.headers.get("content-type")).toStartWith("text/plain");
  expect(await res.text()).toBe("Not found");
});

test("/install serves the repository's install.sh as text/plain", async () => {
  const served = join(import.meta.dir, "../build/client/install");
  const existed = existsSync(served);
  mkdirSync(dirname(served), { recursive: true });
  copyFileSync(installScript, served);
  try {
    const res = await get("/install");
    expect(res.status).toBe(200);
    expect(res.headers.get("content-type")).toBe("text/plain; charset=utf-8");
    expect(res.headers.get("x-content-type-options")).toBe("nosniff");
    const body = await res.text();
    expect(body).toBe(readFileSync(installScript, "utf8"));
    expect(body.startsWith("#!/bin/sh\nset -eu\n")).toBe(true);
    expect(body).toContain("curl -fsSL vxc.versatile.sh/install | sh");
  } finally {
    if (!existed) rmSync(served);
  }
});

test("no page, image or data file is sent with max-age=0, so the CDN serves it", () => {
  expect(cacheControl("/assets/docs-abc123.js")).toBe("public, max-age=31536000, immutable");
  for (const path of ["/pet/vx-platypus-peek5-480.webp", "/vx-platypus.png", "/favicon.svg", "/og.png"]) {
    expect(cacheControl(path)).toBe("public, max-age=86400");
  }
  for (const path of ["/index.html", "/docs/guide/index.html", "/docs/guide.data", "/platform.js", "/install"]) {
    expect(cacheControl(path)).toBe("public, max-age=300, must-revalidate");
  }
});

test("the edge keeps pages and route data a day, a missing page a minute, and leaves hashed assets alone", () => {
  for (const path of ["/index.html", "/docs/guide/index.html", "/docs/guide.data", "/og.png"]) {
    expect(edgeCache(path, 200)).toEqual({ "cloudflare-cdn-cache-control": "public, max-age=86400, stale-while-revalidate=86400" });
  }
  expect(edgeCache("/__spa-fallback.html", 404)).toEqual({ "cloudflare-cdn-cache-control": "public, max-age=60" });
  expect(edgeCache("/assets/docs-abc123.js", 200)).toEqual({});
});
