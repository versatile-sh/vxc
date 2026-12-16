// Command sbom writes the third-party licence file of one release platform and the SPDX 2.3 and CycloneDX 1.6
// documents of a whole release, from the build info and symbol tables of the released binaries.
package main

import (
	"bytes"
	"crypto/sha256"
	"debug/buildinfo"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"
)

var binaries = []string{"vxc", "vxc-typed", "vxlint", "vxfmt", "vxtest"}

var firstParty = []string{"github.com/versatile-sh/vxc", "vxc.versatile.sh"}

var allowed = map[string]bool{"MIT": true, "BSD-2-Clause": true, "BSD-3-Clause": true, "Apache-2.0": true, "ISC": true, "Unlicense": true, "0BSD": true}

var (
	licenceName = regexp.MustCompile(`(?i)^(licen[cs]e|copying|unlicense)([-._].*)?$`)
	noticeName  = regexp.MustCompile(`(?i)^notice([-._].*)?$`)
	sourceExt   = regexp.MustCompile(`(?i)\.(go|ts|tsx|js|mjs|cjs|json|sh|py|rs|yml|yaml|toml|svg|css|html)$`)
	leading     = regexp.MustCompile(`(?m)^[\s>#*/]+`)
	space       = regexp.MustCompile(`\s+`)
)

type module struct {
	Path, Version, Sum string
	Platforms          []string
	Licence            string
	Files              []string
}

type vendored struct {
	Path     string  `json:"path"`
	Module   *string `json:"module"`
	Version  *string `json:"version"`
	Licence  *string `json:"licence"`
	pkg      string
	linkedBy []string
}

type binary struct {
	Platform, Name, SHA256, Main, Go string
	Settings                         map[string]string
	Deps                             []string
}

type release struct {
	Version   string
	Created   string
	Go        string
	Archives  map[string]string
	Binaries  []*binary
	Modules   map[string]*module
	First     map[string]*module
	Vendored  []*vendored
	Platforms []string
}

func main() {
	if len(os.Args) < 2 {
		fail(errors.New("usage: sbom licences|documents [flags]"))
	}
	fs := flag.NewFlagSet(os.Args[1], flag.ExitOnError)
	version := fs.String("version", "", "release version without the v")
	src := fs.String("src", "", "the tagged source tree")
	modcache := fs.String("modcache", "", "the GOMODCACHE the binaries were built from")
	goroot := fs.String("goroot", "", "GOROOT of the toolchain that built the binaries")
	stage := fs.String("stage", "", "folder that holds one vxc_<version>_<os>_<arch> folder per platform")
	dist := fs.String("dist", "", "folder that holds the archives; the documents are written here")
	platform := fs.String("platform", "", "the <os>_<arch> whose licence file to print")
	epoch := fs.Int64("epoch", 0, "creation time in Unix seconds, the tag commit time for a reproducible document")
	_ = fs.Parse(os.Args[2:])
	if *version == "" || *src == "" || *modcache == "" || *stage == "" {
		fail(errors.New("sbom needs -version, -src, -modcache and -stage"))
	}
	r, err := load(*version, *src, *modcache, *stage, *platform)
	if err != nil {
		fail(err)
	}
	switch os.Args[1] {
	case "licences":
		if *platform == "" || *goroot == "" {
			fail(errors.New("sbom licences needs -platform and -goroot"))
		}
		err = writeLicences(os.Stdout, r, *src, *modcache, *goroot, *platform)
	case "documents":
		if *dist == "" {
			fail(errors.New("sbom documents needs -dist"))
		}
		r.Created = time.Unix(*epoch, 0).UTC().Format(time.RFC3339)
		if r.Archives, err = archives(*dist, *version, r.Platforms); err == nil {
			err = writeDocuments(r, *dist)
		}
	default:
		err = fmt.Errorf("unknown command %q", os.Args[1])
	}
	if err != nil {
		fail(err)
	}
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "sbom:", err)
	os.Exit(1)
}

