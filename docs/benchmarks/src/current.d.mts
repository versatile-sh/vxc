/** Whether a record was taken on the current binary and peer version, and why. */
export type Currentness = { current: boolean; why: string };

export function sourcePaths(root: string, module: string, shared: string[]): string[];

export function currentness(options?: { root?: string; spec?: unknown; fallback?: string }): (record: { id: string; [field: string]: unknown }) => Currentness;
