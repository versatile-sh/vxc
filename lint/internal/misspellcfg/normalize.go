// Package misspellcfg normalizes settings shared by the two misspell engines.
package misspellcfg

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

// Region selects the optional regional dictionary.
type Region uint8

const (
	// Neutral keeps the general spelling dictionary.
	Neutral Region = iota
	// American uses US spellings.
	American
	// British uses UK spellings.
	British
	unsupported
)

var localeRegions = map[string]Region{
	"GB": British,
	"UK": British,
	"US": American,
	"AU": unsupported,
	"CA": unsupported,
	"NZ": unsupported,
}

// Normalize selects a region and validates and lowercases custom replacement pairs.
func Normalize(s typedapi.MisspellSettings) (Region, []string, error) {
	region := localeRegions[strings.ToUpper(s.Locale)]
	if region == unsupported {
		return Neutral, nil, fmt.Errorf("unknown locale: %q", s.Locale)
	}
	words := make([]string, 0, 2*len(s.ExtraWords))
	for _, entry := range s.ExtraWords {
		if err := checkPair(entry); err != nil {
			return Neutral, nil, err
		}
		words = append(words, strings.ToLower(entry.Typo), strings.ToLower(entry.Correction))
	}
	return region, words, nil
}

func checkPair(entry typedapi.MisspellWord) error {
	if entry.Typo == "" || entry.Correction == "" {
		return fmt.Errorf("process extra words: typo (%q) and correction (%q) fields should not be empty", entry.Typo, entry.Correction)
	}
	if strings.TrimFunc(entry.Typo, unicode.IsLetter) != "" {
		return wordError(entry.Typo, "typo")
	}
	if strings.TrimFunc(entry.Correction, unicode.IsLetter) != "" {
		return wordError(entry.Correction, "correction")
	}
	return nil
}

func wordError(word, field string) error {
	return fmt.Errorf("process extra words: the word %q in the '%s' field should only contain letters", word, field)
}