func isFirstParty(p string) bool {
	return slices.ContainsFunc(firstParty, func(f string) bool { return p == f || strings.HasPrefix(p, f+"/") })
}

func load(version, src, modcache, stage, only string) (*release, error) {
	r := &release{Version: "v" + version, Modules: map[string]*module{}, First: map[string]*module{}}
	dirs, err := filepath.Glob(filepath.Join(stage, "vxc_"+version+"_*"))
	if err != nil {
		return nil, err
	}
	sort.Strings(dirs)
	for _, d := range dirs {
		plat := strings.TrimPrefix(filepath.Base(d), "vxc_"+version+"_")
		if only != "" && plat != only {
			continue
		}
		r.Platforms = append(r.Platforms, plat)
		for _, name := range binaries {
			b, err := readBinary(filepath.Join(d, name), plat, name)
			if err != nil {
				return nil, err
			}
			if r.Go == "" {
				r.Go = b.Go
			} else if r.Go != b.Go {
				return nil, fmt.Errorf("%s/%s was built with %s, not %s", plat, name, b.Go, r.Go)
			}
			r.Binaries = append(r.Binaries, b)
		}
	}
	if len(r.Binaries) == 0 {
		return nil, fmt.Errorf("no binaries under %s for version %s", stage, version)
	}
	for _, b := range r.Binaries {
		info, _ := buildinfo.ReadFile(filepath.Join(stage, "vxc_"+version+"_"+b.Platform, b.Name))
		mods := append([]*debugModule{{info.Main.Path, info.Main.Version, info.Main.Sum}}, depsOf(info)...)
		for _, m := range mods {
			key := m.Path + "@" + m.Version
			b.Deps = append(b.Deps, key)
			set := r.Modules
			if isFirstParty(m.Path) {
				set = r.First
			}
			e := set[key]
			if e == nil {
				e = &module{Path: m.Path, Version: m.Version, Sum: m.Sum}
				if !isFirstParty(m.Path) {
					e.Licence, e.Files = licenceOf(filepath.Join(modcache, escape(m.Path)+"@"+m.Version))
				}
				set[key] = e
			}
			if !slices.Contains(e.Platforms, b.Platform) {
				e.Platforms = append(e.Platforms, b.Platform)
			}
		}
	}
	for _, m := range r.Modules {
		if !allowedExpr(m.Licence) {
			return nil, fmt.Errorf("%s@%s: licence %q is not allowed (tools/licence-gate.ts owns the policy)", m.Path, m.Version, m.Licence)
		}
	}
	r.Vendored, err = loadVendored(src)
	if err != nil {
		return nil, err
	}
	return r, linkVendored(r, stage, version)
}

type debugModule struct{ Path, Version, Sum string }

func depsOf(info *buildinfo.BuildInfo) []*debugModule {
	var out []*debugModule
	for _, d := range info.Deps {
		m := d
		if d.Replace != nil {
			m = d.Replace
		}
		out = append(out, &debugModule{m.Path, m.Version, m.Sum})
	}
	return out
}

func readBinary(path, plat, name string) (*binary, error) {
	info, err := buildinfo.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	b := &binary{Platform: plat, Name: name, Main: info.Main.Path, Go: info.GoVersion, Settings: map[string]string{}}
	for _, s := range info.Settings {
		b.Settings[s.Key] = s.Value
	}
	b.SHA256, err = fileSum(path)
	return b, err
}

func fileSum(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	s := sha256.Sum256(data)
	return hex.EncodeToString(s[:]), nil
}

func escape(p string) string {
	var b strings.Builder
	for _, r := range p {
		if r >= 'A' && r <= 'Z' {
			b.WriteByte('!')
			r += 'a' - 'A'
		}
		b.WriteRune(r)
	}
	return b.String()
}

