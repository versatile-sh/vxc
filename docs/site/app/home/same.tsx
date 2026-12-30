import { Button, Clay, Count, Part, playOnce, vars } from '@/kit';
import { clay } from '@/kit/clay-pieces';
import { fill } from '@/lib/shared';
import type { HomeCopy } from '@/lib/home-copy';
import { prefix, type Lang } from '@/lib/i18n';

export type Sameness = { total: number; identical: number; known: number; different: number };

const WIDE = 20;
const SMALL = 10;

/** The place of a cell on the way of the stamp, which turns round at the end of each row. */
const step = (index: number, across: number) => {
  const row = Math.floor(index / across);
  const column = index % across;
  return row * across + (row % 2 ? across - 1 - column : column);
};

/** One tile for each repository of the parity run: the stamp marks those where both tools reported the same. */
export function Same({ data, lang, words }: { data: Sameness; lang: Lang; words: HomeCopy['same'] }) {
  const kindOf = (place: number) => (place < data.identical ? 'same' : place < data.identical + data.known ? 'known' : 'different');
  return (
    <Part id="parity" title={words.title} say={fill(words.say, { total: String(data.total) })}>
      <div className="vxc-same" ref={playOnce} style={vars({ '--stamped': data.identical })}>
        <div className="vxc-wall" aria-hidden="true">
          <div className="vxc-cells">
            {Array.from({ length: data.total }, (_, index) => (
              <span key={index} data-wide={kindOf(step(index, WIDE))} data-small={kindOf(step(index, SMALL))} style={vars({ '--wide': step(index, WIDE), '--small': step(index, SMALL) })} />
            ))}
          </div>
          <span className="vxc-stamp">
            <span>
              <Clay piece={clay.stamp} size="100%" lies />
            </span>
          </span>
        </div>
        <dl className="vxc-counts">
          {(['identical', 'known', 'different'] as const).map((kind) => (
            <div key={kind} data-kind={kind}>
              <dt>{words[kind]}</dt>
              <dd>
                <Count>{String(data[kind])}</Count>
              </dd>
            </div>
          ))}
        </dl>
        <Button href={`${prefix(lang)}/docs/learn/conformance`} icon="seal-check">
          {words.link}
        </Button>
      </div>
    </Part>
  );
}
