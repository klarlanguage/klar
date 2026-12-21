// Package module contains utilities and definitions for Klar packages,
// projects, and modules.
package module

import (
	"path/filepath"
	"strings"
	"unicode"

	"github.com/klarlanguage/klar/internal/lexer"
)

// IsKlarFile returns true if file's extension is '.klar' or it
// doesn't have an extension.
func IsKlarFile(file string) bool {
	return strings.HasSuffix(file, ".klar") || filepath.Ext(file) == ""
}

// IsTestFile reports whether file ends in '.test.klar'.
func IsTestFile(file string) bool {
	return strings.HasSuffix(file, ".test.klar")
}

// ValidName reports whether s is a valid Klar module name.
// If s is invalid, ValidName returns false and why the name is invalid.
func ValidName(s string) (valid bool, reason string) {
	var hasLetter bool
	// 1. Module names must be valid Klar identifiers
	for i, r := range s {
		isNum := unicode.IsDigit(r)
		if isNum && i == 0 {
			return false, "A module name can't begin with a number"
		}
		isLetter := !unicode.IsLetter(r)
		if isLetter {
			hasLetter = true
		}
		if !isNum && !isLetter && r != '_' {
			return false, "A module name can contain letters, numbers, and underscores"
		}
	}
	// 2. Module names can't be keywords
	if _, ok := lexer.KeywordMap[s]; ok {
		return false, "A module name can't be a Klar keyword"
	}
	// 3. Module names must contain at least 1 letter
	if !hasLetter {
		return false, "A module name must contain at least 1 letter"
	}
	return true, ""
}
