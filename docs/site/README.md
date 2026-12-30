# docs/site

The documentation site of vxc, published at https://vxc.versatile.sh: a landing page and the docs, in English with a pt-BR translation.

vxc is a Go toolkit. Its linter reads your golangci-lint config and its formatter writes what gofmt writes, in a fraction of the time.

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
| `scripts/postbuild.ts` | Writes each page as Markdown (`<page>.md`), `llms.txt`, `llms-full.txt`, `sitemap.xml` and `robots.txt` |
| `scripts/check-links.ts` | Fails on any internal link of the built site that leads nowhere |
| `scripts/check-client.ts` | Fails when the built browser bundle references `process` outside a `typeof process` guard: a module that reads the file system at import time (such as `app/lib/bench.ts`, reached by `app/lib/source.ts`) must read it at call time, or the route that loads it never hydrates |
| `scripts/check-header.ts` | Fails when the header differs between the built pages of one language |
| `scripts/check-sidebar.ts` | Fails when a label or a link appears twice in a built sidebar, or a sidebar link leads nowhere |
| `scripts/check-find.ts` | Fails when a built page breaks a rule of "Search engines and assistants" below |
| `scripts/dates.ts` | Writes `content-dates.json`, the day the text of each page last changed; with `check`, fails while a page is newer than its day |
| `scripts/i18n.ts` | `status`, `check`, `extract`, `apply` for the pt-BR pages |

## Generated pages

The rule pages come from `lint/rules` (package and `Rule` doc comments, the options table of `docs/configuration.md`, a test fixture with its `// want` lines), the CLI reference from `vxlint -h`, the config reference from `docs/vxlint.schema.json`, the roadmap and the performance page from `docs/benchmarks/src/data.json`, and the configuration, nolint, output, exit-code, architecture, contributing, security, benchmark and release pages from the Markdown files of the same subject. Edit the source and run `bun run generate`; `site:check` fails while a generated page differs from its source, and so does `mise run site:drift` (part of `conform:fast`, so of both pre-push gates) whenever the branch changes a file listed in `scripts/generate.inputs`. A new source read by `scripts/generate.ts` goes into that list; a test fails when one is missing. The benchmark grid of the landing page is built at build time from `docs/benchmarks/history.jsonl` (the same-work pairs) and `docs/benchmarks/src/data.json` (the other rows, the corpora and the formatter peers) by `app/lib/bench.ts`; a test checks its speedups against `docs/benchmarks/results.md`. A tool or scenario with no measurement shows "not measured". The home draws the race (`app/lib/race.ts`, `app/home/race.tsx`: two tools on one scale, a peer with no record is never a number) and the month of waiting (`app/home/savings.tsx`, `project` in `app/lib/race-model.ts`) from the same recorded runs, read through `docs/benchmarks/src/records.mjs` so that records marked invalid never show.

## The look

The site uses the UI kit of the Versatile sites, copied into `app/kit` as `kit.config.json` asks. Never edit the copy: `node app/kit/verify.mjs`, part of `site:check`, fails when somebody does. `DESIGN.md` says what this site adds to the kit.

## Pages outside the docs

`/resources`, `/sponsor` and `/playground` (both languages) are routes of their own in `app/routes/`, built on `PageShell` (`app/components/page-shell.tsx`) and the kit's `PageHead`; their copy is in `app/lib/ui.ts`.

## Languages

English is the default language and has no URL prefix; pt-BR lives under `/pt-br/`. This reverses the direction of Versatile's other documentation sites, where Portuguese is the source: vxc is a public open-source developer tool, so its source language is English and pt-BR is produced from it.

- `page.mdx` is English, `page.pt-br.mdx` is pt-BR. A page with no pt-BR file shows English under both addresses.
- The pt-BR file is a build product. `scripts/i18n.ts` cuts the English page at its headings, takes code blocks and components out, and marks each translated section with the hash of the English text it came from, so only changed sections are translated again. Never edit a `.pt-br.mdx` by hand: the next `apply` drops a section whose source changed.
- The loop for a page that `bun scripts/i18n.ts status` lists as missing or behind: `extract <page> > file.json`, fill every `pt` field (a small model is enough), `apply <page> file.json`.
- The interface words are in `app/lib/layout.shared.tsx` (Fumadocs keys) and `app/lib/ui.ts` (the landing page and navigation; the home sentences are in `app/lib/home-copy.ts`).

## Search engines and assistants

`src/family.ts` (the products, with the one sentence that says what each is), `src/find.ts` (the head, the structured data, `sitemap.xml`, `robots.txt` and `llms.txt`) and `scripts/check-find.ts` have the same bytes in every Versatile site: change them in all of them. What only vxc says is in `app/lib/seo.ts` and, for `llms.txt`, in `src/guide.ts`.

