import { copyFileSync, mkdirSync } from "node:fs";
import { join } from "node:path";

const docs = join(import.meta.dir, "../..");
const pub = join(import.meta.dir, "../public");

mkdirSync(join(pub, "mascot"), { recursive: true });
for (let n = 1; n <= 9; n++) copyFileSync(join(docs, `assets/mascot/vx-platypus-hat-0${n}.png`), join(pub, `mascot/hat-0${n}.png`));
mkdirSync(join(pub, "benchmarks"), { recursive: true });
copyFileSync(join(docs, "benchmarks/index.html"), join(pub, "benchmarks/report.html"));
console.log("copied the mascot stages and the benchmark report into public/");
