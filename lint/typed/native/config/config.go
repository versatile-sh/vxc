// Package config is staticcheck's config package as vxc code: the stylecheck settings, read from the staticcheck.conf
// files of a package's directory and of every directory above it, or fixed from linters.settings.staticcheck.
package config

import (
	"errors"
	"fmt"
	"go/ast"
	"go/token"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"

	"github.com/BurntSushi/toml"
	"golang.org/x/tools/go/analysis"
)

// Config holds the settings of staticcheck.conf; Checks is parsed and merged but read by no check.
type Config struct {
	Checks                  []string `toml:"checks"`
	Initialisms             []string `toml:"initialisms"`
	DotImportWhitelist      []string `toml:"dot_import_whitelist"`
	HTTPStatusCodeWhitelist []string `toml:"http_status_code_whitelist"`
}

// FileName is the name of the file Load reads in each directory.
const FileName = "staticcheck.conf"

var resultType = reflect.TypeFor[*Config]()

// Analyzer loads the configuration of a package from the directory of its first file outside the user's cache
// directory, and gives the default one when every file is there.
var Analyzer = &analysis.Analyzer{
	Name:             "config",
	Doc:              "loads configuration for the current package tree",
	Run:              run,
	RunDespiteErrors: true,
	ResultType:       resultType,
}

// Default returns staticcheck's default configuration; its lists are shared and must not be changed.
func Default() Config { return defaults }

var defaults = Config{
	Checks: []string{"all"},
	Initialisms: []string{
		"ACL", "API", "ASCII", "CPU", "CSS", "DNS",
		"EOF", "GUID", "HTML", "HTTP", "HTTPS", "ID",
		"IP", "JSON", "QPS", "RAM", "RPC", "SLA",
		"SMTP", "SQL", "SSH", "TCP", "TLS", "TTL",
		"UDP", "UI", "GID", "UID", "UUID", "URI",
		"URL", "UTF8", "VM", "XML", "XMPP", "XSRF",
		"XSS", "SIP", "RTP", "AMQP", "DB", "TS",
	},
	DotImportWhitelist: []string{
		"simd/archsimd",
		"github.com/mmcloughlin/avo/build",
		"github.com/mmcloughlin/avo/operand",
		"github.com/mmcloughlin/avo/reg",
	},
	HTTPStatusCodeWhitelist: []string{"200", "400", "404", "500"},
}

// Settings returns the configuration linters.settings.staticcheck gives: each list it sets replaces the default one
// as it is, and staticcheck.conf files are not read.
func Settings(initialisms, dotImports, httpCodes []string) Config {
	def := Default()
	return Config{
		Checks:                  def.Checks,
		Initialisms:             orDefault(initialisms, def.Initialisms),
		DotImportWhitelist:      orDefault(dotImports, def.DotImportWhitelist),
		HTTPStatusCodeWhitelist: orDefault(httpCodes, def.HTTPStatusCodeWhitelist),
	}
}

func orDefault(v, def []string) []string {
	if v == nil {
		return def
	}
	return v
}

// Fixed returns an analyzer that gives every package cfg in place of Analyzer.
func Fixed(cfg Config) *analysis.Analyzer {
	return &analysis.Analyzer{
		Name:             Analyzer.Name,
		Doc:              "gives the configuration of linters.settings.staticcheck",
		Run:              func(*analysis.Pass) (any, error) { c := cfg; return &c, nil },
		RunDespiteErrors: true,
		ResultType:       resultType,
	}
}

// With returns a copy of a that reads its configuration from by, or a itself when a reads none.
func With(a, by *analysis.Analyzer) *analysis.Analyzer {
	i := slices.IndexFunc(a.Requires, func(r *analysis.Analyzer) bool { return r.ResultType == resultType })
	if i < 0 {
		return a
	}
	c := *a
	c.Requires = slices.Clone(a.Requires)
	c.Requires[i] = by
	return &c
}

// For returns the configuration of the package a pass analyses.
func For(pass *analysis.Pass) *Config {
	for _, r := range pass.Analyzer.Requires {
		if r.ResultType == resultType {
			return pass.ResultOf[r].(*Config)
		}
	}
	panic(pass.Analyzer.Name + " requires no configuration analyzer")
}

