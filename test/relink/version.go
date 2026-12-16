package relink

// Version names the rules of relink: results that rest on patched binaries carry it, and a rule that turned out wrong is
// switched off under it. Every change of this package that can change a byte bumps it, then records it in testdata/version.
const Version = "3"
