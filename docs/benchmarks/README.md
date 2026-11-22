# The benchmark report page

`index.html` is generated. Do not edit it: change the sources in `src/` and rebuild.

## Files

| File | Role |
|---|---|
| `src/report.html` | Template: styles, the page markup and the script. It holds no data |
| `src/data.json` | Every number and every text the page shows |
| `src/build-report.mjs` | Inlines the three fonts and `data.json` into the template and writes `index.html` |
| `index.html` | The result: one self-contained file, opened from disk, no network |

## Rebuild

```sh
mise run report
```

This installs the fonts from `docs/assets/src` and runs `node docs/benchmarks/src/build-report.mjs`. `mise run check` rebuilds the page and fails when `index.html` differs from the committed one, so commit the regenerated file with the change.

## data.json

Top level keys:

| Key | Type | Used by |
|---|---|---|
| `name`, `short`, `version`, `pitch` | strings | Header |
| `machine`, `versions`, `measured` | strings | Method tab |
| `tiers` | object, id to label | Tier chips in the Results tab |
| `kinds` | object, `syntax` and `typed` to label | Analysis chips and the presets |
| `corpora` | array, see below | Overview, Results, Method |
| `parity` | array of `{corpus, rule, gvlint, vlint}` | Parity table |
| `ships`, `notShipped` | list of `{name, text}`, string | Overview |
| `schedules`, `phases`, `recheck` | `{corpus, items: [{label, note, v, ours}]}`; schedules use `lo` and optional `hi` instead of `v`, plus `speedup` | Charts in the Under the hood tab |
| `landscape`, `tsReference`, `patterns` | arrays | Market comparison tab |
| `matrix` | `{cols, rows}`; a row is the feature, then one cell per column | golangci-lint vs gvlint tab |
| `log` | array of `{date, title, text}`, grouped by date in order | Development log tab |
| `roadmap` | array of `{title, status, text}` | Roadmap tab |
| `method.notes` | array of strings | Method tab |

Text fields accept backticks for inline code. Nothing else is interpreted; everything is escaped.

A corpus is `{id, name, pin, size, rows}`. A row is:

| Field | Meaning |
|---|---|
| `tool`, `note` | Name and the one-line qualifier under it |
| `tier` | A key of `tiers`; the ratio column is meaningful only for `equal` |
| `kind` | `syntax` or `typed`, optional; feeds the Syntax only and Typed linters presets |
| `warm_s`, `cold_s`, `cpu_s`, `rss_mb` | Seconds and megabytes; leave out what was not measured |
| `findings`, `speedup` | Optional |
| `ours` | `true` highlights the row and colours its bars |
| `status` | `killed` greys the row |

## Add a corpus

Append an object to `corpora` with its rows, then rebuild. The switcher, the tier chips with their counts, the chart and the cold and warm view follow by themselves. The Overview table uses the first two corpora and, in each, the first `equal` row with `ours` and the first without it.

## Add a row

Add it to the corpus `rows`. Give it a `tier` and, for the presets, a `kind`. A row with `warm_s` takes part in the rank and the chart; a row with both `warm_s` and `cold_s` shows two bars in the cold and warm view.

## Presets

The preset buttons of the Results tab are defined in `PRESETS` in `src/report.html`: each sets tier filters, a kind, a required column and a sort key in one step. When a preset leaves the current corpus empty the page switches to the first corpus that has rows.

## Navigation

The tabs are hash routed: `index.html#results`, `#hood`, `#market`, `#log`, `#versus`, `#roadmap`, `#method`. Arrow keys, Home and End move between tabs.
