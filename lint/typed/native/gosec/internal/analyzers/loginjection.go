package analyzers

import (
	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typed/native/gosec/internal/taint"
)

func logInjection() taint.Config {
	return taint.Config{
		Sources: []taint.Source{

			{Package: "net/http", Name: "Request", Pointer: true},
			{Package: "net/url", Name: "URL", Pointer: true},

			{Package: "os", Name: "Args", IsFunc: true},
			{Package: "os", Name: "Getenv", IsFunc: true},

			{Package: "bufio", Name: "Reader", Pointer: true},
			{Package: "bufio", Name: "Scanner", Pointer: true},
		},
		Sinks: []taint.Sink{
			{Package: "log", Method: "Print"},
			{Package: "log", Method: "Printf"},
			{Package: "log", Method: "Println"},
			{Package: "log", Method: "Fatal"},
			{Package: "log", Method: "Fatalf"},
			{Package: "log", Method: "Fatalln"},
			{Package: "log", Method: "Panic"},
			{Package: "log", Method: "Panicf"},
			{Package: "log", Method: "Panicln"},

			{Package: "log/slog", Method: "Info", CheckArgs: []int{0}},
			{Package: "log/slog", Method: "Warn", CheckArgs: []int{0}},
			{Package: "log/slog", Method: "Error", CheckArgs: []int{0}},
			{Package: "log/slog", Method: "Debug", CheckArgs: []int{0}},
			{Package: "log/slog", Method: "InfoContext", CheckArgs: []int{1}},
			{Package: "log/slog", Method: "WarnContext", CheckArgs: []int{1}},
			{Package: "log/slog", Method: "ErrorContext", CheckArgs: []int{1}},
			{Package: "log/slog", Method: "DebugContext", CheckArgs: []int{1}},
			{Package: "log/slog", Method: "Log", CheckArgs: []int{2}},
			{Package: "log/slog", Method: "LogAttrs", CheckArgs: []int{2}},
			{Package: "log/slog", Receiver: "Logger", Method: "Info", Pointer: true, CheckArgs: []int{1}},
			{Package: "log/slog", Receiver: "Logger", Method: "Warn", Pointer: true, CheckArgs: []int{1}},
			{Package: "log/slog", Receiver: "Logger", Method: "Error", Pointer: true, CheckArgs: []int{1}},
			{Package: "log/slog", Receiver: "Logger", Method: "Debug", Pointer: true, CheckArgs: []int{1}},
			{Package: "log/slog", Receiver: "Logger", Method: "InfoContext", Pointer: true, CheckArgs: []int{2}},
			{Package: "log/slog", Receiver: "Logger", Method: "WarnContext", Pointer: true, CheckArgs: []int{2}},
			{Package: "log/slog", Receiver: "Logger", Method: "ErrorContext", Pointer: true, CheckArgs: []int{2}},
			{Package: "log/slog", Receiver: "Logger", Method: "DebugContext", Pointer: true, CheckArgs: []int{2}},
			{Package: "log/slog", Receiver: "Logger", Method: "Log", Pointer: true, CheckArgs: []int{3}},
			{Package: "log/slog", Receiver: "Logger", Method: "LogAttrs", Pointer: true, CheckArgs: []int{3}},
		},
		Sanitizers: []taint.Sanitizer{

			{Package: "strings", Method: "ReplaceAll"},

			{Package: "strconv", Method: "Quote"},

			{Package: "net/url", Method: "QueryEscape"},

			{Package: "encoding/json", Method: "Marshal"},
			{Package: "encoding/json", Method: "MarshalIndent"},

			{Package: "strconv", Method: "Atoi"},
			{Package: "strconv", Method: "Itoa"},
			{Package: "strconv", Method: "ParseInt"},
			{Package: "strconv", Method: "ParseUint"},
			{Package: "strconv", Method: "ParseFloat"},
			{Package: "strconv", Method: "FormatInt"},
			{Package: "strconv", Method: "FormatFloat"},
		},
	}
}

func newLogInjectionAnalyzer(id string, description string) *analysis.Analyzer {
	config := logInjection()
	return taint.NewGosecAnalyzer(&taint.RuleInfo{ID: id, Description: description, Severity: "LOW"}, &config)
}
