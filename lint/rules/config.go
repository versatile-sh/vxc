package rules

import "github.com/versatile-sh/vxc/kit/config"

const (
	// FileName is the configuration file searched from the linted folder up to the module root.
	FileName = ".vxlint.yml"
	// LegacyFileName is the former name, still read with a warning.
	LegacyFileName = ".gvlint.yml"
)

// Config is a parsed .vxlint.yml.
type Config = config.Config[Options]

// Load reads and validates the file at path.
func Load(path string) (*Config, error) { return config.Load(path, Schema()) }

// Parse validates data as a configuration file found at path.
func Parse(path string, data []byte) (*Config, error) { return config.Parse(path, data, Schema()) }

// Find returns the nearest configuration file from start up to stop, the current name before the legacy one in each folder.
func Find(start, stop string) (string, bool) {
	return config.Find(start, stop, FileName, LegacyFileName)
}
