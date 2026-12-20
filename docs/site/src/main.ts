import { join, normalize } from "node:path";
import { platformScript } from "./platform";
import { contentType } from "./content-type";

const root = join(import.meta.dir, "../build/client");
const security = {
  "x-content-type-options": "nosniff",
  "referrer-policy": "strict-origin-when-cross-origin",
  "x-frame-options": "DENY",
};

const media = /\.(png|webp|avif|jpe?g|gif|svg|ico|woff2?)$/;

/** How long the CDN and browsers keep a file: hashed assets for a year, images for a day, pages and route data for five minutes. */
export function cacheControl(path: string): string {
  if (path.startsWith("/assets/")) return "public, max-age=31536000, immutable";
  if (media.test(path)) return "public, max-age=86400";
  return "public, max-age=300, must-revalidate";
}

/** What Cloudflare alone keeps of a file: pages, data and images a day, since every deploy purges the host; a missing page a minute. */
export function edgeCache(path: string, status: number): Record<string, string> {
  if (path.startsWith("/assets/")) return {};
  return { "cloudflare-cdn-cache-control": status === 200 ? "public, max-age=86400, stale-while-revalidate=86400" : "public, max-age=60" };
}

async function file(path: string, status = 200, brotli = false): Promise<Response | null> {
  const full = normalize(join(root, path));
  if (!full.startsWith(root + "/")) return null;
  const packed = brotli && path.endsWith(".wasm") ? Bun.file(`${full}.br`) : null;
  const f = packed && (await packed.exists()) ? packed : Bun.file(full);
  if (!(await f.exists())) return null;
  const cache = cacheControl(path);
  const type = contentType(full) ?? (path === "/api/search" ? "application/json; charset=utf-8" : path === "/install" ? "text/plain; charset=utf-8" : f.type);
  const body = path === "/platform.js" ? platformScript(await f.text(), process.env.VXC_CHRISTMAS) : f;
  return new Response(body, { status, headers: { ...security, "cache-control": cache, ...edgeCache(path, status), "content-type": type, ...canonical(path), ...(f === packed ? { "content-encoding": "br", vary: "accept-encoding" } : {}) } });
}

function moved(pathname: string, search: string): Response {
  return new Response(null, { status: 301, headers: { ...security, location: `${pathname.replace(/^\/+/, "/")}${search}` } });
}

function canonical(pathname: string): Record<string, string> {
  return /^\/(pt-br\/)?docs\/.+\.md$/.test(pathname) ? { link: `<https://vxc.versatile.sh${pathname.slice(0, -3)}>; rel="canonical"` } : {};
}

const repo = "https://github.com/versatile-sh/vxc";

/** The page the go command reads for ?go-get=1: every path under vxc.versatile.sh resolves to the repository. */
export const goGet = `<!doctype html>
<html><head><meta charset="utf-8">
<meta name="go-import" content="vxc.versatile.sh git ${repo}">
<meta name="go-source" content="vxc.versatile.sh ${repo} ${repo}/tree/main{/dir} ${repo}/blob/main{/dir}/{file}#L{line}">
</head><body>go install vxc.versatile.sh/cmd/vxc@latest · <a href="${repo}">${repo}</a></body></html>
`;

export async function handle(req: Request): Promise<Response> {
  const url = new URL(req.url);
  const path = decodeURIComponent(url.pathname);
  if (path === "/up") return new Response("ok");
  if (url.searchParams.get("go-get") === "1" && (req.method === "GET" || req.method === "HEAD")) {
    return new Response(goGet, { headers: { ...security, "cache-control": "public, max-age=3600", "content-type": "text/html; charset=utf-8" } });
  }
  if (req.method !== "GET" && req.method !== "HEAD") return new Response("Method not allowed", { status: 405 });
  if (path === "/docs" || path === "/pt-br/docs") return moved(`${path}/guide`, url.search);
  if (url.pathname.length > 1 && url.pathname.endsWith("/")) return moved(url.pathname.replace(/\/+$/, "") || "/", url.search);
  const found = await file(path, 200, /\bbr\b/.test(req.headers.get("accept-encoding") ?? ""));
  if (found) return found;
  if (path.startsWith("/assets/")) {
    return new Response("Not found", { status: 404, headers: { ...security, "content-type": "text/plain; charset=utf-8", "cache-control": "no-store" } });
  }
  return (
    (await file(`${path}/index.html`)) ??
    (await file("/__spa-fallback.html", 404)) ??
    new Response("Not found", { status: 404 })
  );
}

if (import.meta.main) {
  const server = Bun.serve({ port: Number(process.env.PORT || 3000), fetch: handle });
  console.log(`vxc site on :${server.port}`);
}
