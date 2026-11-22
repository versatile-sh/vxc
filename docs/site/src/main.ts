import { join, normalize } from "node:path";
import { contentType } from "./content-type";

const root = join(import.meta.dir, "../build/client");
const security = {
  "x-content-type-options": "nosniff",
  "referrer-policy": "strict-origin-when-cross-origin",
  "x-frame-options": "DENY",
};

async function file(path: string, status = 200): Promise<Response | null> {
  const full = normalize(join(root, path));
  if (!full.startsWith(root + "/")) return null;
  const f = Bun.file(full);
  if (!(await f.exists())) return null;
  const cache = path.startsWith("/assets/") ? "public, max-age=31536000, immutable" : "public, max-age=0, must-revalidate";
  const type = contentType(full) ?? (path === "/api/search" ? "application/json; charset=utf-8" : f.type);
  return new Response(f, { status, headers: { ...security, "cache-control": cache, "content-type": type } });
}

export async function handle(req: Request): Promise<Response> {
  const path = decodeURIComponent(new URL(req.url).pathname);
  if (path === "/up") return new Response("ok");
  if (req.method !== "GET" && req.method !== "HEAD") return new Response("Method not allowed", { status: 405 });
  if (path === "/docs" || path === "/pt-br/docs") return Response.redirect(new URL(`${path}/guide`, req.url).href, 301);
  if (path.length > 1 && path.endsWith("/")) return Response.redirect(new URL(path.replace(/\/+$/, ""), req.url).href, 301);
  return (
    (await file(path)) ??
    (await file(`${path}/index.html`)) ??
    (await file("/__spa-fallback.html", 404)) ??
    new Response("Not found", { status: 404 })
  );
}

if (import.meta.main) {
  const server = Bun.serve({ port: Number(process.env.PORT || 3000), fetch: handle });
  console.log(`vxc site on :${server.port}`);
}
