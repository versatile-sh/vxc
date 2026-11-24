package memory_test

import (
	"runtime/debug"
	"testing"

	"github.com/versatile-sh/vxc/kit/memory"
)

func TestParseLimitReadsGOMEMLIMITSizes(t *testing.T) {
	for in, want := range map[string]int64{"0": 0, "512": 512, "512B": 512, "64KiB": 64 << 10, "512MiB": 512 << 20, "2GiB": 2 << 30, "1TiB": 1 << 40} {
		if got, err := memory.ParseLimit(in); err != nil || got != want {
			t.Errorf("ParseLimit(%q) = %d, %v; want %d", in, got, err, want)
		}
	}
	for _, in := range []string{"", "512MB", "-1", "1.5GiB", "GiB", "lots"} {
		if _, err := memory.ParseLimit(in); err == nil {
			t.Errorf("ParseLimit(%q) accepted", in)
		}
	}
}

func TestTheEnvironmentWinsOverTheConfigWhichWinsOverTheDefault(t *testing.T) {
	defer debug.SetGCPercent(debug.SetGCPercent(100))
	defer debug.SetMemoryLimit(debug.SetMemoryLimit(-1))
	env := map[string]string{}
	getenv := func(k string) string { return env[k] }
	def := memory.Config{GCPercent: 400}

	got, err := memory.Apply(getenv, memory.Config{Limit: "1GiB"}, def)
	if err != nil || got != (memory.Config{GCPercent: 400, Limit: "1GiB"}) || debug.SetGCPercent(-1) != 400 || debug.SetMemoryLimit(-1) != 1<<30 {
		t.Fatalf("config over default: %+v, %v", got, err)
	}
	debug.SetGCPercent(100)

	env["GOGC"], env["GOMEMLIMIT"] = "50", "2GiB"
	debug.SetMemoryLimit(5 << 30)
	got, err = memory.Apply(getenv, memory.Config{GCPercent: 200, Limit: "1GiB"}, def)
	if err != nil || got != (memory.Config{}) || debug.SetGCPercent(-1) != 100 || debug.SetMemoryLimit(-1) != 5<<30 {
		t.Fatalf("environment over config: %+v, %v", got, err)
	}
}

func TestATargetBelowOneOrABadLimitIsAnError(t *testing.T) {
	for _, c := range []memory.Config{{GCPercent: -1}, {Limit: "1GB"}} {
		if _, err := memory.Apply(func(string) string { return "" }, c, memory.Config{}); err == nil {
			t.Errorf("%+v accepted", c)
		}
	}
}

func TestOverKeepsWhatIsSet(t *testing.T) {
	top := memory.Config{GCPercent: 200, Limit: "1GiB"}
	if got := (memory.Config{Limit: "off"}).Over(top); got != (memory.Config{GCPercent: 200, Limit: "off"}) {
		t.Fatalf("got %+v", got)
	}
}

func TestPercentTowardAimsTheHeapGoalAtTheTarget(t *testing.T) {
	const mib = 1 << 20
	for _, c := range []struct {
		goal, live int64
		want       int
	}{{2560 * mib, 0, 400}, {2560 * mib, 300 * mib, 400}, {2560 * mib, 640 * mib, 300}, {2560 * mib, 1280 * mib, 100}, {2560 * mib, 2000 * mib, 100}} {
		if got := memory.PercentToward(c.goal, c.live, 100, 400); got != c.want {
			t.Errorf("PercentToward(goal %d MiB, live %d MiB) = %d, want %d", c.goal/mib, c.live/mib, got, c.want)
		}
	}
	if memory.HeapGoal(64<<30) != memory.HeapGoalCap || memory.HeapGoal(4<<30) != 1<<30 {
		t.Errorf("HeapGoal: %d and %d", memory.HeapGoal(64<<30), memory.HeapGoal(4<<30))
	}
}
