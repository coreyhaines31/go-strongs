// Package strongs looks up entries in James Strong's public-domain Hebrew and Greek
// dictionaries (1890) by Strong's number, such as H430 or G26, and finds entries whose
// transliteration or Greek lemma starts with a prefix.
//
// It works with Strong's numbers and dictionary entries only. It contains no Bible verse
// text and makes no network calls.
package strongs

import (
	"fmt"
	"strconv"
	"strings"
)

// Language is one of Strong's two dictionaries. The zero value, AnyLanguage, means no
// particular dictionary: a bare number then has no language, and a search covers both.
type Language int

const (
	AnyLanguage Language = iota
	Hebrew
	Greek
)

// Prefix returns the letter Strong's numbers carry for the language: "H" or "G".
func (l Language) Prefix() string {
	switch l {
	case Hebrew:
		return "H"
	case Greek:
		return "G"
	}
	return ""
}

// Name returns the language's name in lower case, as used in JSON output: "hebrew" or "greek".
func (l Language) Name() string {
	switch l {
	case Hebrew:
		return "hebrew"
	case Greek:
		return "greek"
	}
	return ""
}

// String returns the language's name, or "any" for AnyLanguage.
func (l Language) String() string {
	if l == AnyLanguage {
		return "any"
	}
	return l.Name()
}

// ID is a normalized Strong's number, such as Hebrew 430 or Greek 26.
type ID struct {
	Language Language
	Number   int
}

// asciiSpace is the whitespace ParseWith trims: space, tab, line feed, form feed, carriage return.
const asciiSpace = " \t\n\f\r"

// maxDigits: the longest Strong's number has five significant digits (SWORD pads to 08674).
const maxDigits = 5

// Problem says why some text is not a Strong's number.
type Problem int

const (
	// ProblemEmpty: the text was empty or only spaces.
	ProblemEmpty Problem = iota + 1
	// ProblemNoLanguage: the text was a bare number and no default language was given.
	ProblemNoLanguage
	// ProblemNotANumber: the text held something other than an H/G prefix and digits.
	ProblemNotANumber
	// ProblemZero: the number was zero; Strong's numbering starts at 1.
	ProblemZero
	// ProblemTooLong: the number had more than five significant digits.
	ProblemTooLong
	// ProblemLanguageConflict: the prefix named one language and the caller asked for the other.
	ProblemLanguageConflict
)

// InvalidNumberError reports that Input is not a Strong's number, for the reason in Problem.
type InvalidNumberError struct {
	Input   string
	Problem Problem
}

// Error returns a sentence that quotes the input and explains the problem.
func (e *InvalidNumberError) Error() string {
	var what string
	switch e.Problem {
	case ProblemEmpty:
		what = "is empty"
	case ProblemNoLanguage:
		what = "has no H or G prefix; pass --hebrew or --greek"
	case ProblemNotANumber:
		what = "is not a Strong's number like H430 or G26"
	case ProblemZero:
		what = "is zero; Strong's numbers start at 1"
	case ProblemTooLong:
		what = "has more than five digits"
	case ProblemLanguageConflict:
		what = "has a prefix that disagrees with the language asked for"
	default:
		what = "is invalid"
	}
	return `"` + e.Input + `" ` + what
}

// Parse parses a Strong's number with its language prefix: H430, h0430, G26, g0026.
// It fails with an *InvalidNumberError.
func Parse(text string) (ID, error) {
	return ParseWith(text, AnyLanguage)
}

// ParseWith parses a Strong's number, using language when the text is a bare number such
// as 430. Pass AnyLanguage to require a prefix.
//
// The prefix is case-insensitive, leading zeros are ignored and surrounding ASCII
// whitespace is trimmed. When language is given and the text also has a prefix, both must
// agree. It fails with an *InvalidNumberError.
func ParseWith(text string, language Language) (ID, error) {
	invalid := func(p Problem) (ID, error) {
		return ID{}, &InvalidNumberError{Input: text, Problem: p}
	}
	s := strings.Trim(text, asciiSpace)
	if s == "" {
		return invalid(ProblemEmpty)
	}
	var prefixed Language
	switch s[0] {
	case 'H', 'h':
		prefixed = Hebrew
	case 'G', 'g':
		prefixed = Greek
	}
	digits := s
	chosen := language
	if prefixed != AnyLanguage {
		if language != AnyLanguage && language != prefixed {
			return invalid(ProblemLanguageConflict)
		}
		chosen = prefixed
		digits = s[1:]
	} else if language == AnyLanguage {
		if allDigits(s) {
			return invalid(ProblemNoLanguage)
		}
		return invalid(ProblemNotANumber)
	}
	if digits == "" || !allDigits(digits) {
		return invalid(ProblemNotANumber)
	}
	digits = strings.TrimLeft(digits, "0")
	if len(digits) > maxDigits {
		return invalid(ProblemTooLong)
	}
	if digits == "" {
		return invalid(ProblemZero)
	}
	n, _ := strconv.Atoi(digits) // at most five ASCII digits, so this cannot fail
	return ID{Language: chosen, Number: n}, nil
}

// String returns the canonical form: H430, G26.
func (id ID) String() string {
	return id.Language.Prefix() + strconv.Itoa(id.Number)
}

// Padded returns the zero-padded form many Bible tools use: H0430, G0026.
func (id ID) Padded() string {
	return fmt.Sprintf("%s%04d", id.Language.Prefix(), id.Number)
}

func allDigits(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}
