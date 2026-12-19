import { readFileSync } from 'node:fs';
import { join } from 'node:path';
import { currentness } from '../../../benchmarks/src/current.mjs';
import { benchmarksDir } from './bench.ts';

/** Whether a record of history.jsonl counts now: taken on the current binary and peer version (the gate's own rule, current.mjs). */
export type IsCurrent = (record: { id: string; [field: string]: unknown }) => boolean;

/** The now-only rule for the benchmark data in dir: git when the checkout has it, current.json (written by verdicts.mjs) otherwise. */
export function currentFor(dir: string = benchmarksDir()): IsCurrent {
  const judge = currentness({ root: join(dir, '..', '..'), spec: JSON.parse(readFileSync(join(dir, 'src/verdict-spec.json'), 'utf8')), fallback: join(dir, 'src/current.json') });
  return (r) => judge(r).current;
}
