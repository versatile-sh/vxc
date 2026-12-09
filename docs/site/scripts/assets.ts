import { rmSync } from "node:fs";
import { join } from "node:path";

const pub = join(import.meta.dir, "../public");

for (const stale of ["mascot", "benchmarks"]) rmSync(join(pub, stale), { recursive: true, force: true });
console.log("cleared the generated copies in public/");
