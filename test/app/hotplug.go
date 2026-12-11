package app

import (
	"flag"
	"strings"
)

var goTestFlagTakesValue = map[string]bool{
	"C": true, "p": true, "asmflags": true, "buildmode": true, "compiler": true, "gccgoflags": true, "gcflags": true,
	"installsuffix": true, "ldflags": true, "mod": true, "modfile": true, "overlay": true, "pgo": true, "pkgdir": true,
	"tags": true, "toolexec": true, "exec": true, "o": true, "bench": true, "benchtime": true, "count": true,
	"covermode": true, "coverpkg": true, "cpu": true, "fuzz": true, "fuzztime": true, "fuzzminimizetime": true,
	"list": true, "outputdir": true, "parallel": true, "run": true, "shuffle": true, "skip": true, "timeout": true,
	"vet": true, "blockprofile": true, "blockprofilerate": true, "coverprofile": true, "cpuprofile": true,
	"memprofile": true, "memprofilerate": true, "mutexprofile": true, "mutexprofilefraction": true, "trace": true,
	"artifacts": false, "a": false, "n": false, "race": false, "msan": false, "asan": false, "cover": false,
	"v": false, "work": false, "x": false, "linkshared": false, "modcacherw": false, "trimpath": false, "json": false,
	"buildvcs": false, "failfast": false, "fullpath": false, "short": false, "benchmem": false, "c": false, "i": false,
}

var vetModes = []string{"on", "off", "auto"}

func goTestFlag(name string) (takesValue, known bool) {
	takesValue, known = goTestFlagTakesValue[strings.TrimPrefix(name, "test.")]
	return takesValue, known
}

func isBoolFlag(f *flag.Flag) bool {
	b, ok := f.Value.(interface{ IsBoolFlag() bool })
	return ok && b.IsBoolFlag()
}

func splitArgs(fs *flag.FlagSet, args []string) (own, goFlags, patterns []string) {
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			return own, append(goFlags, args[i+1:]...), patterns
		}
		if !strings.HasPrefix(a, "-") || a == "-" {
			patterns = append(patterns, a)
			continue
		}
		name, val, hasVal := strings.Cut(strings.TrimLeft(a, "-"), "=")
		if name == "args" {
			return own, append(goFlags, args[i:]...), patterns
		}
		next := i+1 < len(args)
		f := fs.Lookup(name)
		takesValue, known := goTestFlag(name)
		if f != nil && name == "vet" {
			v := val
			if !hasVal && next {
				v = args[i+1]
			}
			f = ownVet(f, v)
		}
		switch {
		case f != nil:
			own = append(own, a)
			if !hasVal && !isBoolFlag(f) && next {
				i++
				own = append(own, args[i])
			}
		case known:
			goFlags = append(goFlags, a)
			if !hasVal && takesValue && next {
				i++
				goFlags = append(goFlags, args[i])
			}
		case name == "h" || name == "help":
			own = append(own, a)
		default:
			return own, append(goFlags, args[i:]...), patterns
		}
	}
	return own, goFlags, patterns
}

func ownVet(f *flag.Flag, v string) *flag.Flag {
	for _, m := range vetModes {
		if v == m {
			return f
		}
	}
	return nil
}
