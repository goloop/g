package g

import (
	"strings"
	"unicode/utf8"
)

const (
	// Numbers is a string of all numbers.
	Numbers = "1234567890"

	// Letters is a string of all ASCII letters.
	Letters = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"

	// Symbols is a string of all special ASCII symbols.
	Symbols = ".,:;!?/\\|`~@#$%^&*()_+-=<>"

	// Quotes is a string of all quotes.
	Quotes = "'\"`"

	// Brackets is a string of all breakers.
	Brackets = "()[]<>{}"

	// Whitespaces is a set of characters that are used as whitespaces.
	Whitespaces = " \t\b"

	// Breakers is a set of characters that are used as breakers.
	Breakers = "\n\r\v\f"

	// Hidden contains part of Whitespaces group and all Breakers.
	Hidden = "\t\b\n\r\v\f"
)

// charSet is the set of characters named by a list of patterns. ASCII
// characters, which is what patterns nearly always hold, are kept as a bit
// each; anything wider is looked up in the patterns themselves.
type charSet struct {
	ascii    [2]uint64
	wide     bool
	patterns []string
}

func newCharSet(patterns []string) charSet {
	cs := charSet{patterns: patterns}
	for _, p := range patterns {
		for i := 0; i < len(p); i++ {
			if c := p[i]; c < utf8.RuneSelf {
				cs.ascii[c>>6] |= 1 << (c & 63)
			} else {
				cs.wide = true
			}
		}
	}
	return cs
}

// has reports whether r is in the set.
func (cs *charSet) has(r rune) bool {
	if r < utf8.RuneSelf {
		return cs.ascii[r>>6]&(1<<(r&63)) != 0
	}
	if cs.wide {
		for _, p := range cs.patterns {
			if strings.ContainsRune(p, r) {
				return true
			}
		}
	}
	return false
}

// The filterOrPreserveChars is a helper function that filters or preserves
// characters in a string based on a set of provided patterns. It takes in
// a string `s`, a boolean `i` that determines whether to filter or preserve
// characters, a default set of patterns `d`, and optional patterns `p`.
// If `i` is true, it preserves only the characters in the patterns;
// if `i` is false, it filters out the characters in the patterns.
// By default, if no optional patterns are provided, it uses the default
// set `d`.
//
// A string in which nothing has to change is returned as it is, without a
// copy. Invalid UTF-8 that is kept is written out as the replacement
// character, as the standard strings functions do.
//
// This function is not exported and is used internally by the Weed and
// Preserve functions to reduce code duplication and improve maintenance.
func filterOrPreserveChars(s string, i bool, d []string, p ...string) string {
	if len(p) == 0 {
		p = d
	}
	cs := newCharSet(p)

	// Find the first character that does not stay exactly as it is.
	n := 0
	for n < len(s) {
		r, size := rune(s[n]), 1
		if r >= utf8.RuneSelf {
			r, size = utf8.DecodeRuneInString(s[n:])
			if r == utf8.RuneError && size == 1 {
				break
			}
		}
		if cs.has(r) != i {
			break
		}
		n += size
	}
	if n == len(s) {
		return s
	}

	var sb strings.Builder
	sb.Grow(len(s))
	sb.WriteString(s[:n])
	for _, r := range s[n:] {
		if cs.has(r) == i {
			sb.WriteRune(r)
		}
	}

	return sb.String()
}

// Weed removes characters by the patterns from the whole string.
//
// It is a utility function that helps you to 'clean up' your strings,
// removing any unwanted characters (weeds). It's allegory, just as a
// gardener would go through a field removing any unwanted plants,
// this function iterates over the string and plucks out any characters
// specified as patterns.
//
// By default, if no patterns are specified, it removes the most common
// breakers characters (e.g. newline, tab etc.). However, you can specify
// your own patterns to fit your needs. The function uses an efficient
// mapping approach to achieve this, making it effective for clearing
// large strings.
//
// Example usage:
//
//	g.Weed("Hello\t World")                  // Output: "Hello World"
//	g.Weed(" i@ goloop.one", g.Whitespaces)  // Output: "i@goloop.one"
//	g.Weed("+380 (96) 123 4567", " +()")     // Output: "380961234567"
func Weed(s string, patterns ...string) string {
	return filterOrPreserveChars(
		s,
		false,
		[]string{Hidden},
		patterns...,
	)
}

// Trim removes all leading and trailing occurrences of specified characters
// from the string. If no characters are provided, it removes leading and
// trailing whitespace.
//
// It can be used to tidy up user input or to normalize strings for
// consistent processing.
//
// The function utilizes the TrimFunc function from the standard strings
// package, which makes it efficient for clearing large strings.
//
// Example usage:
//
//	g.Trim(" Hello\t World\r\n")              // Output: "Hello\t World"
//	g.Trim("    Go Loop   ")                  // Output: "Go Loop"
//	g.Trim(" i@ goloop.one ", g.Whitespaces)  // Output: "i@ goloop.one"
func Trim(s string, patterns ...string) string {
	if len(patterns) == 0 {
		patterns = []string{Whitespaces, Breakers}
	}

	// Characters to be deleted.
	cs := newCharSet(patterns)
	return strings.TrimFunc(s, cs.has)
}

// Preserve keeps only characters specified by the patterns in the string.
//
// It is a utility function that helps you to 'preserve' only the characters
// you want in your strings. Just as an archaeologist would go through a site
// preserving important artefacts, this function iterates over the string and
// keeps only the characters specified as patterns.
//
// By default, if no patterns are specified, it keeps only alphanumeric
// characters (i.e., letters, numbers and space). However, you can specify
// your own patterns to fit your needs. The function uses an efficient
// mapping approach to achieve this, making it effective for processing
// large strings.
//
// Example usage:
//
//	g.Preserve("Hello, World!")                 // Output: "Hello World"
//	g.Preserve("+380 (96) 123 4567", g.Numbers) // Output: "380961234567"
func Preserve(s string, patterns ...string) string {
	return filterOrPreserveChars(
		s,
		true,
		[]string{Letters, Numbers, " "},
		patterns...,
	)
}