- **Title.** At most 60 characters, no two the same, with words that a person types into a search box. `seoTitle` in the front matter wins over `<title> · vxc`.
- **Description.** 110 to 160 characters that answer the title. It also stands under the title of the page. Generated pages take both from `scripts/generate.ts`.
- **Day.** After a change of text run `bun run dates` and commit `content-dates.json`: `lastmod` and `dateModified` come from it, because the image is built without git history. `site:check` fails while it is behind.
- **Languages.** Search engines list the English pages only (issue #789). `translationsListed` in `app/lib/i18n.ts` holds that decision: with `true` the pt-BR pages lose their `noindex`, both languages name each other and the sitemap holds both. `scripts/postbuild.ts` and the tests follow it.

## Differences from Versatile's other documentation sites

- English is the source language (see above).
- The landing page is a real page at `/`, not a redirect to the docs.
- Machine-readable output is kept and extended: `llms.txt`, `llms-full.txt` and every page as Markdown, plus `sitemap.xml`, `robots.txt`, canonical links, Open Graph cards and JSON-LD.
- No Mermaid, artifact, catalog or diagram components: no page uses them yet.

## Navigation and visibility

The header holds Guide, Benchmarks, Playground and Resources. The sidebar is one tree for all docs, built by `app/lib/sections.ts`: Introduction, a collapsible group per shipped tool (vxlint: Overview, Configure and integrate, Features, Reference, Benchmarks), then Resources and Contribute; each page appears once, and `test/sidebar.test.ts` fails otherwise. A new page must be placed there to show up in the sidebar.

A page with `status: planned`, `research`, `internal` or `coming-soon`, or `draft: true`, stays in the repository but is left out of the build: no route, no search entry, no sitemap or `llms.txt` line (`src/visibility.ts`). When the tool ships, change its status and add its folder back to `content/docs/guide/meta.json`.

## The benchmark grid

`/docs/guide/benchmark-grid` (`/pt-br/docs/guide/benchmark-grid`) is a hand-written page whose body is `<BenchGrid />` (`app/components/bench-grid.tsx`): a sortable, filterable, monospace table per case, in three groups, each case opening with an explanation card. The filters (tool, tier, use case, repository, scenario) and the sort live in the address query (`tool`, `tier`, `use`, `repo`, `scenario`, `sort`, `dir`; `app/lib/grid-query.ts`), written in place with `history.replaceState` through `app/lib/use-search.ts` so the router fetches no route data again; the default state leaves the address clean, and a value the page does not offer is ignored. A sort bar above the tables orders by speedup, tool or scenario (the column last clicked joins it as a fourth choice), and the fastest-first toggle returns to the default. Tier S against syntactic peers, tier T against typed peers, and tier S against a peer that type-checks for nothing the rule needs (`groupOf` in `app/lib/grid-model.ts`); a group with no row is not drawn.

Every number is read from a record of `docs/benchmarks/history.jsonl` (the id of a record is the first 10 hex digits of the SHA-256 of its line). `app/lib/grid.ts` joins the records with `docs/benchmarks/src/data.json` for today's comparisons and with `docs/benchmarks/grid.json` for the rows the measurement adds:

- a record that a correction marks `invalid` never shows, and a row that cites one is dropped;
- a row cites its records in `records.ours` and `records.peer`; the loader throws when an id is not in `history.jsonl` or when `wall_s`, `cpu_s` or `rss_mb` differ from the medians of those records;
- the Record column marks `v2` (format-2 records, runnable again), `legacy` (records with no scenario, binary hash or pins) and `unbacked` (no record, on the re-measure list, with its reason in `unbacked`); the info button of a row lists the record ids, the vxc commit, the binary hashes, the cache state and the machine load.

`grid.json` is optional: it is not committed until a measurement writes rows into it, and `vxbench results -check` fails a committed one with no rows. When it exists it is validated at build time by `gridFileSchema` (zod, strict: an unknown field fails the build, naming its path). It is `{ schema: 1, generated, prices, rows, cases?, summary? }`:

| Field | Holds |
|---|---|
| `rows[]` | One comparison of one vxc tool against one peer on one repository, case and mode: `id`, `tool`, `tier` and `peer_tier` (`S` syntax, `T` types), `use_case`, `case` (the key of its explanation card), `scope`, `corpus`, `corpus_commit`, `records {ours, peer}`, `unbacked`, `mode` (`warm`, `cold`, `cached`), `peer`, `peer_version`, `wall_s`, `cpu_s` and `rss_mb` (each `{ours, peer}`: the medians in seconds and MB), `ratio` (peer wall time over vxc wall time, above 1 is faster) and `pct_better` (`100 * (1 - 1/ratio)`, both null together when no ratio may be published), `rank {place, of}`, `n` (runs per side), `equal_output` (true when the findings were compared line by line, null when not checked), `findings`, `binary_commit`, `prelim`, `cache`, `load`, and optionally `economics {cpu_saved_s, ci_min_saved_1k, usd_saved_1k}` (derived from the medians and `prices` when absent) |
| `cases{}` | The explanation card of a case, keyed by `case`: `title`, `about`, `finds`, `example[]` (`{code, rule}`), `peer`, `identical` and optionally `takeaway`, each text as `{en, pt-br}`. A case with no entry uses the registry of `app/lib/grid-registry.ts`; the one-line takeaway is computed from the rows when absent |
| `summary` | The whole SDK against the chain of peers it replaces: `scope`, `covers`, `missing`, `chain`, `runs_per_month`, `cpu_s_per_run`, `ci_min_per_month`, `usd_per_month` (each `{ours, peer}`), `unbacked`, `method {n, cache, load, binary_commit, corpus_commit, session}`. Without it the page derives a partial one from the published projections and marks it `unbacked` |
| `prices` | `usd_per_ci_minute`, `source`, `accessed`: the CI price behind every money figure, which is a projection, never a measurement |

A row of `grid.json` replaces an adapted row with the same case, repository, mode, peer and scope. A row that names an internal tool is dropped, as everywhere on the site. `test/grid.test.ts` and `test/grid-dom.test.tsx` pin the contract and the rendering.