// identify returns the SPDX identifiers whose standard text a licence file carries, as tools/licence-gate.ts does.
func identify(text string) []string {
	t := strings.ToLower(strings.TrimSpace(space.ReplaceAllString(leading.ReplaceAllString(text, ""), " ")))
	found := map[string]bool{}
	has := strings.Contains
	if regexp.MustCompile(`gnu (affero )?general public license|gnu lesser general public license|gnu library general public license`).MatchString(t) {
		found["GPL-family"] = true
	}
	if has(t, "mozilla public license") {
		found["MPL"] = true
	}
	if regexp.MustCompile(`eclipse public license|common development and distribution license|server side public license|commons clause`).MatchString(t) {
		found["copyleft-other"] = true
	}
	if has(t, "apache license") && has(t, "version 2.0") {
		found["Apache-2.0"] = true
	}
	if has(t, "permission is hereby granted, free of charge") && has(t, "without limitation the rights to use") {
		found["MIT"] = true
	}
	if regexp.MustCompile(`permission to use, copy, modify, (and/or )?distribute this software for any purpose with or without fee`).MatchString(t) {
		if has(t, "provided that the above copyright notice and this permission notice appear in all copies") {
			found["ISC"] = true
		} else {
			found["0BSD"] = true
		}
	}
	if has(t, "redistribution and use in source and binary forms, with or without modification") {
		if regexp.MustCompile(`neither the name|endorse or promote|used to endorse`).MatchString(t) {
			found["BSD-3-Clause"] = true
		} else {
			found["BSD-2-Clause"] = true
		}
	}
	if has(t, "this is free and unencumbered software released into the public domain") {
		found["Unlicense"] = true
	}
	ids := make([]string, 0, len(found))
	for k := range found {
		ids = append(ids, k)
	}
	sort.Strings(ids)
	return ids
}

func licenceFiles(dir string, match *regexp.Regexp) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var out []string
	for _, e := range entries {
		if e.Type().IsRegular() && match.MatchString(e.Name()) && !sourceExt.MatchString(e.Name()) {
			out = append(out, filepath.Join(dir, e.Name()))
		}
	}
	return out
}

func licenceOf(dir string) (string, []string) {
	files := licenceFiles(dir, licenceName)
	ids := map[string]bool{}
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		for _, id := range identify(string(data)) {
			ids[id] = true
		}
	}
	if len(ids) == 0 {
		return "NOASSERTION", files
	}
	list := make([]string, 0, len(ids))
	for k := range ids {
		list = append(list, k)
	}
	sort.Strings(list)
	return strings.Join(list, " AND "), files
}

func allowedExpr(expr string) bool {
	for _, id := range strings.Split(expr, " AND ") {
		if !allowed[id] {
			return false
		}
	}
	return true
}

