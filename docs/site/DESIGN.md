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

- Variants: `primary` (the paper-on-ink action), `accent` (lime, the one confirming action of a page), `secondary` (outline), `quiet` (no fill, for the third choice, for actions inside a field and for the page-level copy of an agent prompt).
- Sizes: `xs` 2rem, `sm` 2.25rem, `md` 2.75rem, `lg` 3rem. The size sets `--control`, which drives the height, the icon-button width and the inline padding.
- An icon next to the label is a 1.25em SVG inside the same element; an icon-only button is `round`.
- A hero pairs one `accent` (lime, ink text), one `secondary` and one `quiet` action; a page has at most one `accent`, and a closing band repeats the choice with `primary`.

## One choice control

A choice between a few options is a `Segmented` (`app/components/segmented.tsx`, marked `data-component="segmented"`): a pill (`round`, the 9999px of `shape.css`) on the `--track` surface with one thumb that glides to the chosen option. Every tab and every choice of the site is this one component: the install methods, the hero card's scenarios and the results filters.

- Anatomy: the track (`.segmented`, `role="tablist"` or `role="radiogroup"` by the `tabs` prop), one button per option (`role="tab"` or `radio`, `aria-selected` or `aria-checked`, roving `tabIndex` so only the chosen one is a tab stop) and, inside each button, the thumb (`[data-pill]`) and the label (`.segmented-label`, UI sans, semibold). The thumb exists in every button and only the chosen one is drawn (`data-on`), so a change moves a flag and never remounts a node.
- Motion: the thumb of the new option plays one transform from where the old thumb was (`translateX` and `scaleX`, 500 ms, `--ease-glide`), measured in the click handler; under `prefers-reduced-motion` it steps with no animation. Arrow keys, Home and End move the choice, wrap at the ends and move the focus with it; a tab row wider than its box scrolls sideways to keep the chosen tab in view and never moves the page.
- Panels: with `ids`, tab `<ids>-tab-<value>` controls panel `<ids>-panel-<value>`; with `panel`, every tab controls the one panel of that id, which stays a single node whose content is swapped (the install block works so: one `role="tabpanel"`, one command box, only its text and the copy label change; `test/install-panels-dom.test.tsx` keeps the node's identity through every tab change).
- `test/segmented-dom.test.tsx` guards the roles, the roving tab stop, the thumb that stays the same node, the transform-only glide, the reduced-motion step and the keys.

The theme switch is the same pill language with its own two-state thumb, because it is an icon control with two states and no panels; the sort headers are buttons of a table, not choices, and share only the tokens (the muted ink, the mono face, the focus ring).

## The mark

`Mark` (`app/components/mark.tsx`, class `.mark`) puts a word or a short phrase of a headline on a lime block that leans like italics: the block is a pseudo-element skewed by -12deg, with sharp corners (no radius, by choice), and the text inside (`.mark-text`) leans by the same transform, upright face and all, so no browser synthesises an italic and the lean is the same everywhere; ink on lime, in both themes. The block holds the letters and no more: its top is 0.08em above the capitals and its bottom 0.08em below the baseline (`--mark-top` 0.204em and `--mark-bottom` 0.212em from the content area of the line, which is 0.984em above the baseline and 0.292em below it, for Space Grotesk 700). A word whose letters hang below the baseline (`hangsBelow` in `app/lib/mark.ts`: g, j, p, q, y, ç) gets the class `mark-deep`, and its block reaches 0.3em below the baseline so the tails stay on the lime. The phrase never breaks across lines. When the mark scrolls into view later, the block grows from left to right once over 400 ms; a mark already in view at load, and any mark under reduced motion, is drawn at once.

The mark's only metric that changes a line's width is its padding, `MARK_PAD_EM` in `app/lib/mark.ts`. The component sets it as `--mark-pad`, and `scripts/headline.ts` adds it to the piece of the headline that holds the marked word, so the hero fit (`HEADLINE_FIT`) and the page read the same number.

The text around a mark is wrapped in plain `.run` spans (`markWord`), and a gradient may be painted through those only: the dark hero line paints its light through `.run` with `background-clip: text`, never through an element that holds the mark. A positioned, isolated or skewed descendant of a `background-clip: text` element is painted again at the line's start, a ghost "Go" over the first word, and its animation repaints the clip on every frame. The gradient is vertical (light at the top, the text colour in the middle, a grey at the bottom), the same on every run, so the runs match without measuring.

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

The other tools of versatile.sh sit under the two large tool cells as separate `.bubble` cards in a grid of equal heights (one, two or four columns). The whole card is the link. Each card has the product's isometric illustration, the name, the design-system Preview badge and one line of text, and an arrow at the top corner: a right arrow for a page of this site, an up-right arrow where the link leaves it. Hover and keyboard focus lift the card, turn its border to the lime line and its title to the accent and nudge the arrow; reduced motion keeps the colour change and drops the movement. The section label ("More from versatile.sh") carries a short lime rule before it.

### Isometric illustrations

`ProductIllustration` (`app/components/product-illustration.tsx`) draws each product of the family cards as a small flat isometric scene, in code, on one grid: 48 by 48 units, one cell of 5.2 units, x running right and down, y left and down, z up, each scene centred in its box. Three tones of the palette (`--hat-lit`, `--hat-shade`, `--hat-rim`, the colours of the platypus hats, so they follow the theme), a `--hat-line` outline and a lime accent (`--hat-top-*`, `--lime-line`). They are decoration: `aria-hidden`, not focusable, 3rem on the card. vxtest is a Go package box with a check on its lime lid and a test tube beside it; vtc is a graph node routing to three lanes; shinsoku is a task block running on a track with speed lines; versatile.sh is a stack of three hats with the lime one on top. The stroke glyph set (`ProductGlyph`) stays for inline names, the tool cells and the benchmark rows. `test/product-illustration.test.tsx` fails when a scene leaves the box, uses a colour that is not a class coloured from tokens, loses its lime accent or is missing for a card.

## Benchmark strip

One row per tool and scenario, the same three parts at every width: who (tool with its glyph, scenario, peer), a range bar on a shared log scale (a round rail, the lo to hi range filled, the median a thin ink tick with a card-coloured ring) and the figure in words (the median, how many repositories, the range). Below 900px the row stacks as who, figure, bar. The scale is drawn once under the rows, labelled at every second power of two so labels cannot collide, and each bar carries small unlabelled ticks. A row that has no measurement shows its status instead of a bar. The platypus does not appear here.

## Tooltip

`Tooltip` (`app/components/tooltip.tsx`) is the one tooltip: a short explanation of a control, on the popover surface (`--color-fd-popover`, a 1px `--line-strong` border, the `bubble-word` shape, `--tip-shadow`), UI sans at 0.75rem, 17.5rem at most, with a small rotated-square arrow that points at the control. It wraps the control through a render prop that hands over the id to describe itself with (`aria-describedby`), opens on pointer hover and on keyboard focus, and closes on pointer leave, on blur and on Escape (one document listener while it is open). It is `position: fixed` and `pointer-events: none`, so no scroll box clips it and it can never take or block a click: a sortable header still sorts. It opens below the control and flips above when there is no room, centred on the control and kept 0.5rem inside the screen, with the arrow staying on the control; it appears with opacity and a 0.25rem translate only (0.15 s, `--ease-settle`), at once under reduced motion. The headers of the acceptance board and of the benchmark grid, and the footnote of the grid's strip, use it. `test/tooltip-dom.test.tsx` guards the placement (centred, clamped at both edges, flipped), the wiring and the CSS.

## Theme switch

The switch is a sun and moon pill. A click opens the new theme as a clip-path circle on `::view-transition-new(root)` that grows from 0 to the distance to the farthest corner of the viewport, `hypot(max(x, w - x), max(y, h - y))`, from the pointer (the centre of the switch when the keyboard activated it: `detail` 0 or no pointer position). The circle is animated from `revealSwap` once the transition is ready, and the old snapshot has no animation. The iris belongs to the theme switch only: a page link never waits on an animation, the router navigates at once and links prefetch their route on intent. Without the API, or under reduced motion, the theme changes at once. The thumb (`[data-thumb]`) is one node that never remounts: it slides with `translateX` for 300 ms on `--ease-pill` (`cubic-bezier(0.3, 1.4, 0.5, 1)`) while the circle opens, its position and icon following the root's `dark` class, and the sun and the moon inside it cross-fade and turn with opacity and transform only. The rule that stops transitions during a swap skips the switch so its thumb slides together with the iris. `test/iris-dom.test.ts` guards the origin and its order before the transition, the thumb's identity and the instant paths.

## Acceptance board

The landing page shows the board of the 100-repository run in two layers. The summary table (median of each phase and metric, the range and how the repositories split) is computed over every comparable repository, 67 of 100 in the current run. Under it the table lists the 33 with the highest ratio with empty caches, the fastest first (the order is `fastest()` in `app/lib/acceptance-model.ts`), labelled "The 33 fastest of 67 measured repositories" with a link to the full table; the reader can still sort within those 33. The full page (`/docs/guide/benchmarks#acceptance-board`, the `AcceptanceRun` block) shows the same board with every comparable repository and, after the table, what the landing page leaves out: the noise bands, the repositories that ran on a Go version the run did not judge, what the colours mean, and the list of the repositories with no ratio and why. A header explains its column in a tooltip: what is measured, the median of how many runs, and for each ratio the noise band of the run (the numbers come from the run's data, never typed) with what the accent, the amber and the gray mean. `test/acceptance-sort-dom.test.tsx` guards the 33, the medians over all 67, the moved notes and the tips in both languages.

## Mascot art

One file per hat size, with no outline, serves light and dark grounds (`app/assets/mascot/vx-platypus-hat-{1..5}.webp`); the white sticker outline of the old dark variants is gone, in the page and in the social cards. The home page meets the platypus in hats 1, 2 and 3 in the order of the page, from under the code block of the how-it-works section to the close; the hat grows from its first appearance.

## Fields

`Field` (`app/components/field.tsx`) is the one labelled control: a label tied to its input or select by id, a `bubble` control at the `--control` height, an optional hint. Number rows put the label left and a fixed-width control right, so a long label wraps without pushing the control. A select stays a field, not a Segmented, when its options are sentences.

## Copying a prompt

The prompt for a coding agent (`app/lib/agent-prompt.ts` holds the text in both languages and the scope per page) is the last choice of the install block on the home hero: `go install | mise | Install script | Homebrew | Agent` (pt-br `Agente`). The Agent panel is the same command box as the others, holding the prompt in mono type wrapped to three lines with a fade at the foot, a chevron button that shows it whole (up to 16rem, scrolling) or short again, and one quiet action that reads "Copy the prompt" and swaps to "Copied" for 1.6 seconds in a fixed box. A separate, always present `role="status"` region announces "Copied: paste it into your agent". The hero's action row keeps three buttons.

All five panels of the install block are mounted in the one cell of a grid (`.install-panels` is `display: grid`, every `.install-panel` is `grid-area: 1 / 1`), so the block is as tall as the tallest panel, the three-line Agent box, at every tab and switching tabs moves nothing. The panels that are not chosen are `visibility: hidden` with `aria-hidden` and `inert`, never `display: none` (which would leave the cell and let the height follow the chosen panel), and each stretches to fill the cell, its content centred. Every panel is drawn as the same box, the command box (`.command bubble`): the "coming" note of Install script and Homebrew uses it too, with no box of its own and no dashed variant. The tabs and panels are tied by `Segmented`'s `ids` (`aria-controls` and `aria-labelledby`). The Agent box is rebuilt when its tab is left or chosen, so it always opens short and an expanded prompt never keeps the block tall on another tab. `test/install-panels-dom.test.tsx` clicks through every tab and fails when a panel leaves the cell, when the cell, the hidden state or the note's chrome changes in the stylesheet, and when a note is not drawn as the command box.

A page that has no install block (the vxlint and vxfmt pages and the getting-started guide) keeps one quiet button, `AgentPromptButton`, that copies the same prompt; a prompt the browser cannot copy is shown in a textarea that floats over the page below the button, never in the flow. `useCopy` (`app/lib/use-copy.ts`) holds the clipboard call and the feedback timer for the three copy controls.

## Fonts and layout shift

Every face the first screen draws is preloaded in `app/root.tsx`: Space Grotesk 700 (headlines), Noto Sans 400 (text) and Noto Sans 600 (buttons, the product names in running copy). The monospace face is not, because its fallback has the same advance width (`size-adjust: 100%`). `test/font-preload.test.ts` reads the rules of the first-screen components, resolves each weight to its face in `fonts.css` and fails when one is not preloaded. It matches rules by selector, so it cannot see a face used by markup it does not know: add the new selector to its list.

## Hero headline fit

`app/lib/headline-fit.ts` is generated by `bun run headline` from the hero lines of every language, measured in Space Grotesk 700 with the mark's padding; `test/headline.test.ts` checks that the first line fits one line at every width from 768 up, and the widest piece at every width. The mark's block height does not enter the fit, only its width. A line that does not fit is a copy problem, not a test problem: the Portuguese hero line is "Ferramentas Go rápidas." because the longer "de alto desempenho" cannot fit the 520px column at 1100px at the 2.25rem floor. The test compares products by exact float equality, so a new line that is exactly at the limit can fail by one ulp; pick another word rather than loosen it.

## Lime accents

The site was bland, so lime appears where it earns its place and nowhere else, always from tokens: `--lime-line` (the lime in the dark theme, a deeper lime, `#8fb212`, on paper), `--thumb-line` (lime on the dark thumb of the light theme, a deep lime on the light thumb of the dark theme) and `--accent-rule` (2px, the one thickness).

| Where | What |
| --- | --- |
| The hero's first action | `button({ variant: 'accent' })`, ink on lime, the only accent of the page |
| The active tab of a `Segmented` | A lime hairline along the foot of the thumb |
| The section label of the family cards | A 1.5rem rule before it |
| The large tool cells | A lime line along the top edge that draws from the left on hover and focus (a `scaleX` transform, 400 ms, none under reduced motion) |
| The family cards | The border turns lime on hover and focus |

There are no section eyebrows above the headlines of this site, so there is nothing else to underline; do not add lime to body copy, to links or to borders at rest.

## Effects and hydration

An effect is for what lives outside React: a document listener, an observer, a timer, a preload. `test/effects.test.ts` lists the effects that remain with their reasons, and fails on a new one, on any `useLayoutEffect` and on an effect whose only job is to set state. State that differs after hydration (the benchmark grid's "ready" flag) comes from `useHydrated` (`app/lib/use-hydrated.ts`, `useSyncExternalStore`), not from an effect that flips it. A mark or the footer wordmark arms its draw-in only when it starts below the fold, so nothing in view disappears and redraws at hydration. `test/hydration-dom.test.tsx` renders the first-screen components on the server, hydrates them, and fails on a recoverable error or on any change of markup other than the `data-draw`, `data-ready` and `data-state` flags, so no width changes when the page wakes up; a component that renders differently on the client fails it.

## Sortable tables

Every sortable table takes its header, its order and its click from one place: `SortHead` (`app/components/sort-head.tsx`) draws the header cell of a column as a button with the column name and a caret (up or down on the sorted column, a faint pair on the others) and `aria-sort` on the cell; `sortBy`, `nextSort` and `ariaSortOf` (`app/lib/sort.ts`) order the rows, flip a direction and name it; `useSort` (`app/lib/use-sort.ts`) holds the order of a table that lives in the page, and `SortStatus` is the visually hidden `role="status"` that announces "Sorted by X, ascending" after the reader changes the order (empty on load). The benchmark grid (its order lives in the URL, so it calls `nextSort` itself) and the acceptance board of the home page both use them; there is no second implementation, and `test/acceptance-sort-dom.test.tsx` fails when either keeps its own `aria-sort`, `localeCompare` or `.sort(` outside the shared modules.

A click on the sorted column flips its direction; a click on another column starts it in its first direction: times shortest first, ratios best first, Go files largest first, names A to Z. Numbers sort as numbers, text by locale, a missing value goes last either way and ties keep the order of the data, so two clicks return to the same list. The full board opens sorted by Go files, largest first; the landing page's 33 open sorted by the ratio with empty caches, best first. The headers are native buttons, so Enter and Space work and the focus ring is the one of every control.

## Guard

`test/shape.test.ts` fails on a corner radius in a stylesheet outside `shape.css`, on a `rounded` utility in markup or in an `@apply` (bare, with a side or an extra size, or with a variant), on a `border-radius` or `borderRadius` written as a string or an arbitrary utility, on a radius in `shape.css` that is not a token, on a button, badge or bubble skin class written by hand (on any element, with `role="button"`, on a component, or held in a variable) instead of through the helpers, on a mark outside the headline components, on a count of marks other than five per language, on a block taller than the letters, on `background-clip: text` anywhere but on a `.run`, on a colour of the gopher that is not a token, on the gopher anywhere but the home headline, on gopher motion that is not transform and opacity under no-preference, and on lime accents that are not tokens or that move with more than a transform. `test/font-preload.test.ts` guards the preloads above, `test/effects.test.ts` and `test/hydration-dom.test.tsx` the effects and the hydration, `test/install-panels-dom.test.tsx` the one-cell install block, and `test/product-illustration.test.tsx` the illustrations.

Limits: a control skinned with plain utilities and no skin class and no radius (`bg-lime px-4 py-2`) is not seen, and a string that merely looks like a class list (`'rounded up'`) is. The effect guard counts calls per file, so a removed effect and a new one in the same file cancel out. The guards read source; none of them replaces looking at the page in a browser.
