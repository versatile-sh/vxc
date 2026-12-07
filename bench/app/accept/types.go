// Package accept is the acceptance harness: golangci-lint and vxc run on the same pinned repositories, their
// findings and formatter results normalized to one shape, and every difference classified.
package accept

const (
	sideSchema       = "vxc-accept/side/1"
	comparisonSchema = "vxc-accept/comparison/1"
	summarySchema    = "vxc-accept/summary/1"

	// SideGolangci is the base side: golangci-lint and the formatters its config enables.
	SideGolangci = "golangci"
	// SideReadthrough is the first change side: vxlint reading the repository's .golangci.yml as it is, delegating
	// to golangci-lint the linters it does not have.
	SideReadthrough = "vxc-readthrough"
	// SideMigrate is the second change side: vxc migrate writes vxc.yml, then vxlint and vxfmt run with it.
	SideMigrate = "vxc-migrate"
)

// ChangeSides are the vxc sides each compared with the golangci side.
var ChangeSides = []string{SideReadthrough, SideMigrate}

// Repo is one line of accept/repos.jsonl: a repository pinned at a commit, with the facts a reader needs to rerun it.
type Repo struct {
	Repo         string            `json:"repo"`
	Stars        int               `json:"stars"`
	Commit       string            `json:"commit"`
	License      string            `json:"license"`
	Dir          string            `json:"dir,omitempty"`
	Config       string            `json:"config"`
	ConfigV      string            `json:"configVersion"`
	GoVersion    string            `json:"goVersion"`
	CILint       string            `json:"ciLint"`
	CILintLink   string            `json:"ciLintLink"`
	CIFormat     string            `json:"ciFormat"`
	CIFormatLink string            `json:"ciFormatLink"`
	GoFiles      int               `json:"goFiles"`
	Env          map[string]string `json:"env,omitempty"`
	Why          string            `json:"why"`
	Exclude      string            `json:"exclude,omitempty"`
}

// Known is one line of accept/known-differences.jsonl: a difference accepted for a reason that DIVERGENCES.md records.
type Known struct {
	Repo   string `json:"repo"`
	Linter string `json:"linter"`
	Kind   string `json:"kind"`
	Match  string `json:"match"`
	Reason string `json:"reason"`
	Link   string `json:"link"`
}

// Finding is one normalized finding: the path relative to the repository root, 1-based line and column, the
// golangci-lint linter name, the check inside it when the message starts with one, and the message.
type Finding struct {
	File      string `json:"file"`
	Line      int    `json:"line"`
	Col       int    `json:"col"`
	Linter    string `json:"linter"`
	Rule      string `json:"rule,omitempty"`
	Message   string `json:"message"`
	Generated bool   `json:"generated,omitempty"`
}

// Step is one command a side ran, with what the kernel accounted for it.
type Step struct {
	Name       string   `json:"name"`
	Command    []string `json:"command"`
	Dir        string   `json:"dir"`
	Exit       int      `json:"exit"`
	WallMs     int64    `json:"wallMs"`
	CPUMs      int64    `json:"cpuMs"`
	MaxRSSKiB  int64    `json:"maxRssKiB"`
	TreeRSSKiB int64    `json:"treeRssKiB"`
	Error      string   `json:"error,omitempty"`
	Env        []string `json:"env,omitempty"`
}

// Tool is one executable a side ran: its version line, the sha256 of the file and the Go toolchain that built it.
type Tool struct {
	Name    string `json:"name"`
	Version string `json:"version"`
	SHA256  string `json:"sha256"`
	Go      string `json:"go,omitempty"`
	Path    string `json:"-"`
}

// Lint is the lint result of a side: exit code, the findings sorted, apart the findings of formatters (a file that
// gofmt, gofumpt, goimports, gci, golines or swaggo would change), and the exclusion presets its config applies.
type Lint struct {
	Exit              int       `json:"exit"`
	Findings          []Finding `json:"findings"`
	FormatterFindings []Finding `json:"formatterFindings"`
	Presets           []string  `json:"presets,omitempty"`
	Errors            []string  `json:"errors,omitempty"`
}

// FileHash is a file a formatter changed and the sha256 of its formatted content.
type FileHash struct {
	File   string `json:"file"`
	SHA256 string `json:"sha256"`
}

