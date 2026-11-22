package measure

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"time"
)

// Row is one line of docs/benchmarks/history.jsonl: one measured tool on one corpus in one mode, optionally compared with a baseline tool.
// The Gvlint fields and the gvbench sources exist only to read rows recorded before the rename.
type Row struct {
	Date          string      `json:"date"`
	Session       string      `json:"session"`
	VxlintCommit  string      `json:"vxlint_commit"`
	VxlintVersion string      `json:"vxlint_version"`
	GvlintCommit  string      `json:"gvlint_commit,omitempty"`
	GvlintVersion string      `json:"gvlint_version,omitempty"`
	Tool          string      `json:"tool"`
	ToolVersion   string      `json:"tool_version"`
	Peers         string      `json:"peers,omitempty"`
	Corpus        string      `json:"corpus"`
	CorpusCommit  string      `json:"corpus_commit"`
	Rules         []string    `json:"rules"`
	Mode          string      `json:"mode"`
	Runs          *int        `json:"runs"`
	MedianS       *float64    `json:"median_s"`
	MinS          *float64    `json:"min_s"`
	CI95          *[2]float64 `json:"ci95"`
	CPUS          *float64    `json:"cpu_s"`
	RSSMB         *float64    `json:"rss_mb"`
	TreeRSSMB     *float64    `json:"tree_rss_mb,omitempty"`
	Findings      *int        `json:"findings"`
	BaselineTool  *string     `json:"baseline_tool"`
	Ratio         *float64    `json:"ratio"`
	RatioCI95     *[2]float64 `json:"ratio_ci95"`
	PValue        any         `json:"p_value,omitempty"`
	Source        string      `json:"source"`
	Note          string      `json:"note"`
	Suite         string      `json:"suite,omitempty"`
	PValueCPU     any         `json:"p_value_cpu,omitempty"`
	PValueRSS     any         `json:"p_value_rss,omitempty"`
	Preliminary   bool        `json:"preliminary,omitempty"`
}

var sources = []string{"vxbench compare", "vxbench run", "vxbench probe parser", "gvbench compare", "gvbench run", "tm rusage", "backfill"}

var modes = []string{"warm", "cold", "rerun", "inner", "new-from-rev"}

// Validate reports why a row may not enter the history: a missing identity field, an unknown mode or source, a bad date or an inverted interval.
func (r Row) Validate() error {
	if _, err := time.Parse(time.DateOnly, r.Date); err != nil {
		return fmt.Errorf("date %q is not an ISO day", r.Date)
	}
	for name, v := range map[string]string{"session": r.Session, "tool": r.Tool, "corpus": r.Corpus} {
		if v == "" {
			return fmt.Errorf("%s is empty", name)
		}
	}
	if !slices.Contains(modes, r.Mode) {
		return fmt.Errorf("mode %q is not one of %v", r.Mode, modes)
	}
	if !slices.Contains(sources, r.Source) {
		return fmt.Errorf("source %q is not one of %v", r.Source, sources)
	}
	for _, ci := range []*[2]float64{r.CI95, r.RatioCI95} {
		if ci != nil && ci[0] > ci[1] {
			return fmt.Errorf("interval [%g, %g] is inverted", ci[0], ci[1])
		}
	}
	if p, ok := r.PValue.(float64); ok && (p < 0 || p > 1) {
		return fmt.Errorf("p_value %g is outside [0, 1]", p)
	}
	if r.Ratio != nil && r.BaselineTool == nil {
		return errors.New("ratio without baseline_tool")
	}
	return nil
}

// AppendHistory validates rows and appends them to path as JSON lines in one write, creating the file; it never reads or rewrites what is there, and writes nothing when a row is invalid.
func AppendHistory(path string, rows ...Row) error {
	var buf bytes.Buffer
	for i, r := range rows {
		if err := r.Validate(); err != nil {
			return fmt.Errorf("history row %d: %w", i, err)
		}
		if r.Rules == nil {
			r.Rules = []string{}
		}
		line, err := json.Marshal(r)
		if err != nil {
			return err
		}
		buf.Write(line)
		buf.WriteByte('\n')
	}
	f, err := os.OpenFile(filepath.Clean(path), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	if _, err := f.Write(buf.Bytes()); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// Round4 rounds to four decimals so history lines stay short and stable.
func Round4(v float64) float64 { return math.Round(v*1e4) / 1e4 }

// LinkRatios fills Ratio for every row that names a baseline_tool, as the baseline's median over the row's median, when the batch holds the baseline in the same corpus, mode and note.
func LinkRatios(rows []Row) {
	for i := range rows {
		r := &rows[i]
		if r.BaselineTool == nil || r.MedianS == nil || *r.MedianS <= 0 {
			continue
		}
		for _, b := range rows {
			if b.Tool == *r.BaselineTool && b.Corpus == r.Corpus && b.Mode == r.Mode && b.Note == r.Note && b.MedianS != nil {
				ratio := Round4(*b.MedianS / *r.MedianS)
				r.Ratio = &ratio
			}
		}
	}
}
