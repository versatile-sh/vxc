/** The hat sizes of the mascot, smallest first. */
export const HAT_STAGES = 5;

/** The hat size of the nth time the reader meets the platypus on a page: one size larger each time, never past the largest. */
export function hatStage(appearance: number): number {
  if (!(appearance >= 1)) return 1;
  return Math.min(HAT_STAGES, Math.round(appearance));
}