func run(pass *analysis.Pass) (any, error) {
	dir := directory(pass.Files, pass.Fset)
	if dir == "" {
		cfg := Default()
		return &cfg, nil
	}
	cfg, err := Load(dir)
	if err != nil {
		return nil, fmt.Errorf("error loading staticcheck.conf: %w", err)
	}
	return &cfg, nil
}

func directory(files []*ast.File, fset *token.FileSet) string {
	if len(files) == 0 {
		return ""
	}
	cache, err := os.UserCacheDir()
	if err != nil {
		cache = ""
	}
	for _, f := range files {
		name := fset.PositionFor(f.Pos(), true).Filename
		if cache != "" && strings.HasPrefix(name, cache) {
			continue
		}
		return filepath.Dir(name)
	}
	return ""
}

// ParseError is a staticcheck.conf that is not valid TOML.
type ParseError struct {
	Filename string
	toml.ParseError
}

// Load merges the staticcheck.conf files of dir and the directories above it onto the default, nearest last: a list a
// file sets replaces the inherited one, where "inherit" stands for it, and adjacent repeated elements are kept once.
func Load(dir string) (Config, error) {
	confs, err := parse(dir)
	if err != nil {
		return Config{}, err
	}
	conf := confs[len(confs)-1]
	for i := len(confs) - 2; i >= 0; i-- {
		conf = conf.merge(confs[i])
	}
	conf.Checks = normalize(conf.Checks)
	conf.Initialisms = normalize(conf.Initialisms)
	conf.DotImportWhitelist = normalize(conf.DotImportWhitelist)
	conf.HTTPStatusCodeWhitelist = normalize(conf.HTTPStatusCodeWhitelist)
	return conf, nil
}

func parse(dir string) ([]Config, error) {
	var out []Config
	for dir != "" {
		path := filepath.Join(dir, FileName)
		fi, err := os.Stat(path)
		if os.IsNotExist(err) || (err == nil && !fi.Mode().IsRegular()) {
			up := filepath.Dir(dir)
			if up == dir {
				break
			}
			dir = up
			continue
		}
		if err != nil {
			return nil, err
		}
		cfg, err := decode(path)
		if err != nil {
			return nil, err
		}
		out = append(out, cfg)
		up := filepath.Dir(dir)
		if up == dir {
			break
		}
		dir = up
	}
	return append(out, Default()), nil
}

func decode(path string) (Config, error) {
	f, err := os.Open(path)
	if err != nil {
		return Config{}, err
	}
	defer f.Close()
	var cfg Config
	if _, err := toml.NewDecoder(f).Decode(&cfg); err != nil {
		var perr toml.ParseError
		if errors.As(err, &perr) {
			return Config{}, ParseError{Filename: path, ParseError: perr}
		}
		return Config{}, err
	}
	return cfg, nil
}

func (c Config) merge(o Config) Config {
	if o.Checks != nil {
		c.Checks = inherit(c.Checks, o.Checks)
	}
	if o.Initialisms != nil {
		c.Initialisms = inherit(c.Initialisms, o.Initialisms)
	}
	if o.DotImportWhitelist != nil {
		c.DotImportWhitelist = inherit(c.DotImportWhitelist, o.DotImportWhitelist)
	}
	if o.HTTPStatusCodeWhitelist != nil {
		c.HTTPStatusCodeWhitelist = inherit(c.HTTPStatusCodeWhitelist, o.HTTPStatusCodeWhitelist)
	}
	return c
}

func inherit(parent, list []string) []string {
	out := make([]string, 0, len(parent)+len(list))
	for _, el := range list {
		if el == "inherit" {
			out = append(out, parent...)
		} else {
			out = append(out, el)
		}
	}
	return out
}

func normalize(list []string) []string {
	if len(list) > 1 {
		kept := make([]string, 0, len(list))
		kept = append(kept, list[0])
		for i, el := range list[1:] {
			if el != list[i] {
				kept = append(kept, el)
			}
		}
		list = kept
	}
	if slices.Contains(list, "inherit") {
		panic(`unresolved "inherit"`)
	}
	return list
}
