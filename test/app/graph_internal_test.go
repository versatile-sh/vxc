package app

import (
	"os"
	"testing"
)

func TestActionGraphIsTakenOnlyWhenSomethingReadsIt(t *testing.T) {
	t.Setenv("VXC_DEBUG", "")
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", "")
	t.Setenv("VXTEST_ACTIONGRAPH", "")
	if g := (options{}).actionGraph(); len(g.flag) != 0 || g.path != "" {
		t.Errorf("a plain run asked go for its action graph: %+v", g)
	}
	for name, o := range map[string]options{
		"trace":  {traceFile: "t.json"},
		"junit":  {junit: "j.xml"},
		"report": {report: "r.json"},
		"otlp":   {otlp: "http://localhost:4318"},
	} {
		g := o.actionGraph()
		if len(g.flag) != 1 || g.path == "" {
			t.Errorf("%s: want the action graph taken, got %+v", name, g)
		}
		_ = os.Remove(g.path)
	}
}

func TestActionGraphCanBeAskedForByEnvironment(t *testing.T) {
	t.Setenv("VXC_DEBUG", "")
	t.Setenv("VXTEST_ACTIONGRAPH", "1")
	g := (options{}).actionGraph()
	if len(g.flag) != 1 {
		t.Fatalf("VXTEST_ACTIONGRAPH=1 must take the action graph, got %+v", g)
	}
	_ = os.Remove(g.path)
}
