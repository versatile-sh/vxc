package rules

import "github.com/versatile-sh/vxc/kit/config"

const (
	// FileName is the configuration file searched from the linted folder up to the module root.
	FileName = ".vxlint.yml"
	// LegacyFileName is the former name, still read with a warning.
	LegacyFileName = ".gvlint.yml"
)

// FileNames are the two spellings of the per-tool file; a folder holding both is an error.
var FileNames = []string{FileName, ".vxlint.yaml"}

// Config is a parsed .vxlint.yml.
type Config = config.Config[Options]

// Load reads and validates the file at path.
func Load(path string) (*Config, error) { return config.Load(path, Schema()) }

// Parse validates data as a configuration file found at path.
func Parse(path string, data []byte) (*Config, error) { return config.Parse(path, data, Schema()) }

// ParseSection validates a per-tool file or the lint: section of a vxc.yml.
func ParseSection(s config.Section) (*Config, error) { return config.ParseSection(s, Schema()) }

// Find returns the nearest per-tool file from start up to stop, the current names before the legacy one in each folder.
func Find(start, stop string) (string, error) {
	return config.Nearest(start, stop, FileNames, LegacyFileName)
}
