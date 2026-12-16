# golangci-lint command-line flags and their vxlint equivalent

Source: the "Coming from golangci-lint" table of vxc `docs/configuration.md` (present in v0.4.0). A leading `run` is accepted and does nothing. Check a flag against `vxlint -h` of the installed binary before you emit it.

| golangci-lint | vxlint | What changes |
|---|---|---|
| `run`, `run ./...`, `run .` | `vxlint` | nothing |
| `run ./pkg` | `vxlint ./pkg` | vxlint is recursive: sub-folders of `pkg` are linted too |
| `-c path`, `--config path` | `-config path` | nothing |
| `--no-config` | `-no-config` | nothing |
| `--timeout 5m` | `-timeout 5m` | exit 4 when exceeded |
| `--build-tags a,b` | `-tags a,b` | lists add up |
| `-j 4`, `--concurrency 4` | `-workers 4` | findings never change |
| `-n`, `--new`, `--new-from-rev`, `--new-from-merge-base`, `--new-from-patch`, `--whole-files` | same names | nothing |
| `--max-issues-per-linter`, `--max-same-issues`, `--uniq-by-line` | same names | nothing |
| `--uniq-by-line` | same name | default on in both; with separate `go vet` and staticcheck as the old setup, pass `-uniq-by-line=false` to compare finding for finding |
| `-v`, `--verbose` | accepted | prints nothing more |
| `--tests=false` | rejected as a flag. Add the item `"*_test.go"` to the `exclude:` list of `.vxlint.yml` (create the key only when absent: a second `exclude:` key is a YAML error and vxlint exits 2) (the old `.golangci.yml` stays untouched); if it already sets `run.tests: false`, `vxlint migrate` carries that over by itself | test files are not linted, as before; verified on v0.4.0 against golangci-lint 2.15.0 on a seeded package: same findings |
| `--issues-exit-code`, `--path-prefix`, `--path-mode`, `--modules-download-mode` | the `run.` and `output.` keys of the `.golangci.yml` | no flag; tell the user |
| `-E`, `-D`, `--enable-only`, `--default`, `--fast-only` | the `linters` of the config, or `-rules` and `-typed` | linters chosen on the command line now live in the config: show the diff |
| `--out-format`, `--output.json.path stdout`, `--output.*` | `-format text`, `json`, `sarif` or `github` | the shape of the output differs: check every consumer of the JSON |
| `--fix` | none; `vxfmt -w` for formatters | vxlint never rewrites files: autofix is lost |
| `golangci-lint fmt` | `vxfmt` | a separate tool, ticked separately |

For every flag in the old command, show its row and the decision before the lint step changes.
