package textformat

import (
	"cmp"
	"fmt"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// QuoteToken add quotes around source code. By default, QuoteToken uses single
// quotes for source code, backticks if the source contains single quotes, or
// double quotes if it contains both or non-printable characters.
func Quote(s string) string {
	var hasSingleQuote, hasBacktick, hasCtrl bool
	for _, r := range s {
		switch {
		case r == '\'':
			hasSingleQuote = true
		case r == '`':
			hasBacktick = true
		case !unicode.IsPrint(r):
			hasCtrl = true
		}
	}
	switch {
	case hasCtrl:
		// TODO: Custom escaping
		return fmt.Sprintf("%q", s)
	case !hasSingleQuote:
		return "'" + s + "'"
	case !hasBacktick:
		return "`" + s + "`"
	default:
		return `"` + s + `"`
	}
}

// A adds "a" or "an" before the word, following English conventions.
func A(w string) string {
	switch w[0] {
	case 'a', 'e', 'i', 'o', 'u':
		return "an " + w
	}
	return "a " + w
}

// Count returns the given count, followed by the pluralized version
// of the given word when needed. If n == 0, "no" is used in place of the number.
func Count(n int, word string) string {
	switch n {
	case 0:
		return "no " + word + "s"
	case 1:
		return "1 " + word
	default:
		return fmt.Sprintf("%d %ss", n, word)
	}
}

// This returns "this" if n is 1, or "these" otherwise.
func This(n int) string {
	if n == 1 {
		return "this"
	}
	return "these"
}

// ThisUpper is [This], but capitalizes "This" or "These".
func ThisUpper(n int) string {
	if n == 1 {
		return "This"
	}
	return "These"
}

// ThisWord returns "this" or "these" before the word and pluralizing the word,
// to follow English conventions for the given count.
func ThisWord(n int, word string) string {
	if n == 1 {
		return "this " + word
	}
	return "these " + word + "s"
}

// ThisWordUpper is [ThisWord], but capitalizes "This" or "These".
func ThisWordUpper(n int, word string) string {
	if n == 1 {
		return "This " + word
	}
	return "These " + word + "s"
}

func Capitalize(word string) string {
	firstLetter, n := utf8.DecodeRuneInString(word)
	return string(unicode.ToUpper(firstLetter)) + word[n:]
}

// If zero is empty, one is used.
// If "%d" is present in any string, the first occurrence is substituted for n.
func CountCustom(n int, zero, one, more string) (s string) {
	// Replace %d if present. We're using this instead of fmt.Sprintf
	// because if I can recall, it will error if we pass `n` with no
	// format specifiers (extra).
	defer func() {
		s = strings.Replace(s, "%d", strconv.Itoa(n), 1)
	}()
	switch n {
	case 0:
		return cmp.Or(zero, more)
	case 1:
		return one
	default:
		return more
	}
}