func loadVendored(src string) ([]*vendored, error) {
	data, err := os.ReadFile(filepath.Join(src, "tools", "vendored-code.json"))
	if err != nil {
		return nil, err
	}
	var doc struct {
		Components []*vendored `json:"components"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("tools/vendored-code.json: %w", err)
	}
	roots, err := moduleRoots(src)
	if err != nil {
		return nil, err
	}
	for _, v := range doc.Components {
		root := ""
		for dir := range roots {
			if (v.Path == dir || strings.HasPrefix(v.Path, dir+"/")) && len(dir) > len(root) {
				root = dir
			}
		}
		if root == "" {
			continue
		}
		v.pkg = roots[root] + strings.TrimPrefix(v.Path, root)
	}
	return doc.Components, nil
}

func moduleRoots(src string) (map[string]string, error) {
	roots := map[string]string{}
	err := filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && (d.Name() == "testdata" || d.Name() == "node_modules" || d.Name() == ".git") {
			return filepath.SkipDir
		}
		if d.Name() != "go.mod" || filepath.Dir(path) == src {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for _, line := range strings.Split(string(data), "\n") {
			if rest, ok := strings.CutPrefix(line, "module "); ok {
				rel, _ := filepath.Rel(src, filepath.Dir(path))
				roots[filepath.ToSlash(rel)] = strings.TrimSpace(rest)
			}
		}
		return nil
	})
	return roots, err
}

func linkVendored(r *release, stage, version string) error {
	for _, b := range r.Binaries {
		out, err := exec.Command("go", "tool", "nm", filepath.Join(stage, "vxc_"+version+"_"+b.Platform, b.Name)).Output()
		if err != nil {
			return fmt.Errorf("go tool nm %s/%s: %w", b.Platform, b.Name, err)
		}
		var syms []string
		for _, line := range strings.Split(string(out), "\n") {
			if f := strings.Fields(line); len(f) > 0 {
				syms = append(syms, f[len(f)-1])
			}
		}
		for _, v := range r.Vendored {
			if v.pkg == "" || slices.Contains(v.linkedBy, b.Name) {
				continue
			}
			if slices.ContainsFunc(syms, func(s string) bool {
				return strings.HasPrefix(s, v.pkg+".") || strings.HasPrefix(s, v.pkg+"/")
			}) {
				v.linkedBy = append(v.linkedBy, b.Name)
			}
		}
	}
	return nil
}

func linked(r *release) []*vendored {
	var out []*vendored
	for _, v := range r.Vendored {
		if len(v.linkedBy) > 0 {
			out = append(out, v)
		}
	}
	return out
}

func sortedModules(set map[string]*module) []*module {
	out := make([]*module, 0, len(set))
	for _, m := range set {
		out = append(out, m)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Path+"@"+out[i].Version < out[j].Path+"@"+out[j].Version })
	return out
}

func writeLicences(w *os.File, r *release, src, modcache, goroot, plat string) error {
	var b bytes.Buffer
	rule := strings.Repeat("=", 80)
	fmt.Fprintf(&b, "Third-party software in vxc %s (%s)\n\n", r.Version, plat)
	fmt.Fprintf(&b, "The binaries of this archive link the Go standard library, the modules below and the upstream code copied into\n")
	fmt.Fprintf(&b, "vxc that is listed after them. Each section reproduces the licence files as their authors ship them. NOTICE\n")
	fmt.Fprintf(&b, "reproduces the NOTICE files of the Apache-2.0 modules and says how each copied folder was changed.\n")
	section := func(title string, files []string, read func(string) ([]byte, error)) error {
		fmt.Fprintf(&b, "\n%s\n%s\n%s\n", rule, title, rule)
		for _, f := range files {
			data, err := read(f)
			if err != nil {
				return err
			}
			fmt.Fprintf(&b, "\n--- %s ---\n\n%s\n", filepath.Base(f), strings.TrimRight(string(data), "\n"))
		}
		return nil
	}
	if err := section("Go standard library "+r.Go+" (BSD-3-Clause)", []string{filepath.Join(goroot, "LICENSE")}, os.ReadFile); err != nil {
		return err
	}
	for _, m := range sortedModules(r.Modules) {
		dir := filepath.Join(modcache, escape(m.Path)+"@"+m.Version)
		files := append(slices.Clone(m.Files), licenceFiles(dir, noticeName)...)
		if err := section(m.Path+" "+m.Version+" ("+m.Licence+")", files, os.ReadFile); err != nil {
			return err
		}
	}
	for _, v := range linked(r) {
		dir := filepath.Join(src, filepath.FromSlash(v.Path))
		title := v.Path + " (copied code"
		if v.Module != nil {
			title += " of " + *v.Module
			if v.Version != nil {
				title += " " + *v.Version
			}
		}
		if v.Licence != nil {
			title += ", " + *v.Licence
		}
		if err := section(title+")", licenceFiles(dir, licenceName), os.ReadFile); err != nil {
			return err
		}
	}
	_, err := w.Write(b.Bytes())
	return err
}

func archives(dist, version string, plats []string) (map[string]string, error) {
	out := map[string]string{}
	for _, p := range plats {
		name := "vxc_" + version + "_" + p + ".tar.gz"
		sum, err := fileSum(filepath.Join(dist, name))
		if err != nil {
			return nil, err
		}
		out[p] = sum
	}
	return out, nil
}

func supplier(p string) string {
	if isFirstParty(p) {
		return "Versatile"
	}
	parts := strings.Split(p, "/")
	switch {
	case slices.Contains([]string{"github.com", "gitlab.com", "codeberg.org", "bitbucket.org"}, parts[0]) && len(parts) > 1:
		return parts[0] + "/" + parts[1]
	case strings.HasPrefix(p, "golang.org/x/"):
		return "golang.org/x"
	}
	return parts[0]
}

func purl(p, v string) string {
	return "pkg:golang/" + strings.ReplaceAll(url.PathEscape(p), "%2F", "/") + "@" + url.PathEscape(v)
}

func spdxID(s string) string {
	return "SPDXRef-" + regexp.MustCompile(`[^A-Za-z0-9.-]`).ReplaceAllString(s, "-")
}

func uuidOf(parts ...string) string {
	s := sha256.Sum256([]byte(strings.Join(parts, "\x00")))
	s[6] = s[6]&0x0f | 0x50
	s[8] = s[8]&0x3f | 0x80
	h := hex.EncodeToString(s[:16])
	return h[0:8] + "-" + h[8:12] + "-" + h[12:16] + "-" + h[16:20] + "-" + h[20:32]
}

const supplierNote = "The supplier of a third-party component is its module path namespace, not a verified legal entity."

func writeDocuments(r *release, dist string) error {
	spdx, err := spdxDocument(r)
	if err != nil {
		return err
	}
	cdx, err := cdxDocument(r)
	if err != nil {
		return err
	}
	base := filepath.Join(dist, "vxc_"+strings.TrimPrefix(r.Version, "v")+"_sbom")
	if err := os.WriteFile(base+".spdx.json", spdx, 0o644); err != nil {
		return err
	}
	return os.WriteFile(base+".cdx.json", cdx, 0o644)
}

type obj = map[string]any

func marshal(v any) ([]byte, error) {
	data, err := json.MarshalIndent(v, "", " ")
	return append(data, '\n'), err
}

func spdxLicence(expr string) string {
	if allowedExpr(expr) {
		return expr
	}
	return "NOASSERTION"
}

func strOr(p *string, def string) string {
	if p == nil {
		return def
	}
	return *p
}

func spdxDocument(r *release) ([]byte, error) {
	root := "SPDXRef-vxc"
	copyright := "Copyright (c) 2026 Versatile (versatile.sh)"
	pkgs := []obj{{
		"SPDXID": root, "name": "vxc", "versionInfo": r.Version, "supplier": "Organization: Versatile", "originator": "Organization: Versatile",
		"downloadLocation": "https://github.com/versatile-sh/vxc/releases/tag/" + r.Version, "filesAnalyzed": false,
		"licenseConcluded": "MIT", "licenseDeclared": "MIT", "copyrightText": copyright, "primaryPackagePurpose": "APPLICATION",
		"externalRefs": []obj{{"referenceCategory": "PACKAGE-MANAGER", "referenceType": "purl", "referenceLocator": "pkg:github/versatile-sh/vxc@" + r.Version}},
	}}
	rels := []obj{{"spdxElementId": "SPDXRef-DOCUMENT", "relationshipType": "DESCRIBES", "relatedSpdxElement": root}}
	ver := strings.TrimPrefix(r.Version, "v")
	for _, p := range r.Platforms {
		name := "vxc_" + ver + "_" + p + ".tar.gz"
		aid := spdxID("archive-" + p)
		pkgs = append(pkgs, obj{
			"SPDXID": aid, "name": name, "versionInfo": r.Version, "supplier": "Organization: Versatile",
			"downloadLocation": "https://github.com/versatile-sh/vxc/releases/download/" + r.Version + "/" + name, "filesAnalyzed": false,
			"checksums": []obj{{"algorithm": "SHA256", "checksumValue": r.Archives[p]}}, "licenseConcluded": "MIT", "licenseDeclared": "MIT",
			"copyrightText": copyright, "primaryPackagePurpose": "ARCHIVE",
		})
		rels = append(rels, obj{"spdxElementId": root, "relationshipType": "CONTAINS", "relatedSpdxElement": aid})
	}
	for _, b := range r.Binaries {
		bid := spdxID("bin-" + b.Platform + "-" + b.Name)
		pkgs = append(pkgs, obj{
			"SPDXID": bid, "name": b.Name, "versionInfo": r.Version, "supplier": "Organization: Versatile", "downloadLocation": "NOASSERTION",
			"filesAnalyzed": false, "checksums": []obj{{"algorithm": "SHA256", "checksumValue": b.SHA256}}, "licenseConcluded": "NOASSERTION",
			"licenseDeclared": "MIT", "copyrightText": "NOASSERTION", "primaryPackagePurpose": "APPLICATION",
			"comment": fmt.Sprintf("%s, main package %s, built with %s, -trimpath=%s, CGO_ENABLED=%s", b.Platform, b.Main, b.Go, b.Settings["-trimpath"], b.Settings["CGO_ENABLED"]),
		})
		rels = append(rels, obj{"spdxElementId": spdxID("archive-" + b.Platform), "relationshipType": "CONTAINS", "relatedSpdxElement": bid})
		for _, d := range b.Deps {
			rels = append(rels, obj{"spdxElementId": bid, "relationshipType": "STATIC_LINK", "relatedSpdxElement": spdxID("mod-" + d)})
		}
		rels = append(rels, obj{"spdxElementId": bid, "relationshipType": "STATIC_LINK", "relatedSpdxElement": "SPDXRef-stdlib"})
		for _, v := range linked(r) {
			if slices.Contains(v.linkedBy, b.Name) {
				rels = append(rels, obj{"spdxElementId": bid, "relationshipType": "STATIC_LINK", "relatedSpdxElement": spdxID("vendored-" + v.Path)})
			}
		}
	}
	for _, m := range sortedModules(r.First) {
		pkgs = append(pkgs, obj{
			"SPDXID": spdxID("mod-" + m.Path + "@" + m.Version), "name": m.Path, "versionInfo": m.Version, "supplier": "Organization: Versatile",
			"downloadLocation": "https://proxy.golang.org/" + escape(m.Path) + "/@v/" + m.Version + ".zip", "filesAnalyzed": false,
			"licenseConcluded": "MIT", "licenseDeclared": "MIT", "copyrightText": copyright, "primaryPackagePurpose": "LIBRARY",
			"externalRefs": []obj{{"referenceCategory": "PACKAGE-MANAGER", "referenceType": "purl", "referenceLocator": purl(m.Path, m.Version)}},
		})
	}
	for _, m := range sortedModules(r.Modules) {
		pkgs = append(pkgs, obj{
			"SPDXID": spdxID("mod-" + m.Path + "@" + m.Version), "name": m.Path, "versionInfo": m.Version, "supplier": "Organization: " + supplier(m.Path),
			"downloadLocation": "https://proxy.golang.org/" + escape(m.Path) + "/@v/" + m.Version + ".zip", "filesAnalyzed": false,
			"licenseConcluded": "NOASSERTION", "licenseDeclared": spdxLicence(m.Licence), "copyrightText": "NOASSERTION", "primaryPackagePurpose": "LIBRARY",
			"externalRefs": []obj{{"referenceCategory": "PACKAGE-MANAGER", "referenceType": "purl", "referenceLocator": purl(m.Path, m.Version)}},
			"comment":      "go.sum " + m.Sum + "; platforms " + strings.Join(m.Platforms, ","),
		})
	}
	for _, v := range linked(r) {
		sup := "NOASSERTION"
		if v.Module != nil {
			sup = "Organization: " + supplier(*v.Module)
		}
		pkgs = append(pkgs, obj{
			"SPDXID": spdxID("vendored-" + v.Path), "name": strOr(v.Module, v.Path), "versionInfo": strOr(v.Version, "NOASSERTION"), "supplier": sup,
			"downloadLocation": "NOASSERTION", "filesAnalyzed": false, "licenseConcluded": "NOASSERTION",
			"licenseDeclared": spdxLicence(strOr(v.Licence, "NOASSERTION")), "copyrightText": "NOASSERTION", "primaryPackagePurpose": "SOURCE",
			"comment": "upstream code copied into " + v.Path + ", linked into " + strings.Join(v.linkedBy, ", ") + " (tools/vendored-code.json)",
		})
	}
	pkgs = append(pkgs, obj{
		"SPDXID": "SPDXRef-stdlib", "name": "stdlib", "versionInfo": r.Go, "supplier": "Organization: golang.org", "downloadLocation": "https://go.dev/dl/",
		"filesAnalyzed": false, "licenseConcluded": "NOASSERTION", "licenseDeclared": "BSD-3-Clause", "copyrightText": "Copyright 2009 The Go Authors",
		"primaryPackagePurpose": "LIBRARY",
		"externalRefs":          []obj{{"referenceCategory": "PACKAGE-MANAGER", "referenceType": "purl", "referenceLocator": "pkg:golang/stdlib@" + r.Go}},
	})
	doc := obj{
		"spdxVersion": "SPDX-2.3", "dataLicense": "CC0-1.0", "SPDXID": "SPDXRef-DOCUMENT", "name": "vxc-" + r.Version,
		"documentNamespace": "https://github.com/versatile-sh/vxc/releases/" + r.Version + "/spdx/" + uuidOf("spdx", r.Version, r.Archives[r.Platforms[0]]),
		"creationInfo": obj{
			"created": r.Created, "creators": []string{"Organization: Versatile", "Tool: vxc tools/release/sbom"},
			"comment": "Modules come from the build info of each released binary; copied upstream code from tools/vendored-code.json, counted when a binary's symbol table holds one of its packages. " + supplierNote,
		},
		"documentDescribes": []string{root}, "packages": pkgs, "relationships": rels,
	}
	return marshal(doc)
}

func cdxLicences(expr string) []obj {
	if expr == "" || expr == "NOASSERTION" {
		return []obj{}
	}
	if !allowedExpr(expr) {
		return []obj{{"license": obj{"name": expr}}}
	}
	if !strings.Contains(expr, " AND ") {
		return []obj{{"license": obj{"id": expr}}}
	}
	return []obj{{"expression": expr}}
}

func cdxDocument(r *release) ([]byte, error) {
	ver := strings.TrimPrefix(r.Version, "v")
	var comps []obj
	deps := map[string][]string{}
	for _, p := range r.Platforms {
		ref := "archive:" + p
		comps = append(comps, obj{"type": "file", "bom-ref": ref, "name": "vxc_" + ver + "_" + p + ".tar.gz", "version": r.Version,
			"supplier": obj{"name": "Versatile"}, "hashes": []obj{{"alg": "SHA-256", "content": r.Archives[p]}}})
		deps["vxc"] = append(deps["vxc"], ref)
	}
	for _, b := range r.Binaries {
		ref := "bin:" + b.Platform + ":" + b.Name
		comps = append(comps, obj{"type": "application", "bom-ref": ref, "name": b.Name, "version": r.Version, "supplier": obj{"name": "Versatile"},
			"licenses": []obj{{"license": obj{"id": "MIT"}}}, "hashes": []obj{{"alg": "SHA-256", "content": b.SHA256}},
			"properties": []obj{{"name": "platform", "value": b.Platform}, {"name": "go:toolchain", "value": b.Go}, {"name": "go:main", "value": b.Main},
				{"name": "go:build:-trimpath", "value": b.Settings["-trimpath"]}, {"name": "go:build:CGO_ENABLED", "value": b.Settings["CGO_ENABLED"]}}})
		deps["archive:"+b.Platform] = append(deps["archive:"+b.Platform], ref)
		for _, d := range b.Deps {
			p, v, _ := strings.Cut(d, "@")
			deps[ref] = append(deps[ref], purl(p, v))
		}
		deps[ref] = append(deps[ref], "pkg:golang/stdlib@"+r.Go)
		for _, v := range linked(r) {
			if slices.Contains(v.linkedBy, b.Name) {
				deps[ref] = append(deps[ref], "vendored:"+v.Path)
			}
		}
	}
	for _, m := range sortedModules(r.First) {
		comps = append(comps, obj{"type": "library", "bom-ref": purl(m.Path, m.Version), "name": m.Path, "version": m.Version, "purl": purl(m.Path, m.Version),
			"supplier": obj{"name": "Versatile"}, "licenses": []obj{{"license": obj{"id": "MIT"}}}})
	}
	for _, m := range sortedModules(r.Modules) {
		comps = append(comps, obj{"type": "library", "bom-ref": purl(m.Path, m.Version), "name": m.Path, "version": m.Version, "purl": purl(m.Path, m.Version),
			"scope": "required", "supplier": obj{"name": supplier(m.Path)}, "licenses": cdxLicences(m.Licence),
			"properties": []obj{{"name": "go:sum", "value": m.Sum}, {"name": "platforms", "value": strings.Join(m.Platforms, ",")}}})
	}
	for _, v := range linked(r) {
		sup := "NOASSERTION"
		if v.Module != nil {
			sup = supplier(*v.Module)
		}
		comps = append(comps, obj{"type": "library", "bom-ref": "vendored:" + v.Path, "name": strOr(v.Module, v.Path), "version": strOr(v.Version, "NOASSERTION"),
			"scope": "required", "supplier": obj{"name": sup}, "licenses": cdxLicences(strOr(v.Licence, "")),
			"pedigree":   obj{"notes": "upstream code copied into " + v.Path + " (tools/vendored-code.json)"},
			"properties": []obj{{"name": "vxc:path", "value": v.Path}, {"name": "vxc:linked-by", "value": strings.Join(v.linkedBy, ",")}}})
	}
	comps = append(comps, obj{"type": "library", "bom-ref": "pkg:golang/stdlib@" + r.Go, "name": "stdlib", "version": r.Go, "purl": "pkg:golang/stdlib@" + r.Go,
		"scope": "required", "supplier": obj{"name": "golang.org"}, "licenses": []obj{{"license": obj{"id": "BSD-3-Clause"}}}})
	keys := make([]string, 0, len(deps))
	for k := range deps {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var depList []obj
	for _, k := range keys {
		depList = append(depList, obj{"ref": k, "dependsOn": deps[k]})
	}
	doc := obj{
		"$schema": "http://cyclonedx.org/schema/bom-1.6.schema.json", "bomFormat": "CycloneDX", "specVersion": "1.6",
		"serialNumber": "urn:uuid:" + uuidOf("cdx", r.Version, r.Archives[r.Platforms[0]]), "version": 1,
		"metadata": obj{
			"timestamp": r.Created, "lifecycles": []obj{{"phase": "build"}},
			"tools":   obj{"components": []obj{{"type": "application", "name": "vxc tools/release/sbom", "version": r.Version}}},
			"authors": []obj{{"name": "Versatile"}}, "supplier": obj{"name": "Versatile", "url": []string{"https://versatile.sh"}},
			"component": obj{"type": "application", "bom-ref": "vxc", "name": "vxc", "version": r.Version, "supplier": obj{"name": "Versatile"},
				"licenses": []obj{{"license": obj{"id": "MIT"}}}, "purl": "pkg:github/versatile-sh/vxc@" + r.Version},
			"properties": []obj{{"name": "vxc:supplier-derivation", "value": supplierNote}},
		},
		"components": comps, "dependencies": depList,
	}
	return marshal(doc)
}
