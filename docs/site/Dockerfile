FROM golang:1.27.3-bookworm@sha256:dc0963f32053e4bc451d24d87e3892d42d01021b61f093e98eb95c0352bb84b0 AS wasm
WORKDIR /src
COPY go.work go.work.sum ./
COPY cmd cmd
COPY fmt fmt
COPY kit kit
COPY lint lint
COPY parser parser
COPY audit audit
COPY test test
COPY tools tools
RUN cd lint && GOOS=js GOARCH=wasm go build -trimpath -ldflags="-s -w" -o /out/vxc.wasm ./cmd/vxplay && cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" /out/

FROM oven/bun:1.4.4-slim@sha256:1846adf22496bd711036aae8be147e57bdebbaea2e5264e3e0b5af1db187d9a4 AS build
WORKDIR /app/docs/site
COPY docs/site/package.json docs/site/bun.lock docs/site/bunfig.toml ./
COPY docs/site/patches patches
RUN bun install --frozen-lockfile
COPY docs/ /app/docs/
COPY install.sh /app/install.sh
COPY --from=wasm /out/ /app/docs/site/public/playground/
RUN bun scripts/i18n.ts check && bun run build && bun build src/main.ts --target bun --outfile build/server.js

FROM oven/bun:1.4.4-slim@sha256:1846adf22496bd711036aae8be147e57bdebbaea2e5264e3e0b5af1db187d9a4
WORKDIR /app
COPY --from=build /app/docs/site/build/client build/client
COPY --from=build /app/docs/site/build/server.js build/server.js
ENV PORT=3000
USER bun
EXPOSE 3000
HEALTHCHECK CMD bun -e "fetch('http://localhost:3000/up').then(r=>process.exit(r.ok?0:1)).catch(()=>process.exit(1))"
CMD ["bun", "build/server.js"]
