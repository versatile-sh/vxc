package build

import (
	"context"
	"os"
	"slices"
	"strings"
	"sync"

	"github.com/versatile-sh/vxc/test/linktool"
)

const (
	shareFailures = 3
	shareAtLeast  = 40
)

// SharedLinks makes links with one process that reads every archive once and links in copies of itself. It writes the bytes of the
// stock linker, and whatever it does not finish is left to that one.
type SharedLinks struct {
	// Linker returns the linker that can serve for a toolchain, or "" as long as there is none.
	Linker func(linktool.Toolchain) string
	// Build, when set, starts to make that linker; links use it from the moment it is there.
	Build func(linktool.Toolchain)
	// Check, when set, makes every link with the stock linker as well and compares the two.
	Check bool
	// Log, when set, is told for every link who made it.
	Log func(pkg, what string)

	mu      sync.Mutex
	servers map[string]*linkServer
	failed  int
	closed  bool
}

type linkServer struct {
	once sync.Once
	proc *linkProcess
}

// Prepare says that a run is about to make that many links with the toolchain of b. For a few of them no linker is made.
func (s *SharedLinks) Prepare(b *Batch, links int) {
	if s == nil || s.Build == nil || b == nil || links < shareAtLeast {
		return
	}
	t := linktool.Toolchain{GOROOT: b.env["GOROOT"], Version: b.env["GOVERSION"], Tools: b.env["GOTOOLDIR"]}
	if s.Linker(t) == "" {
		s.Build(t)
	}
}

// Close ends the processes.
func (s *SharedLinks) Close() {
	if s == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.closed = true
	for _, v := range s.servers {
		v.once.Do(func() {})
		if v.proc != nil {
			v.proc.close()
		}
	}
}

// Otherwise tells how a package got its binary when no link was asked for here.
func (s *SharedLinks) Otherwise(pkg, why string) {
	if s != nil {
		s.note(pkg, "stock linker, by "+why)
	}
}

func (s *SharedLinks) note(pkg, what string) {
	if s.Log != nil {
		s.Log(pkg, what)
	}
}

func (s *SharedLinks) server(linker string, env []string) *linkServer {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed || s.failed >= shareFailures {
		return nil
	}
	if s.servers == nil {
		s.servers = map[string]*linkServer{}
	}
	key := linker + "\x00" + strings.Join(env, "\x00")
	v := s.servers[key]
	if v == nil {
		v = &linkServer{}
		s.servers[key] = v
	}
	return v
}

func sharable(args []string) bool {
	for i := 0; i < len(args); i++ {
		switch a := args[i]; {
		case a == "-s" || a == "-w" || a == "-buildmode=exe" || strings.HasPrefix(a, "-X=") || strings.HasPrefix(a, "-extld="):
		case a == "-X" && i+1 < len(args):
			i++
		default:
			return false
		}
	}
	return true
}

func (s *SharedLinks) link(ctx context.Context, in linkInput, dir, cfg, mainA, binary string, stock func() error) error {
	if s == nil {
		return stock()
	}
	if !in.plain || !sharable(in.args) {
		s.note(in.pkg, "stock linker: a kind of build or a flag that is not shared")
		return stock()
	}
	linker := s.Linker(in.toolchain)
	if linker == "" {
		s.note(in.pkg, "stock linker: the sharing one is not there")
		return stock()
	}
	v := s.server(linker, in.env)
	if v == nil {
		s.note(in.pkg, "stock linker: the sharing one has failed or ended")
		return stock()
	}
	v.once.Do(func() { v.proc, _ = startLinkProcess(ctx, linker, in.env) })
	made := binary + ".shared"
	defer os.Remove(made)
	why := v.proc.link(ctx, dir, slices.Concat([]string{"-o", made, "-importcfg", cfg}, in.args, []string{mainA}))
	if err := ctx.Err(); err != nil {
		return err
	}
	if why != nil {
		s.mu.Lock()
		s.failed++
		s.mu.Unlock()
		s.note(in.pkg, "stock linker: "+why.Error())
		return stock()
	}
	if s.Check {
		return s.compare(in.pkg, made, binary, stock)
	}
	s.note(in.pkg, "shared link")
	return os.Rename(made, binary)
}

func (s *SharedLinks) compare(pkg, made, binary string, stock func() error) error {
	if err := stock(); err != nil {
		s.note(pkg, "DIFFERENT: only the stock linker failed")
		return err
	}
	a, err := fileSum(made)
	if err != nil {
		return err
	}
	b, err := fileSum(binary)
	if err != nil {
		return err
	}
	if a != b {
		s.mu.Lock()
		s.failed = shareFailures
		s.mu.Unlock()
		s.note(pkg, "DIFFERENT bytes")
		return nil
	}
	s.note(pkg, "shared link, same bytes")
	return nil
}
