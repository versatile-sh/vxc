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

`Mark` (`app/components/mark.tsx`, class `.mark`) puts a word or a short phrase of a headline on a lime block that leans like italics: the block is a pseudo-element skewed by -12deg, with sharp corners (no radius, by choice), and the text inside (`.mark-text`) leans by the same transform, upright face and all, so no browser synthesises an italic and the lean is the same everywhere; ink on lime, in both themes. The phrase never breaks across lines. When the mark scrolls into view later, the block grows from left to right once over 400 ms; a mark already in view at load, and any mark under reduced motion, is drawn at once.

The mark's only metric that changes a line's width is its padding, `MARK_PAD_EM` in `app/lib/mark.ts`. The component sets it as `--mark-pad`, and `scripts/headline.ts` adds it to the piece of the headline that holds the marked word, so the hero fit (`HEADLINE_FIT`) and the page read the same number.

Use it sparingly: the key word of the home headline, one word in a few main section titles and the sponsor headline, exactly five places in each language. Never in body copy or in the docs. The words are the `mark` fields of `app/lib/ui.ts`, next to the lines they sit in.

### The gopher

The home headline's mark carries a gopher peeking over its top edge (`app/components/gopher.tsx`). The art is drawn for the site and adapted from the Go gopher that Renée French designed (CC BY 4.0); the footer says so and links the licence. Every colour is a `--gopher-*` token.

- Geometry, all in em of the headline: the head is 1.6 cap heights tall, its centre sits at 70% of the mark's width plus the lean of the block's top edge, pulled left when needed so both paws stay inside that edge, and 66% of the head shows above the edge. A wrapper clips the head at the edge (plus 0.02em that the lime hides), so no pixel of it reaches the slanted side. Two paws grip the edge in front of the lime.
- Nothing about it changes layout: it is out of the flow, so it adds no width and no line height.
- Motion, transform and opacity only: the paws pop on at 120 ms, the head rises from behind the block as a spring (`--ease-spring`, 450 ms), then blinks once. Under reduced motion it is simply there.
- It shows only while the hero's copy container is at least 32rem wide, the width at which the first line fits on one line at the smallest headline size (a test ties the number to the measured line). Narrower, the mark wraps under the first line and the head would rise over it.

## Products named in a sentence

`InlineProduct` (`app/components/product-glyph.tsx`) sets a Versatile product inside running copy: its glyph at 1em, baseline-aligned with a small gap, then its name in bold ink, as one unit that never splits across lines; a link when it has a destination. The glyphs are one stroke set (`ProductGlyph`: vxlint, vxfmt, vxtest, vtc, shinsoku, versatile), in the accent colour, and the same set marks the tool cards, the benchmark rows and the family cards. Tools we compare against are plain text, never a logo.

## Family cards

The other tools of versatile.sh sit under the two large tool cells as separate `.bubble` cards in a grid of equal heights (one, two or four columns). The whole card is the link. Each card has the product glyph in a round tile, the name, the design-system Preview badge and one line of text, and an arrow at the top corner: a right arrow for a page of this site, an up-right arrow where the link leaves it. Hover and keyboard focus lift the card, turn its border and title to the accent, fill the glyph tile and nudge the arrow; reduced motion keeps the colour change and drops the movement.

## Benchmark strip

One row per tool and scenario, the same three parts at every width: who (tool with its glyph, scenario, peer), a range bar on a shared log scale (a round rail, the lo to hi range filled, the median a thin ink tick with a card-coloured ring) and the figure in words (the median, how many repositories, the range). Below 900px the row stacks as who, figure, bar. The scale is drawn once under the rows, labelled at every second power of two so labels cannot collide, and each bar carries small unlabelled ticks. A row that has no measurement shows its status instead of a bar. The platypus does not appear here.

## Mascot art

One file per hat size, with no outline, serves light and dark grounds (`app/assets/mascot/vx-platypus-hat-{1..5}.webp`); the white sticker outline of the old dark variants is gone, in the page and in the social cards. The home page meets the platypus in hats 1, 2 and 3 in the order of the page, from under the code block of the how-it-works section to the close; the hat grows from its first appearance.

## Fields

`Field` (`app/components/field.tsx`) is the one labelled control: a label tied to its input or select by id, a `bubble` control at the `--control` height, an optional hint. Number rows put the label left and a fixed-width control right, so a long label wraps without pushing the control. A select stays a field, not a Segmented, when its options are sentences.

## Copying a prompt

The `dashed` button copies a ready-to-paste prompt for a coding agent (`app/lib/agent-prompt.ts` holds the text in both languages and the scope per page); the label swaps to a check and a short confirmation for two seconds in a fixed box, announced through a separate, always present `role="status"` region (`CopyCommand` does the same). A prompt the browser cannot copy is shown in a textarea that floats over the page below the button, never in the flow, so the row and the hero keep their height.

On the home hero the three actions keep their row and the agent button has its own row below, so the hero is one row taller than before at every width, from the first paint; the rows are fixed structures, not a wrap that depends on label widths.

## Fonts and layout shift

Every face the first screen draws is preloaded in `app/root.tsx`: Space Grotesk 700 (headlines), Noto Sans 400 (text) and Noto Sans 600 (buttons, the product names in running copy). The monospace face is not, because its fallback has the same advance width (`size-adjust: 100%`). `test/font-preload.test.ts` reads the rules of the first-screen components, resolves each weight to its face in `fonts.css` and fails when one is not preloaded. It matches rules by selector, so it cannot see a face used by markup it does not know: add the new selector to its list.

## Hero headline fit

`app/lib/headline-fit.ts` is generated by `bun run headline` from the hero lines of every language, measured in Space Grotesk 700 with the mark's padding; `test/headline.test.ts` checks that the first line fits one line at every width from 768 up, and the widest piece at every width. A line that does not fit is a copy problem, not a test problem: the Portuguese hero line is "Ferramentas Go rápidas." because the longer "de alto desempenho" cannot fit the 520px column at 1100px at the 2.25rem floor. The test compares products by exact float equality, so a new line that is exactly at the limit can fail by one ulp; pick another word rather than loosen it.

## Guard

`test/shape.test.ts` fails on a corner radius in a stylesheet outside `shape.css`, on a `rounded` utility in markup or in an `@apply` (bare, with a side or an extra size, or with a variant), on a `border-radius` or `borderRadius` written as a string or an arbitrary utility, on a radius in `shape.css` that is not a token, on a button, badge or bubble skin class written by hand (on any element, with `role="button"`, on a component, or held in a variable) instead of through the helpers, on a mark outside the headline components, on a count of marks other than five per language, on a colour of the gopher that is not a token, on the gopher anywhere but the home headline, and on gopher motion that is not transform and opacity under no-preference. `test/font-preload.test.ts` guards the preloads above.

Limits: a control skinned with plain utilities and no skin class and no radius (`bg-lime px-4 py-2`) is not seen, and a string that merely looks like a class list (`'rounded up'`) is. The guards read source; none of them replaces looking at the page in a browser.
