# Design of the vxc docs site

The look comes from the UI kit of the Versatile sites, copied into `app/kit` (`kit.config.json`): tokens, type, corners, header, footer, buttons, fields, popups and the clay pieces. vxc keeps the kit's default accent, lime. This file holds only what the site adds. Never edit `app/kit`; a site rule in `app/site.css` or beside its component wins over the kit.

## Rules

- A colour, type size or corner is a token of the kit (`app/kit/styles/tokens.css`). Code uses `--code-*`, results use `--good`, `--bad` and `--wait`.
- Light is the default, dark is black. No glow, gradient, blur or decorative shadow.
- One main button in a view. The accent marks the chosen thing; as text it is `--accent-ink`.
- Motion answers a touch: transform and opacity, and nothing under reduced motion.
- The clay piece of vxc is the platypus. A piece stands where it means something, is shown whole and appears once on a page.

## Site values

`app/site.css` names what the kit has no token for: three line heights (`--leading-display`, `--leading-title`, `--leading-text`), `--gap-hair`, `--gap-column`, `--round-bar` for chart bars and `--clay-seat`. A benchmark bar is `BarLine`, a list of names and values is the kit's `Facts`.

## The hat

The platypus of the race never takes his hat off. Its brim grows 1.3 times each time the visitor comes back to the tab (`app/home/hat.ts`), and once both tips meet the edges of the window a saw cuts the page along it: the part below falls like a sheet of paper and the page fades back in. It happens once in a visit. `app/home/wears-hat.ts` is the only part of it that the home page loads; the rest is fetched the first time the tab is left. With reduced motion the brim takes its width at once and nothing falls. `test/hat.test.ts` guards all of it.

## Short pages

The 404 and the error page (`Problem`) have no footer, so they do not scroll. The header keeps a Tools menu and a sponsor button from 70rem up; below that the footer carries both.

## Playground

`app/components/playground` is a tool, not a form: a bar (tool as `Segmented`, example as `Select`, the passes of vxfmt as `Check` with a `Tip`, copy link), then the source and the result as two `Card`s of one fixed height (`--pg-body`), side by side from 64rem. The height does not change while the WebAssembly build loads, and the result's buttons are hidden, not removed, until there is a result. "Apply to editor" is the one main button. The rules of vxlint are folded below the panes, and only for vxlint. The editor is a textarea over a painted copy of its text; a line with a finding or an error is marked on its number.

## Copying a prompt

The prompt for a coding agent (`app/lib/agent-prompt.ts`) is one choice of the install block on the home. A docs page with a prompt of its own has `AgentPromptButton`: the label swaps to "copied" in a fixed box, and a prompt the browser cannot copy is shown in a textarea over the page. `useCopy` (`app/lib/use-copy.ts`) holds the clipboard call.

## Fonts and weight

`app/root.tsx` preloads the two faces of the first screen (`test/font-preload.test.ts`). `test/home-weight.test.ts` holds the budget of the built home: it is never raised to make a change pass.

## Effects and hydration

An effect is for what lives outside React: a document listener, an observer, a timer, a preload. `test/effects.test.ts` lists the effects that remain outside `app/kit` with their reasons, and fails on a new one, on any `useLayoutEffect` and on an effect whose only job is to set state. `test/hydration-dom.test.tsx` fails when the home hero or the prompt button renders differently on the client.

## Acceptance board

`/docs/guide/benchmarks#acceptance-board` (the `AcceptanceRun` block) shows the 100-repository run: the median of each phase and metric over every comparable repository, the repositories with their ratios, and the noise bands. A header explains its column in a tooltip, with numbers from the run's data. The home shows only the parity counts. `test/acceptance-sort-dom.test.tsx` guards the order and the medians.

## Sortable tables

Every sortable table takes its header, its order and its click from one place: `SortHead` (`app/components/sort-head.tsx`) draws the header cell of a column as a button with the column name and a caret (up or down on the sorted column, a faint pair on the others) and `aria-sort` on the cell; `sortBy`, `nextSort` and `ariaSortOf` (`app/lib/sort.ts`) order the rows, flip a direction and name it; `useSort` (`app/lib/use-sort.ts`) holds the order of a table that lives in the page, and `SortStatus` is the visually hidden `role="status"` that announces "Sorted by X, ascending" after the reader changes the order (empty on load). The benchmark grid (its order lives in the URL, so it calls `nextSort` itself) and the acceptance board of the home page both use them; there is no second implementation, and `test/acceptance-sort-dom.test.tsx` fails when either keeps its own `aria-sort`, `localeCompare` or `.sort(` outside the shared modules.

A click on the sorted column flips its direction; a click on another column starts it in its first direction: times shortest first, ratios best first, Go files largest first, names A to Z. Numbers sort as numbers, text by locale, a missing value goes last either way and ties keep the order of the data, so two clicks return to the same list. The full board opens sorted by Go files, largest first; the landing page's 33 open sorted by the ratio with empty caches, best first. The headers are native buttons, so Enter and Space work and the focus ring is the one of every control.
