import { readFileSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { spawnSync } from "node:child_process";
import opentype from "opentype.js";

const here = import.meta.dir;
const font = (file: string) => {
  const buf = readFileSync(join(here, "../node_modules/@fontsource/instrument-serif/files", file));
  return opentype.parse(buf.buffer.slice(buf.byteOffset, buf.byteOffset + buf.byteLength));
};
const roman = font("instrument-serif-latin-400-normal.woff");
const italic = font("instrument-serif-latin-400-italic.woff");
const b64 = (path: string) => readFileSync(join(here, path)).toString("base64");
const word = /const WORDMARK = '([^']+)'/.exec(readFileSync(join(here, "../app/components/logo.tsx"), "utf8"))![1];
const mascot = b64("../../assets/mascot/vx-platypus-hat-05.png");

const cards = {
  en: { lines: ["High-performance Go tools.", "Lint in milliseconds."], sub: "vxlint: 14x to 28x faster than golangci-lint on the same work" },
  "pt-br": { lines: ["Ferramentas Go de alto desempenho.", "Lint em milissegundos."], sub: "vxlint: de 14x a 28x mais rápido que o golangci-lint no mesmo trabalho" },
};

for (const [lang, card] of Object.entries(cards)) {
  const size = lang === "en" ? 76 : 64;
  const l1 = roman.getPath(card.lines[0]!, 80, 330, size).toPathData(2);
  const l2 = italic.getPath(card.lines[1]!, 80, 330 + size * 1.02, size).toPathData(2);
  const svg = `<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink" width="1200" height="630" viewBox="0 0 1200 630">
<defs><pattern id="grid" width="64" height="64" patternUnits="userSpaceOnUse"><path d="M64 0H0V64" fill="none" stroke="#f5f5f2" stroke-opacity="0.05"/></pattern></defs>
<rect width="1200" height="630" fill="#0e1116"/><rect width="1200" height="630" fill="url(#grid)"/>
<path transform="translate(80 132) scale(0.95)" d="${word}" fill="#f5f5f2"/>
<path d="${l1}" fill="#f5f5f2"/><path d="${l2}" fill="#c6f432"/>
<text x="80" y="${330 + size * 1.02 + 70}" font-family="Geist" font-size="26" fill="#8a919c">${card.sub}</text>
<text x="80" y="560" font-family="Geist" font-size="24" fill="#8a919c">vxc.versatile.sh · by versatile.sh</text>
<image x="850" y="250" width="290" height="250" xlink:href="data:image/png;base64,${mascot}"/>
</svg>`;
  const svgPath = join(here, `../public/og/${lang}.svg`);
  writeFileSync(svgPath, svg);
  const r = spawnSync("rsvg-convert", ["-w", "1200", "-h", "630", "-o", join(here, `../public/og/${lang}.png`), svgPath]);
  if (r.status !== 0) throw new Error(String(r.stderr));
  spawnSync("rm", [svgPath]);
}
const logo = spawnSync("magick", [join(here, "../../assets/mascot/vx-platypus-hat-01.png"), "-trim", "+repage", "-resize", "x96", join(here, "../public/vx-platypus.png")]);
if (logo.status !== 0) throw new Error(String(logo.stderr));
const icon = spawnSync("magick", [join(here, "../../assets/mascot/vx-platypus-hat-01.png"), "-trim", "+repage", "-resize", "64x64", "-background", "none", "-gravity", "center", "-extent", "64x64", join(here, "../public/favicon.png")]);
if (icon.status !== 0) throw new Error(String(icon.stderr));
console.log("wrote public/og/en.png, public/og/pt-br.png, public/vx-platypus.png and public/favicon.png");
