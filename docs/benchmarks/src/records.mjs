/** Reads history.jsonl as published: every record with its id (the first 10 hex digits of the SHA-256 of its line),
 * without the correction records and without the records a correction marks invalid. */
import { createHash } from "node:crypto";
import { readFileSync } from "node:fs";

export function readRecords(path) {
  const all = readFileSync(path, "utf8")
    .split("\n")
    .map((line) => line.trim())
    .filter(Boolean)
    .map((line, i) => {
      try {
        return { id: createHash("sha256").update(line).digest("hex").slice(0, 10), ...JSON.parse(line) };
      } catch (e) {
        throw new Error(`history.jsonl line ${i + 1}: ${e.message}`);
      }
    });
  const invalid = new Set(all.filter((r) => r.invalid).flatMap((r) => r.corrects));
  return all.filter((r) => !r.corrects && !invalid.has(r.id));
}
