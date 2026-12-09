import { hatStage } from '@/lib/hat';

/** The platypus in the hat of the nth appearance on a page: one size larger each time the reader meets it, never past the largest. Whole, never clipped; decorative. */
export function Platypus({ stage = 1, className }: { stage?: number; className?: string }) {
  return <span aria-hidden="true" className={className ? `platypus ${className}` : 'platypus'} data-stage={hatStage(stage)} />;
}
