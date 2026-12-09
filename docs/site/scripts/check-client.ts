import { Glob } from "bun";
import { readFileSync } from "node:fs";
import { join } from "node:path";

const root = join(import.meta.dir, "../build/client/assets");
const nodeOnly = /(?<![\w$.])process\.[A-Za-z]/g;
const found: string[] = [];

for (const file of new Glob("**/*.js").scanSync(root)) {
  const code = readFileSync(join(root, file), "utf8");
  for (const m of code.matchAll(nodeOnly)) {
    if (/typeof process\b/.test(code.slice(Math.max(0, m.index! - 120), m.index!))) continue;
    found.push(`${file}: ${code.slice(Math.max(0, m.index! - 60), m.index! + 40).replace(/\s+/g, " ")}`);
  }
}

for (const f of found) console.error(`node-only global in the browser bundle: ${f}`);
console.log(`client bundle: ${found.length} reference(s) to process`);

const sceneSignature = "THREE.";
const sceneChunks = [...new Glob("**/*.js").scanSync(root)].filter((file) => readFileSync(join(root, file), "utf8").includes(sceneSignature));
const eagerSources = [...new Glob("manifest-*.js").scanSync(root)].map((file) => readFileSync(join(root, file), "utf8"));
eagerSources.push(readFileSync(join(root, "../index.html"), "utf8"));
const eager = new Set(eagerSources.flatMap((source) => [...source.matchAll(/\/assets\/([\w.-]+\.js)/g)].map((match) => match[1]!)));
const eagerScene = sceneChunks.filter((file) => eager.has(file));

if (!sceneChunks.length) console.error("the 3D scene chunk is missing from the client bundle");
for (const file of eagerScene) console.error(`the 3D library is loaded eagerly through ${file}; it must stay behind a dynamic import`);
console.log(`3D scene: ${sceneChunks.length} lazy chunk(s), ${eagerScene.length} eager`);
process.exit(found.length || eagerScene.length || !sceneChunks.length ? 1 : 0);
