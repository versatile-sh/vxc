package render_test

import (
	"bytes"
	"encoding/json"
	"flag"
	"go/token"
	"os"
	"path/filepath"
	"testing"

	"github.com/versatile-sh/go-versatile/port"
	"github.com/versatile-sh/go-versatile/render"
)

var update = flag.Bool("update", false, "rewrite the golden files")

var sample = []port.Finding{
	{Pos: token.Position{Filename: "a/b.go", Line: 3, Column: 7}, Rule: "forbid-call", Message: "use of `fmt.Println` forbidden"},
	{Pos: token.Position{Filename: "c d/e,f:g.go", Line: 10, Column: 1}, Rule: "doc-comment", Message: "100% wrong\nsecond line", Severity: port.Warn},
}

func output(t *testing.T, format string, findings []port.Finding) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := render.Write(&b, format, findings); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestEveryFormatMatchesItsGolden(t *testing.T) {
	for _, format := range render.Formats {
		t.Run(format, func(t *testing.T) {
			golden := filepath.Join("testdata", format+".golden")
			got := output(t, format, sample)
			if *update {
				if err := os.WriteFile(golden, got, 0o600); err != nil {
					t.Fatal(err)
				}
			}
			want, err := os.ReadFile(golden)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(got, want) {
				t.Fatalf("%s output:\n%s\nwant:\n%s", format, got, want)
			}
		})
	}
}

func TestNoFindingsIsAnEmptyDocument(t *testing.T) {
	if got := output(t, "text", nil); len(got) != 0 {
		t.Errorf("text = %q", got)
	}
	if got := output(t, "github", nil); len(got) != 0 {
		t.Errorf("github = %q", got)
	}
	var arr []any
	if err := json.Unmarshal(output(t, "json", nil), &arr); err != nil || arr == nil {
		t.Errorf("json = %v %v, want []", arr, err)
	}
}

func TestUnknownFormatIsAnError(t *testing.T) {
	if err := render.Write(&bytes.Buffer{}, "xml", nil); err == nil {
		t.Fatal("want an error")
	}
}

func TestSarifHasTheRequiredFieldsOfTheSchema(t *testing.T) {
	var log struct {
		Schema  string `json:"$schema"`
		Version string `json:"version"`
		Runs    []struct {
			Tool struct {
				Driver struct {
					Name  string `json:"name"`
					Rules []struct {
						ID string `json:"id"`
					} `json:"rules"`
				} `json:"driver"`
			} `json:"tool"`
			Results []struct {
				RuleID  string `json:"ruleId"`
				Level   string `json:"level"`
				Message struct {
					Text string `json:"text"`
				} `json:"message"`
				Locations []struct {
					Physical struct {
						Artifact struct {
							URI string `json:"uri"`
						} `json:"artifactLocation"`
						Region struct {
							StartLine   int `json:"startLine"`
							StartColumn int `json:"startColumn"`
						} `json:"region"`
					} `json:"physicalLocation"`
				} `json:"locations"`
			} `json:"results"`
		} `json:"runs"`
	}
	if err := json.Unmarshal(output(t, "sarif", sample), &log); err != nil {
		t.Fatal(err)
	}
	if log.Version != "2.1.0" || log.Schema == "" || len(log.Runs) != 1 {
		t.Fatalf("version=%q schema=%q runs=%d", log.Version, log.Schema, len(log.Runs))
	}
	run := log.Runs[0]
	if run.Tool.Driver.Name != "gvlint" || len(run.Tool.Driver.Rules) != 2 || len(run.Results) != len(sample) {
		t.Fatalf("driver=%+v results=%d", run.Tool.Driver, len(run.Results))
	}
	levels := map[string]bool{"error": true, "warning": true, "note": true, "none": true}
	declared := map[string]bool{}
	for _, r := range run.Tool.Driver.Rules {
		declared[r.ID] = true
	}
	for i, r := range run.Results {
		loc := r.Locations[0].Physical
		switch {
		case !declared[r.RuleID], !levels[r.Level], r.Message.Text == "", loc.Artifact.URI == "", loc.Region.StartLine < 1, loc.Region.StartColumn < 1:
			t.Errorf("result %d misses a required field: %+v", i, r)
		}
	}
	if run.Results[1].Level != "warning" || run.Results[0].Level != "error" {
		t.Errorf("levels = %s, %s", run.Results[0].Level, run.Results[1].Level)
	}
}
