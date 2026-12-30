import { Badge, Clay, Icon, KitLink, Part, playOnce, vars, type ClayPiece } from '@/kit';
import { clay } from '@/kit/clay-pieces';
import type { HomeCopy } from '@/lib/home-copy';
import { prefix, type Lang } from '@/lib/i18n';

type Tool = { id: string; name: string; href: string; status: string };

const FORMATTERS = ['gofmt', 'gofumpt', 'goimports', 'gci', 'golines', 'swaggo'];
const ACROSS = 23;
const DOWN = 5;
const LENS = { from: 0.02, to: 0.84 };

/** The moment, from 0 to 1, at which a sweep that starts and ends softly reaches a place between 0 and 1. */
const momentAt = (place: number) => Math.acos(1 - 2 * Math.min(1, Math.max(0, place))) / Math.PI;

const BEADS = Array.from({ length: ACROSS * DOWN }, (_, index) => ({
  at: Number(momentAt(((index % ACROSS) + 0.5 - ACROSS * LENS.from) / (ACROSS * (LENS.to - LENS.from))).toFixed(3)),
  off: Number(Math.abs(Math.floor(index / ACROSS) - 1.4).toFixed(1)),
}));

const Way = ({ piece }: { piece: ClayPiece }) => (
  <span className="vxc-way">
    <span>
      <Clay piece={piece} lies />
    </span>
  </span>
);

const Names = () => (
  <>
    {FORMATTERS.map((name) => (
      <span key={name}>{name}</span>
    ))}
  </>
);

/** Every linter of golangci-lint is a bead: each one grows under the lens and stays lime behind it. */
const Linters = () => (
  <>
    <span className="vxc-beads">
      {BEADS.map(({ at, off }, index) => (
        <span key={index} style={vars({ '--at': at, '--off': off })} />
      ))}
    </span>
    <Way piece={clay.magnifier} />
  </>
);

/** Six formatters are six pieces of clay: the rolling pin pushes each one flat and leaves one sheet. */
const Formatters = () => (
  <>
    <span className="vxc-sheet">
      <span className="vxc-pieces">
        <Names />
      </span>
      <span className="vxc-pieces vxc-rolled">
        <Names />
      </span>
    </span>
    <Way piece={clay.pin} />
  </>
);

/** A change runs through the row of tests, and only the three it reaches stay up. */
const Reached = () => (
  <span className="vxc-reached">
    {Array.from({ length: 12 }, (_, index) => (
      <span key={index} style={vars({ '--i': index })} data-reached={index === 4 || index === 5 || index === 6 || undefined} />
    ))}
  </span>
);

const FIGURES: Record<string, () => React.ReactNode> = { vxlint: Linters, vxfmt: Formatters, vxtest: Reached };

/** What each tool stands in for, told by one movement over many pieces. */
export function Tools({ tools, lang, words }: { tools: Tool[]; lang: Lang; words: HomeCopy['tools'] }) {
  return (
    <Part id="tools" title={words.title} say={words.say}>
      <ul className="vxc-tools">
        {tools.map(({ id, name, href, status }) => {
          const Figure = FIGURES[id];
          return Figure ? (
            <li key={id}>
              <KitLink className="k-stage vxc-tool" data-tool={id} href={`${prefix(lang)}${href}`} ref={playOnce}>
                <span className="vxc-tool-say">
                  <b>
                    <span>
                      <mark>{name.slice(0, 2)}</mark>
                      {name.slice(2)}
                    </span>
                    {status === 'preview' ? <Badge tone="wait">{words.preview}</Badge> : null}
                  </b>
                  <span>{words.does[id]}</span>
                </span>
                <span className="k-round vxc-tool-way" aria-hidden="true">
                  <Icon name="arrow-right" />
                </span>
                <span className="vxc-figure" aria-hidden="true">
                  <Figure />
                </span>
              </KitLink>
            </li>
          ) : null;
        })}
      </ul>
    </Part>
  );
}