// Fmt is the formatter result of a side: the files it would change, each with the hash of its result.
type Fmt struct {
	Ran        bool       `json:"ran"`
	Exit       int        `json:"exit"`
	Changed    []FileHash `json:"changed"`
	DiffSHA256 string     `json:"diffSha256"`
}

// Note is one line of what vxlint migrate and vxfmt migrate report about a golangci-lint config.
type Note struct {
	Tool   string `json:"tool"`
	Linter string `json:"linter"`
	Rule   string `json:"rule,omitempty"`
	Status string `json:"status"`
	Note   string `json:"note,omitempty"`
}

// Inputs is what a side's result depends on, with its digest; a side output is reused only when the digests are
// equal, and never when Unidentified is set; accept/schema/side.schema.json describes each field.
type Inputs struct {
	Policy        string                       `json:"policy"`
	Harness       string                       `json:"harness"`
	Timeout       string                       `json:"timeout"`
	Repo          string                       `json:"repo"`
	Commit        string                       `json:"commit"`
	Dir           string                       `json:"dir"`
	Config        string                       `json:"config"`
	ConfigVersion string                       `json:"configVersion"`
	ConfigSHA256  string                       `json:"configSha256"`
	Plugins       map[string]string            `json:"plugins,omitempty"`
	Mode          string                       `json:"mode"`
	Go            string                       `json:"go"`
	Tools         []Tool                       `json:"tools"`
	Env           map[string][]string          `json:"env"`
	GoEnv         map[string]map[string]string `json:"goEnv"`
	Executables   map[string]map[string]string `json:"executables"`
	Unidentified  []string                     `json:"unidentified,omitempty"`
	Digest        string                       `json:"digest"`
}

// Side is the normalized output of one side on one repository, the shape schema/side.schema.json describes.
type Side struct {
	Schema    string   `json:"schema"`
	Side      string   `json:"side"`
	Repo      string   `json:"repo"`
	Commit    string   `json:"commit"`
	GoVersion string   `json:"goVersion"`
	Inputs    Inputs   `json:"inputs"`
	Tools     []Tool   `json:"tools"`
	Overrides []string `json:"overrides"`
	Steps     []Step   `json:"steps"`
	Lint      Lint     `json:"lint"`
	Fmt       Fmt      `json:"fmt"`
	Notes     []Note   `json:"migrateNotes,omitempty"`
}

// Difference is one classified difference between the two sides.
type Difference struct {
	Class   string   `json:"class"`
	Side    string   `json:"side"`
	Finding *Finding `json:"finding,omitempty"`
	Other   *Finding `json:"other,omitempty"`
	File    string   `json:"file,omitempty"`
	Detail  string   `json:"detail,omitempty"`
	Known   string   `json:"known,omitempty"`
}

// Totals is the size of one side in a comparison.
type Totals struct {
	Findings       int   `json:"findings"`
	LintExit       int   `json:"lintExit"`
	FmtRan         bool  `json:"fmtRan"`
	FmtChanged     int   `json:"fmtChanged"`
	FmtExit        int   `json:"fmtExit"`
	LintWallMs     int64 `json:"lintWallMs"`
	LintCPUMs      int64 `json:"lintCpuMs"`
	LintRSSKiB     int64 `json:"lintRssKiB"`
	FmtWallMs      int64 `json:"fmtWallMs"`
	Errors         int   `json:"errors"`
	FormatFinds    int   `json:"formatterFindings"`
	TypecheckFinds int   `json:"typecheckFindings"`
}

// Comparison is the verdict on one repository, the shape schema/comparison.schema.json describes.
type Comparison struct {
	Schema      string         `json:"schema"`
	Path        string         `json:"path"`
	Repo        string         `json:"repo"`
	Commit      string         `json:"commit"`
	Verdict     string         `json:"verdict"`
	Matched     int            `json:"matched"`
	Base        Totals         `json:"golangci"`
	Change      Totals         `json:"vxc"`
	Gaps        []string       `json:"gaps"`
	Classes     map[string]int `json:"classes"`
	ByLinter    map[string]int `json:"byLinter"`
	Differences []Difference   `json:"differences"`
}
