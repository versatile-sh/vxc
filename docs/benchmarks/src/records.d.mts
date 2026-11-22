/** A published record of history.jsonl: its id and every field of its line. */
export type BenchRecord = { id: string; [field: string]: unknown };

export function readRecords(path: string): BenchRecord[];
