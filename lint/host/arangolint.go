package host

import "go.augendre.info/arangolint/pkg/analyzer"

func arangolintLinter() Linter { return named("arangolint", analyzer.NewAnalyzer()) }
