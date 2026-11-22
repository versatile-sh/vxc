# docs/site

The documentation site of vxc, published at https://vxc.versatile.sh: a landing page and the docs, in English with a pt-BR translation.

## Stack

Fumadocs (`fumadocs-core`, `fumadocs-mdx`, `fumadocs-ui` as `@fumadocs/base-ui`) on React Router, with no server rendering: every page is prerendered to a file at build time. Tailwind 4, a static Orama search index, Bun for the scripts, the tests and the small server in `src/main.ts`. Every dependency is pinned to an exact version, and `bunfig.toml` refuses versions younger than seven days.

## Commands

From the repository root:

```sh
mise run site:dev      # http://localhost:3012, with reload
mise run site:build    # build/client: pages, search index, llms.txt, sitemap
mise run site:check    # the gate, part of mise run check
```

| Script | Does |
|---|---|
| `scripts/generate.ts` | Writes the pages that mirror a repository source (front matter key `source`) |
| `scripts/assets.ts` | Copies the mascot stages and the benchmark report into `public/` before a build |
| `scripts/postbuild.ts` | Writes each page as Markdown (`<page>.md`), `llms.txt`, `llms-full.txt`, `sitemap.xml` and `robots.txt` |
| `scripts/check-links.ts` | Fails on any internal link of the built site that leads nowhere |
| `scripts/check-sidebar.ts` | Fails when a label or a link appears twice in a built sidebar, or a sidebar link leads nowhere |
| `scripts/i18n.ts` | `status`, `check`, `extract`, `apply` for the pt-BR pages |
| `scripts/headline.ts` | Measures the hero headline on Instrument Serif and writes `app/lib/headline-fit.ts` (the widths that size the hero, the outlines of the drawn answer line); run `bun run headline` after changing the hero lines in `app/lib/ui.ts`, or `test/headline.test.ts` fails |
| `scripts/og.ts` | Renders the social cards `public/og/{en,pt-br}.png` and the logo mascot `public/vx-platypus.png` from mascot stage 1 (needs `rsvg-convert` and ImageMagick; run by hand, commit the result). The favicon set (`favicon.ico`, `icon-32/192/512.png`, `apple-touch-icon.png`) is copied from versatile-media `mascot/vx-platypus/favicon/` |

## Generated pages

The rule pages come from `lint/rules` (package and `Rule` doc comments, the options table of `docs/configuration.md`, a test fixture with its `// want` lines), the CLI reference from `vxlint -h`, the config reference from `docs/vxlint.schema.json`, the roadmap and the performance page from `docs/benchmarks/src/data.json`, and the configuration, nolint, output, exit-code, architecture, contributing, security, benchmark and release pages from the Markdown files of the same subject. Edit the source and run `bun run generate`; `site:check` fails while a generated page differs from its source, and so does `mise run site:drift` (part of `conform:fast`, so of both pre-push gates) whenever the branch changes a file listed in `scripts/generate.inputs`. A new source read by `scripts/generate.ts` goes into that list; a test fails when one is missing. The benchmark grid of the landing page is built at build time from `docs/benchmarks/history.jsonl` (the same-work pairs) and `docs/benchmarks/src/data.json` (the other rows, the corpora and the formatter peers) by `app/lib/bench.ts`; a test checks its speedups against `docs/benchmarks/results.md`. A tool or scenario with no measurement shows "not measured".

## Languages

English is the default language and has no URL prefix; pt-BR lives under `/pt-br/`. This reverses the direction of Versatile's other documentation sites, where Portuguese is the source: vxc is a public open-source developer tool, so its source language is English and pt-BR is produced from it.

- `page.mdx` is English, `page.pt-br.mdx` is pt-BR. A page with no pt-BR file shows English under both addresses.
- The pt-BR file is a build product. `scripts/i18n.ts` cuts the English page at its headings, takes code blocks and components out, and marks each translated section with the hash of the English text it came from, so only changed sections are translated again. Never edit a `.pt-br.mdx` by hand: the next `apply` drops a section whose source changed.
- The loop for a page that `bun scripts/i18n.ts status` lists as missing or behind: `extract <page> > file.json`, fill every `pt` field (a small model is enough), `apply <page> file.json`.
- The interface words are in `app/lib/layout.shared.tsx` (Fumadocs keys) and `app/lib/ui.ts` (the landing page and navigation).

## Differences from Versatile's other documentation sites

- English is the source language (see above).
- The landing page is a real page at `/`, not a redirect to the docs.
- Machine-readable output is kept and extended: `llms.txt`, `llms-full.txt` and every page as Markdown, plus `sitemap.xml`, `robots.txt`, canonical and hreflang links, Open Graph cards and JSON-LD.
- No Mermaid, artifact, catalog or diagram components: no page uses them yet.

## Navigation and visibility

The header holds Guide, Tools (a menu of shipped tools), Benchmarks and Contribute. The sidebar is one tree for all docs, built by `app/lib/sections.ts`: Introduction, a collapsible group per shipped tool (vxlint: Overview, Configure and integrate, Features, Reference, Benchmarks), then Resources and Contribute; each page appears once, and `test/sidebar.test.ts` fails otherwise. A new page must be placed there to show up in the sidebar.

A page with `status: planned`, `research`, `internal` or `coming-soon`, or `draft: true`, stays in the repository but is left out of the build: no route, no search entry, no sitemap or `llms.txt` line (`src/visibility.ts`). When the tool ships, change its status and add its folder back to `content/docs/guide/meta.json`.
