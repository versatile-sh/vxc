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

- Variants: `primary` (the paper-on-ink action), `accent` (lime, the one confirming action of a page), `secondary` (outline), `quiet` (no fill, for the third choice and for actions inside a field).
- Sizes: `xs` 2rem, `sm` 2.25rem, `md` 2.75rem, `lg` 3rem. The size sets `--control`, which drives the height, the icon-button width and the inline padding.
- An icon next to the label is a 1.25em SVG inside the same element; an icon-only button is `round`.
- A hero pairs one `primary`, one `secondary` and one `quiet` action; a page has at most one `accent`.

## One choice control

A choice between two to four options is a `Segmented` (`app/components/segmented.tsx`): a `bubble-word` track with a thumb that slides to the chosen option (a transform and an opacity change, 500 ms, the shared glide easing, none under reduced motion). It is a tab list or a radio group by the `role` the caller passes, with roving focus and arrow keys. The theme switch is the same control in pure CSS.

## The mark

`Mark` (`app/components/mark.tsx`, class `.mark`) puts a word or a short phrase of a headline on a lime block that leans like italics: the block is a pseudo-element skewed by -12deg with a little horizontal padding and the `--radius-word-tail` corner, and the text stays upright in ink on lime, in both themes. The phrase never breaks across lines. When the mark scrolls into view later, the block grows from left to right once over 400 ms; a mark already in view at load, and any mark under reduced motion, is drawn at once.

Use it sparingly: the key word of the home headline, one word in a few main section titles and the sponsor headline, five places in all. Never in body copy or in the docs. The words are the `mark` fields of `app/lib/ui.ts`, next to the lines they sit in.

## Guard

`test/shape.test.ts` fails on a corner radius or a `rounded-*` utility anywhere outside `shape.css`, on a radius in `shape.css` that is not a token, on a button, badge or bubble skin written by hand instead of through the helpers, and on a mark outside the headline components.
