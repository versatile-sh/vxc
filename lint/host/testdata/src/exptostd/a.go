package exptostd

import "golang.org/x/exp/maps" // want `Import statement 'golang.org/x/exp/maps' may be replaced by 'maps'`

func F(m map[string]int) []string { return maps.Keys(m) } // want `golang.org/x/exp/maps.Keys\(\) can be replaced by slices.AppendSeq\(make\(\[\]T, 0, len\(data\)\), maps.Keys\(data\)\)`
