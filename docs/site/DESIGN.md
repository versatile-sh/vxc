# Design of the vxc docs site

The shapes, controls and marks of `docs/site`. The colour tokens, fonts and layout rails live in `app/app.css` and `app/frame.css`; this file is the part that must not drift.

## One shape family

Every surface is a speech bubble: rounded on all corners, with one small corner at the bottom that points at its speaker. `app/shape.css` is the only file that declares a corner radius, through six tokens.

| Class | Corners | For |
| --- | --- | --- |
| `.bubble` | `--radius-bubble` (1.25rem), tail bottom-left `--radius-tail` (0.3rem) | Cards, fields, code boxes, rows, tables, menus, the install command |
| `.bubble-sent` | Same, tail bottom-right | What the reader opened: the search dialog, the method panel |
| `.bubble-word` | `--radius-word` (0.9em), tail bottom-left `--radius-word-tail` (0.2em) | One-line things: buttons, badges, chips, the segmented control and its thumb, the theme switch, the sidebar links |
| `.bubble-word-sent` | Same, tail bottom-right | A one-line thing the reader opened |
| `.round` | `--radius-round` | Round things only: icon buttons, the bars of a chart |
| `.keycap` | `--radius-key` (0.375rem) | Keys such as the Esc hint |

Your own markup carries the class. Elements that a library renders (the docs layout, the search dialog, the code blocks) are listed by selector in the registry at the top of `shape.css`, so nothing outside that file needs a radius. A new component takes one of the classes; it never writes a radius of its own.

## One button

`button({ variant, size })` in `app/lib/skin.ts` returns the class string of every text button and link, `iconButton({ size })` the one of an icon-only button, and `badge(tone)` the one of a status chip. Nothing else builds a button skin.

- Variants: `primary` (the paper-on-ink action), `accent` (lime, the one confirming action of a page), `secondary` (outline), `dashed` (secondary with a dashed border, for an action that hands work to the reader's own tools, such as copying a prompt), `quiet` (no fill, for the third choice and for actions inside a field).
- Sizes: `xs` 2rem, `sm` 2.25rem, `md` 2.75rem, `lg` 3rem. The size sets `--control`, which drives the height, the icon-button width and the inline padding.
- An icon next to the label is a 1.25em SVG inside the same element; an icon-only button is `round`.
- A hero pairs one `primary`, one `secondary` and one `quiet` action; a page has at most one `accent`.

## One choice control

A choice between two to four options is a `Segmented` (`app/components/segmented.tsx`): a `bubble-word` track with a thumb that slides to the chosen option (a transform and an opacity change, 500 ms, the shared glide easing, none under reduced motion). It is a tab list or a radio group by the `role` the caller passes, with roving focus and arrow keys. The theme switch is the same control in pure CSS.

## The mark

`Mark` (`app/components/mark.tsx`, class `.mark`) puts a word or a short phrase of a headline on a lime block that leans like italics: the block is a pseudo-element skewed by -12deg with a little horizontal padding and sharp corners (no radius, by choice), and the text inside is set in italic but never skewed, in ink on lime, in both themes. The phrase never breaks across lines. When the mark scrolls into view later, the block grows from left to right once over 400 ms; a mark already in view at load, and any mark under reduced motion, is drawn at once.

Use it sparingly: the key word of the home headline, one word in a few main section titles and the sponsor headline, five places in all. Never in body copy or in the docs. The words are the `mark` fields of `app/lib/ui.ts`, next to the lines they sit in.

The home headline's mark carries a small gopher before the word (`app/components/gopher.tsx`), drawn for the site in the spirit of the Go gopher that Renée French designed (CC BY 4.0), outlined in the colour of the text so it reads on lime in both themes, popping in with the block. It appears in that one place only, and the footer credits the designer with a link to the licence.

## Products named in a sentence

`InlineProduct` (`app/components/product-glyph.tsx`) sets a Versatile product inside running copy: its glyph at 1em, baseline-aligned with a small gap, then its name in bold ink, as one unit that never splits across lines; a link when it has a destination. The glyphs are one stroke set (`ProductGlyph`: vxlint, vxfmt, vxtest, vtc, shinsoku, versatile), in the accent colour, and the same set marks the tool cards, the benchmark rows and the family cards. Tools we compare against are plain text, never a logo.

## Family cards

The other tools of versatile.sh sit under the two large tool cells as separate `.bubble` cards in a grid of equal heights (one, two or four columns). The whole card is the link. Each card has the product glyph in a round tile, the name, the design-system Preview badge and one line of text, and an arrow at the top corner: a right arrow for a page of this site, an up-right arrow where the link leaves it. Hover and keyboard focus lift the card, turn its border and title to the accent, fill the glyph tile and nudge the arrow; reduced motion keeps the colour change and drops the movement.

## Benchmark strip

One row per tool and scenario, the same three parts at every width: who (tool with its glyph, scenario, peer), a range bar on a shared log scale (a round rail, the lo to hi range filled, the median a thin ink tick with a card-coloured ring) and the figure in words (the median, how many repositories, the range). Below 900px the row stacks as who, figure, bar. The scale is drawn once under the rows, labelled at every second power of two so labels cannot collide, and each bar carries small unlabelled ticks. A row that has no measurement shows its status instead of a bar. The platypus does not appear here.

## Mascot art

One file per hat size, with no outline, serves light and dark grounds (`app/assets/mascot/vx-platypus-hat-{1..5}.webp`); the white sticker outline of the old dark variants is gone, in the page and in the social cards.

## Fields

`Field` (`app/components/field.tsx`) is the one labelled control: a label tied to its input or select by id, a `bubble` control at the `--control` height, an optional hint. Number rows put the label left and a fixed-width control right, so a long label wraps without pushing the control. A select stays a field, not a Segmented, when its options are sentences.

## Copying a prompt

The `dashed` button copies a ready-to-paste prompt for a coding agent (`app/lib/agent-prompt.ts` holds the text in both languages and the scope per page); the label swaps to a check and a short confirmation for two seconds in a fixed box, announced through a polite live region.

## Guard

`test/shape.test.ts` fails on a corner radius or a `rounded-*` utility anywhere outside `shape.css`, on a radius in `shape.css` that is not a token, on a button, badge or bubble skin written by hand instead of through the helpers, on a mark outside the headline components, and on the gopher anywhere but the home headline.
