package cost_test

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/versatile-sh/vxc/test/cost"
)

func TestSaveWritesTheBytesOfJSONMarshal(t *testing.T) {
	for _, n := range []int{0, 3, 1023, 1024, 1025, 5000} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			dir := t.TempDir()
			b := cost.Open(dir, "/repo")
			b.Record("pkg/<a>&b", cost.Entry{Seconds: 1.5, CPUSeconds: 1e-7, RSSKiB: 10, FailedKey: "k"})
			for i := range n {
				b.RecordTest("pkg", fmt.Sprintf("Test%05d/é<%d>", (i*7919)%n, i), float64(i)/3, i%2 == 0)
			}
			if err := b.Save(); err != nil {
				t.Fatal(err)
			}
			want, err := json.Marshal(b)
			if err != nil {
				t.Fatal(err)
			}
			files, _ := filepath.Glob(filepath.Join(dir, "costs", "*.json"))
			if len(files) != 1 {
				t.Fatalf("book files: %v", files)
			}
			got, err := os.ReadFile(files[0])
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != string(want) {
				t.Fatalf("saved bytes differ from json.Marshal (%d vs %d bytes)", len(got), len(want))
			}
		})
	}
}
