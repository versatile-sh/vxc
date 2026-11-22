import { readFileSync, writeFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";

const here = dirname(fileURLToPath(import.meta.url));
const fonts = join(here, "..", "..", "assets", "src", "node_modules", "@fontsource");
const faces = [
  ["Space Grotesk", 500, "space-grotesk/files/space-grotesk-latin-500-normal.woff2"],
  ["Space Grotesk", 700, "space-grotesk/files/space-grotesk-latin-700-normal.woff2"],
  ["Noto Sans", 400, "noto-sans/files/noto-sans-latin-400-normal.woff2"],
  ["Noto Sans", 600, "noto-sans/files/noto-sans-latin-600-normal.woff2"],
  ["JetBrains Mono", 400, "jetbrains-mono/files/jetbrains-mono-latin-400-normal.woff2"],
  ["JetBrains Mono", 500, "jetbrains-mono/files/jetbrains-mono-latin-500-normal.woff2"],
  ["JetBrains Mono", 700, "jetbrains-mono/files/jetbrains-mono-latin-700-normal.woff2"],
];

const css = faces
  .map(([family, weight, file]) => {
    const b64 = readFileSync(join(fonts, file)).toString("base64");
    return `@font-face{font-family:"${family}";font-weight:${weight};font-style:normal;font-display:swap;src:url(data:font/woff2;base64,${b64}) format("woff2")}`;
  })
  .join("\n");

const inline = (file) => JSON.stringify(JSON.parse(readFileSync(join(here, file), "utf8"))).replace(/</g, "\\u003c");
const keys = (o, p = "") => Object.entries(o).flatMap(([k, v]) => (v && typeof v === "object" ? keys(v, `${p}${k}.`) : [`${p}${k}`]));
const i18n = JSON.parse(inline("i18n.json"));
const want = keys(i18n.messages[i18n.default].ui).sort().join("\n");
for (const l of i18n.locales) {
  if (keys(i18n.messages[l.tag].ui).sort().join("\n") !== want) throw new Error(`i18n.json: the ui keys of ${l.tag} differ from ${i18n.default}`);
}
const mascot = join(here, "..", "..", "assets", "mascot");
const hats = JSON.stringify(Object.fromEntries([1, 2, 3, 4, 5].flatMap((n) => [["light", ""], ["dark", "-dark"]].map(([k, sfx]) => [`${k}${n}`, `data:image/webp;base64,${readFileSync(join(mascot, `vx-platypus-hat-${n}${sfx}.webp`)).toString("base64")}`]))));
const data = inline("data.json");
const history = JSON.stringify(
  readFileSync(join(here, "..", "history.jsonl"), "utf8").split("\n").filter(Boolean).map((line, i) => {
    try {
      return JSON.parse(line);
    } catch (e) {
      throw new Error(`history.jsonl line ${i + 1}: ${e.message}`);
    }
  }),
).replace(/</g, "\\u003c");
const html = readFileSync(join(here, "report.html"), "utf8")
  .replace('<style id="fonts"></style>', () => `<style>${css}</style>`)
  .replace('<script type="application/json" id="i18n"></script>', () => `<script type="application/json" id="i18n">${inline("i18n.json")}</script>`)
  .replace('<script type="application/json" id="hats"></script>', () => `<script type="application/json" id="hats">${hats}</script>`)
  .replace('<script type="application/json" id="data"></script>', () => `<script type="application/json" id="data">${data}</script>`)
  .replace('<script type="application/json" id="history"></script>', () => `<script type="application/json" id="history">${history}</script>`);

writeFileSync(join(here, "..", "index.html"), html);
console.log(`docs/benchmarks/index.html: ${(html.length / 1024).toFixed(0)} KiB`);
