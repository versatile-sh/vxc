import { describe, expect, test } from "bun:test";
import { existsSync, readFileSync } from "node:fs";
import { join } from "node:path";

const app = join(import.meta.dir, "../app");
const read = (name: string) => readFileSync(join(app, name), "utf8");

const root = read("root.tsx");
const files = new Map([...root.matchAll(/import (\w+) from '@\/kit\/fonts\/([^']+\.woff2)\?url'/g)].map((match) => [match[1]!, match[2]!]));
const preloaded = (/\.\.\.\[([^\]]*)\]\.map\(/.exec(root)?.[1] ?? "").split(",").map((name) => files.get(name.trim()));
const faces = read("kit/styles/fonts.css");

describe("the fonts the first screen draws", () => {
  test("are the title face and the text face, preloaded so no swap re-wraps the headline", () => {
    expect(preloaded).toEqual(["space-grotesk.woff2", "noto-sans-400.woff2"]);
  });

  test("are files the kit ships and a face declares", () => {
    for (const file of preloaded) {
      expect(existsSync(join(app, "kit/fonts", file!))).toBe(true);
      expect(faces).toContain(file!);
    }
  });
});
