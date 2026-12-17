package build

import (
	"slices"
	"strings"
	"testing"
	"testing/synctest"
)

func TestLinksAndVetsTakeWhatCompilesLeaveInTheOrderOfTheTests(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := NewSlots(4)
		s.Rank([]string{"slow", "middle", "quick"})
		var began []string
		leave := map[string]func(){}
		start := func(name string, enter func() func()) {
			go func() {
				l := enter()
				began, leave[name] = append(began, name), l
			}()
			synctest.Wait()
		}
		want := func(names string) {
			t.Helper()
			synctest.Wait()
			if got := strings.Join(began, " "); got != names {
				t.Fatalf("began %q, want %q", got, names)
			}
		}
		var compiles []func()
		for range 4 {
			compiles = append(compiles, s.compile())
		}
		start("link quick", func() func() { return s.Link("quick") })
		start("link unknown", func() func() { return s.Link("unknown") })
		start("link middle", func() func() { return s.Link("middle") })
		start("vet quick", func() func() { return s.vet("quick [quick.test]", false) })
		start("vet slow", func() func() { return s.vet("slow_test [slow.test]", false) })
		start("facts", func() func() { return s.vet("dep", true) })
		want("link quick vet quick")
		leave["vet quick"]()
		want("link quick vet quick facts")
		for _, done := range compiles[:3] {
			done()
		}
		want("link quick vet quick facts vet slow")
		leave["link quick"]()
		want("link quick vet quick facts vet slow link middle")
		for _, name := range slices.Clone(began)[2:] {
			leave[name]()
			synctest.Wait()
		}
		want("link quick vet quick facts vet slow link middle link unknown")
	})
}

func TestACompileOfADependencyNeverWaitsForASlot(t *testing.T) {
	s := NewSlots(1)
	defer s.Link("p")()
	s.compile()()
}
