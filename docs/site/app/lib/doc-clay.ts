import { clay } from '@/kit/clay-pieces';

const byPlace: [start: string, piece: keyof typeof clay][] = [
  ['/docs/guide/getting-started', 'flagTiny'],
  ['/docs/guide/linter', 'magnifierTiny'],
  ['/docs/guide/formatter', 'rollingPinTiny'],
  ['/docs/guide/test-runner', 'kettlebellTiny'],
  ['/docs/guide/benchmark', 'stopwatchTiny'],
  ['/docs/guide/ci-month', 'coinsTiny'],
  ['/docs/guide/parity', 'stampTiny'],
  ['/docs/guide/troubleshooting', 'wrenchTiny'],
  ['/docs/learn/benchmark-methodology', 'stopwatchTiny'],
  ['/docs/learn/conformance', 'stampTiny'],
  ['/docs/learn', 'bookTiny'],
  ['/docs/contribute', 'wrenchTiny'],
];

/** The clay object that opens a guide: one for each tool and subject. Generated reference pages have none. */
export function clayOf(path: string) {
  if (/\/linter\/(rules|linters)\/./.test(path)) return undefined;
  const piece = byPlace.find(([start]) => path.startsWith(start))?.[1];
  return clay[piece ?? 'platypusTiny'];
}
