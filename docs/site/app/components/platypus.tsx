import { hatStage } from '@/lib/hat';
import hat1 from '../assets/mascot/vx-platypus-hat-1.webp?url';
import hat2 from '../assets/mascot/vx-platypus-hat-2.webp?url';
import hat3 from '../assets/mascot/vx-platypus-hat-3.webp?url';
import hat4 from '../assets/mascot/vx-platypus-hat-4.webp?url';
import hat5 from '../assets/mascot/vx-platypus-hat-5.webp?url';

const hats = [hat1, hat2, hat3, hat4, hat5];

/** The platypus in the hat of the nth appearance on a page: one size larger each time the reader meets it, never past the largest. Whole, never clipped; decorative; fetched only when it nears the viewport. */
export function Platypus({ stage = 1, className }: { stage?: number; className?: string }) {
  const hat = hatStage(stage);
  return <img alt="" aria-hidden="true" loading="lazy" decoding="async" src={hats[hat - 1]} className={className ? `platypus ${className}` : 'platypus'} data-stage={hat} />;
}
