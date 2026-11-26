package unqueryvet

import (
	"go/ast"
	"path/filepath"
	"regexp"
	"strings"
)

type filterContext struct {
	ignoredFuncPatterns []*regexp.Regexp
	ignoredFilePatterns []string
	allowedPatterns     []*regexp.Regexp
}

func newFilterContext(cfg *unqueryvetSettings) (*filterContext, error) {
	fc := &filterContext{
		ignoredFilePatterns: cfg.ignoredFiles,
	}

	for _, pattern := range cfg.ignoredFunctions {
		re, err := regexp.Compile(pattern)
		if err != nil {
			return nil, err
		}
		fc.ignoredFuncPatterns = append(fc.ignoredFuncPatterns, re)
	}

	for _, pattern := range cfg.allowedPatterns {
		re, err := regexp.Compile(pattern)
		if err != nil {
			return nil, err
		}
		fc.allowedPatterns = append(fc.allowedPatterns, re)
	}

	return fc, nil
}

func (fc *filterContext) isIgnoredFunction(call *ast.CallExpr) bool {
	if len(fc.ignoredFuncPatterns) == 0 {
		return false
	}

	funcName := extractFunctionName(call)
	if funcName == "" {
		return false
	}

	for _, pattern := range fc.ignoredFuncPatterns {
		if pattern.MatchString(funcName) {
			return true
		}
	}

	return false
}

func (fc *filterContext) isIgnoredFile(filePath string) bool {
	if len(fc.ignoredFilePatterns) == 0 {
		return false
	}

	normalizedPath := filepath.ToSlash(filePath)
	baseName := filepath.Base(filePath)

	for _, pattern := range fc.ignoredFilePatterns {

		if matched, _ := filepath.Match(pattern, normalizedPath); matched {
			return true
		}

		if matched, _ := filepath.Match(pattern, baseName); matched {
			return true
		}

		if strings.Contains(pattern, "**") {
			if matchDoubleStarPattern(pattern, normalizedPath) {
				return true
			}
		}
	}

	return false
}

func (fc *filterContext) isAllowedPattern(query string) bool {
	for _, pattern := range fc.allowedPatterns {
		if pattern.MatchString(query) {
			return true
		}
	}
	return false
}

func extractFunctionName(call *ast.CallExpr) string {
	switch fun := call.Fun.(type) {
	case *ast.SelectorExpr:

		switch x := fun.X.(type) {
		case *ast.Ident:

			return x.Name + "." + fun.Sel.Name
		case *ast.SelectorExpr:

			if ident, ok := x.X.(*ast.Ident); ok {
				return ident.Name + "." + x.Sel.Name + "." + fun.Sel.Name
			}
		case *ast.CallExpr:

			return fun.Sel.Name
		}
		return fun.Sel.Name
	case *ast.Ident:

		return fun.Name
	}
	return ""
}

func matchDoubleStarPattern(pattern, path string) bool {

	parts := strings.Split(pattern, "**")
	if len(parts) != 2 {
		return false
	}

	prefix := strings.TrimSuffix(parts[0], "/")
	suffix := strings.TrimPrefix(parts[1], "/")

	if prefix != "" && !strings.HasPrefix(path, prefix) {
		return false
	}

	if suffix != "" {

		remainingPath := strings.TrimPrefix(path, prefix)
		remainingPath = strings.TrimPrefix(remainingPath, "/")

		if matched, _ := filepath.Match(suffix, filepath.Base(path)); matched {
			return true
		}
		if strings.HasSuffix(remainingPath, suffix) {
			return true
		}
	} else {

		return strings.HasPrefix(path, prefix)
	}

	return false
}
