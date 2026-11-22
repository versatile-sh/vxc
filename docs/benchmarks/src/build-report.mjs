import { readFileSync, writeFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";

const here = dirname(fileURLToPath(import.meta.url));
const fonts = join(here, "..", "..", "assets", "src", "node_modules", "@fontsource");
const faces = [
  ["Instrument Serif", 400, "instrument-serif/files/instrument-serif-latin-400-normal.woff2"],
  ["JetBrains Mono", 400, "jetbrains-mono/files/jetbrains-mono-latin-400-normal.woff2"],
  ["JetBrains Mono", 500, "jetbrains-mono/files/jetbrains-mono-latin-500-normal.woff2"],
];

const css = faces
  .map(([family, weight, file]) => {
    const b64 = readFileSync(join(fonts, file)).toString("base64");
    return `@font-face{font-family:"${family}";font-weight:${weight};font-style:normal;font-display:swap;src:url(data:font/woff2;base64,${b64}) format("woff2")}`;
  })
  .join("\n");

const data = JSON.stringify(JSON.parse(readFileSync(join(here, "data.json"), "utf8"))).replace(/</g, "\\u003c");
const html = readFileSync(join(here, "report.html"), "utf8")
  .replace('<style id="fonts"></style>', () => `<style>${css}</style>`)
  .replace('<script type="application/json" id="data"></script>', () => `<script type="application/json" id="data">${data}</script>`);

writeFileSync(join(here, "..", "index.html"), html);
console.log(`docs/benchmarks/index.html: ${(html.length / 1024).toFixed(0)} KiB`);
