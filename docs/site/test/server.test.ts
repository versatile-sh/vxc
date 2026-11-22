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
