import { readFileSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { spawnSync } from "node:child_process";
import opentype from "opentype.js";

const here = import.meta.dir;
const font = (file: string) => {
  const buf = readFileSync(join(here, "../node_modules/@fontsource/space-grotesk/files", file));
  return opentype.parse(buf.buffer.slice(buf.byteOffset, buf.byteOffset + buf.byteLength));
};
const roman = font("space-grotesk-latin-700-normal.woff");
const italic = roman;
const number = (value: number) => {
  const rounded = Math.round(value * 100) / 100;
  return Math.round(value) === rounded ? `${rounded}` : rounded.toFixed(2);
};
const pack = (values: number[]) => values.map((value, i) => (value >= 0 && i > 0 ? " " : "") + number(value)).join("");
const line = (face: ReturnType<typeof font>, text: string, x: number, y: number, size: number) => {
  const glyphs = [...text].map((char) => face.charToGlyph(char));
  const scale = size / face.unitsPerEm;
  let cursor = x;
  let d = "";
  glyphs.forEach((glyph, i) => {
    const px = (value: number) => cursor + value * scale;
    const py = (value: number) => y - value * scale;
    for (const cmd of glyph.path.commands) {
      if (cmd.type === "M" || cmd.type === "L") d += cmd.type + pack([px(cmd.x), py(cmd.y)]);
      else if (cmd.type === "Q") d += "Q" + pack([px(cmd.x1), py(cmd.y1), px(cmd.x), py(cmd.y)]);
      else if (cmd.type === "C") d += "C" + pack([px(cmd.x1), py(cmd.y1), px(cmd.x2), py(cmd.y2), px(cmd.x), py(cmd.y)]);
      else d += "Z";
    }
    cursor += glyph.advanceWidth * scale;
    if (i < glyphs.length - 1) cursor += face.getKerningValue(glyph, glyphs[i + 1]) * scale;
  });
  return d;
};
const word = /const WORDMARK = '([^']+)'/.exec(readFileSync(join(here, "../app/components/logo.tsx"), "utf8"))![1];
const hat = spawnSync("magick", [join(here, "../app/assets/mascot/vx-platypus-hat-3-dark.webp"), "png:-"], { maxBuffer: 16 * 1024 * 1024 });
if (hat.status !== 0) throw new Error(String(hat.stderr));
const mascot = hat.stdout.toString("base64");

const cards = {
  en: { lines: ["High-performance Go tools.", "Lint and format. Same output."], sub: "The same findings as the tools you run today" },
  "pt-br": { lines: ["Ferramentas Go de alto desempenho.", "Lint e formatação. Mesma saída."], sub: "Os mesmos achados das ferramentas que você usa hoje" },
};

for (const [lang, card] of Object.entries(cards)) {
  const size = lang === "en" ? 68 : 54;
  const l1 = line(roman, card.lines[0]!, 80, 270, size);
  const l2 = line(italic, card.lines[1]!, 80, 270 + size * 1.04, size);
  const svg = `<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink" width="1200" height="630" viewBox="0 0 1200 630">
<defs><pattern id="grid" width="64" height="64" patternUnits="userSpaceOnUse"><path d="M64 0H0V64" fill="none" stroke="#f5f5f2" stroke-opacity="0.05"/></pattern></defs>
<rect width="1200" height="630" fill="#0e1116"/><rect width="1200" height="630" fill="url(#grid)"/>
<path transform="translate(80 132) scale(0.95)" d="${word}" fill="#f5f5f2"/>
<path d="${l1}" fill="#f5f5f2"/><path d="${l2}" fill="#c6f432"/>
<text x="80" y="${270 + size * 1.04 + 64}" font-family="Noto Sans" font-size="26" fill="#8a919c">${card.sub}</text>
<text x="80" y="560" font-family="Noto Sans" font-size="24" fill="#8a919c">vxc.versatile.sh · by versatile.sh</text>
<image x="900" y="370" width="256" height="256" xlink:href="data:image/png;base64,${mascot}"/>
</svg>`;
  const svgPath = join(here, `../public/og/${lang}.svg`);
  writeFileSync(svgPath, svg);
  const r = spawnSync("rsvg-convert", ["-w", "1200", "-h", "630", "-o", join(here, `../public/og/${lang}.png`), svgPath]);
  if (r.status !== 0) throw new Error(String(r.stderr));
  spawnSync("rm", [svgPath]);
}
const logo = spawnSync("magick", [join(here, "../../assets/mascot/vx-platypus-hat-01.png"), "-trim", "+repage", "-resize", "x96", join(here, "../public/vx-platypus.png")]);
if (logo.status !== 0) throw new Error(String(logo.stderr));
console.log("wrote public/og/en.png, public/og/pt-br.png and public/vx-platypus.png");
