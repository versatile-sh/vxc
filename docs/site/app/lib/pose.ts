export type PoseRole = 'body' | 'foot' | 'toes' | 'ink' | 'belly' | 'billLow' | 'billUp' | 'spark';

/** The front pose of the vx platypus, part by part in paint order, from the mascot art; the role names the colour a part takes. */
export const POSE_FRONT: readonly { role: PoseRole; d: string }[] = [
  { role: 'body', d: 'M402 730L402 730A30 30 0 0 1 432 760L432 776A30 30 0 0 1 402 806L402 806A30 30 0 0 1 372 776L372 760A30 30 0 0 1 402 730Z' },
  { role: 'body', d: 'M622 730L622 730A30 30 0 0 0 592 760L592 776A30 30 0 0 0 622 806L622 806A30 30 0 0 0 652 776L652 760A30 30 0 0 0 622 730Z' },
  { role: 'foot', d: 'M330 796L462 796L462 812A22 22 0 0 1 418 812A22 22 0 0 1 374 812A22 22 0 0 1 330 812Z' },
  { role: 'foot', d: 'M694 796L562 796L562 812A22 22 0 0 0 606 812A22 22 0 0 0 650 812A22 22 0 0 0 694 812Z' },
  { role: 'toes', d: 'M396 797L440 817.5M396 797L396 817.5M396 797L352 817.5' },
  { role: 'toes', d: 'M628 797L584 817.5M628 797L628 817.5M628 797L672 817.5' },
  { role: 'ink', d: 'M438.6 833.5L441.4 833.5L440 836.5L438.6 833.5ZM394.6 833.5L397.4 833.5L396 836.5L394.6 833.5ZM350.6 833.5L353.4 833.5L352 836.5L350.6 833.5Z' },
  { role: 'ink', d: 'M585.4 833.5L582.6 833.5L584 836.5L585.4 833.5ZM629.4 833.5L626.6 833.5L628 836.5L629.4 833.5ZM673.4 833.5L670.6 833.5L672 836.5L673.4 833.5Z' },
  { role: 'body', d: 'M302 650A210 175 0 1 1 722 650A210 175 0 1 1 302 650Z' },
  { role: 'belly', d: 'M382 705A130 90 0 1 1 642 705A130 90 0 1 1 382 705Z' },
  { role: 'body', d: 'M362 340A150 150 0 1 1 662 340A150 150 0 1 1 362 340Z' },
  { role: 'billLow', d: 'M418 452L606 452A26 26 0 0 1 632 478L632 478A26 26 0 0 1 606 504L418 504A26 26 0 0 1 392 478L392 478A26 26 0 0 1 418 452Z' },
  { role: 'billUp', d: 'M418 372L606 372A46 46 0 0 1 652 418L652 418A46 46 0 0 1 606 464L418 464A46 46 0 0 1 372 418L372 418A46 46 0 0 1 418 372Z' },
  { role: 'ink', d: 'M452 408A14 9 0 1 1 480 408A14 9 0 1 1 452 408Z' },
  { role: 'ink', d: 'M572 408A14 9 0 1 0 544 408A14 9 0 1 0 572 408Z' },
  { role: 'ink', d: 'M408 300A22 22 0 1 1 452 300A22 22 0 1 1 408 300Z' },
  { role: 'ink', d: 'M616 300A22 22 0 1 0 572 300A22 22 0 1 0 616 300Z' },
  { role: 'spark', d: 'M431 291A7 7 0 1 1 445 291A7 7 0 1 1 431 291Z' },
  { role: 'spark', d: 'M593 291A7 7 0 1 0 579 291A7 7 0 1 0 593 291Z' },
];

/** The viewBox of the front pose: the figure sits at x 302 to 722 and y 190 to 837, centred on x 512. */
export const POSE_FRONT_BOX = { centre: 512, top: 190, bottom: 846, half: 240 } as const;
