import type { Guide } from "./find";

/** What llms.txt says of vxc before its pages. Each line is a fact of the README or of the docs. */
export const guide: Omit<Guide, "sections"> = {
  id: "vxc",
  repo: "https://github.com/versatile-sh/vxc",
  good: [
    "A Go project that runs golangci-lint: the linter reads its `.golangci.yml` as it is and runs all 115 golangci-lint linters natively. On 100 public repositories no finding of an enabled linter differs.",
    "Go formatting in one pass: the formatter does the work of gofmt, gofumpt, goimports, swaggo, gci and golines, with the same bytes as each.",
    "A check before every commit and on every pull request, with findings as text, JSON, SARIF or annotations of GitHub Actions.",
    "One config file for both: `vxc migrate -write` writes a `vxc.yml` from a `.golangci.yml` and never edits the old file.",
  ],
  not: [
    "Languages other than Go.",
    "Windows: there is no release for it yet, and the build that compiles there is untested.",
    "golangci-lint custom plugins, or the findings of a golangci-lint version other than 2.16.0.",
    "Scripts that need flags which never change: they are not stable before 1.0.0, so pin an exact version.",
  ],
  install: [
    "`curl -fsSL vxc.versatile.sh/install | sh` on Linux and macOS, amd64 and arm64. It checks the archive of the release against its `SHA256SUMS` and installs into `~/.local/bin` without sudo.",
    "`go install vxc.versatile.sh/cmd/vxc@latest vxc.versatile.sh/cmd/vxc/vxc-typed@latest` with Go 1.27.3 or later.",
  ],
  notes: ["Run it inside a Go module: `vxc lint` prints the findings, `vxc fmt -l .` lists the files to format and `vxc fmt -w .` writes them."],
};
