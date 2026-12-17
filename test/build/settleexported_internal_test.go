package build

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestAnArchiveThatGoBuiltIsHandedOutWhileOtherPackagesStillCompile(t *testing.T) {
	dir := t.TempDir()
	gate := filepath.Join(dir, "gate")
	if err := os.WriteFile(filepath.Join(dir, "compile"), []byte("#!/bin/sh\nwhile [ ! -e '"+gate+"' ]; do sleep 0.01; done\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "big.go"), []byte("package big\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	node := func(id string, exported bool, files ...string) *schedNode {
		return &schedNode{pkg: &Node{Name: id, listed: listed{ImportPath: id, listedVet: listedVet{Dir: dir, GoFiles: files}}}, done: make(chan struct{}), exported: exported}
	}
	big, leaf := node("big", false, "big.go"), node("leaf", true)
	g := &Graph{nodes: map[string]*Node{"big": big.pkg, "leaf": leaf.pkg}, order: []string{"leaf", "big"}}
	s := &schedBatch{work: t.TempDir(), finished: make(chan struct{}), nodes: map[string]*schedNode{"big": big, "leaf": leaf}, budget: 1, graph: g, env: map[string]string{}, c: compiler{tools: dir}}
	s.exportOnce.Do(func() { s.exports = map[string]listed{"leaf": {ImportPath: "leaf", Export: "leaf.a"}} })
	go s.start(t.Context(), g, false, Instrument{})
	select {
	case <-leaf.done:
		if leaf.out != "leaf.a" {
			t.Errorf("out %q, err %v", leaf.out, leaf.err)
		}
	case <-time.After(10 * time.Second):
		t.Error("the archive waited for a compile that has nothing to do with it")
	}
	if err := os.WriteFile(gate, nil, 0o600); err != nil {
		t.Error(err)
	}
	<-s.finished
}
