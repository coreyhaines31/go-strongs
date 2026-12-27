package strongs

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Entry is one entry of Strong's dictionary, in Strong's own wording.
type Entry struct {
	ID ID
	// Lemma is the word in its original script. Greek only: the public-domain Hebrew
	// source has none.
	Lemma           string
	Transliteration string
	Pronunciation   string
	// Variants holds other forms Strong lists in the heading, such as
	// "or ἀπώθομαι ap-o'-thom-ahee".
	Variants   string
	Derivation string
	Definition string
	// Usage is Strong's list after ":--" of how the King James Version renders the word.
	Usage string
	// Refs are other Strong's numbers this entry points to.
	Refs []ID
}

const unusedDefinition = "Not Used"

// IsUnused reports whether Strong left this number unused (G2717, G3203 to G3302).
func (e Entry) IsUnused() bool {
	return e.Definition == unusedDefinition && e.Transliteration == ""
}

// Status is the outcome of a lookup.
type Status int

const (
	// Found: the dictionary has this entry.
	Found Status = iota
	// Unused: Strong's numbering skips this number on purpose.
	Unused
	// Missing: the number is past the end of the dictionary, such as H9000.
	Missing
)

// DataError reports that a data file is not in the format tools/convert.py writes.
type DataError struct {
	File   string
	Line   int
	Reason string
}

// Error returns "file:line: reason".
func (e *DataError) Error() string {
	return fmt.Sprintf("%s:%d: %s", e.File, e.Line, e.Reason)
}

// ErrNotUTF8 is wrapped by the error Load returns when a data file is not valid UTF-8.
var ErrNotUTF8 = errors.New("a data file is not valid UTF-8")

// Header is the header row both TSV files start with.
const Header = "number\tlemma\ttransliteration\tpronunciation\tvariants\tderivation\tdefinition\tusage\trefs"

// The file names inside a data directory.
const (
	HebrewFile = "hebrew.tsv"
	GreekFile  = "greek.tsv"
)

// Dictionary holds both of Strong's dictionaries, each indexed by number. It is safe for
// concurrent use.
type Dictionary struct {
	hebrew, greek table
}

type table struct {
	entries []Entry
	// keys holds the folded transliteration and lemma of each entry, for Search.
	keys [][2]string
}

// Load reads hebrew.tsv and greek.tsv from dir, such as this repository's data directory.
//
// It fails with an *fs.PathError when a file cannot be read, an error wrapping ErrNotUTF8
// when a file is not UTF-8, or a *DataError when a file is malformed.
func Load(dir string) (*Dictionary, error) {
	var text [2]string
	for i, name := range []string{HebrewFile, GreekFile} {
		path := filepath.Join(dir, name)
		b, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		if !utf8.Valid(b) {
			return nil, fmt.Errorf("%s: %w", path, ErrNotUTF8)
		}
		text[i] = string(b)
	}
	return ParseDictionary(text[0], text[1])
}

// ParseDictionary builds a dictionary from the text of the two TSV files, with no file
// access. It fails with a *DataError.
func ParseDictionary(hebrewTSV, greekTSV string) (*Dictionary, error) {
	h, err := parseTable(hebrewTSV, Hebrew, HebrewFile)
	if err != nil {
		return nil, err
	}
	g, err := parseTable(greekTSV, Greek, GreekFile)
	if err != nil {
		return nil, err
	}
	return &Dictionary{hebrew: h, greek: g}, nil
}

// Count returns how many entries the dictionary has for language, counting unused numbers.
func (d *Dictionary) Count(language Language) int {
	return len(d.table(language).entries)
}

// Lookup looks up a parsed Strong's number. The entry is set only when the status is Found.
func (d *Dictionary) Lookup(id ID) (Entry, Status) {
	entries := d.table(id.Language).entries
	if id.Number < 1 || id.Number > len(entries) {
		return Entry{}, Missing
	}
	e := entries[id.Number-1]
	if e.IsUnused() {
		return Entry{}, Unused
	}
	return e.clone(), Found
}

// LookupString parses text as a Strong's number (see ParseWith) and looks it up. It
// returns the parsed number with the result, and fails with an *InvalidNumberError.
func (d *Dictionary) LookupString(text string, language Language) (ID, Entry, Status, error) {
	id, err := ParseWith(text, language)
	if err != nil {
		return ID{}, Entry{}, Missing, err
	}
	e, s := d.Lookup(id)
	return id, e, s, nil
}

// Search returns entries whose transliteration or lemma starts with prefix, in number
// order (Hebrew before Greek), at most limit of them.
//
// Matching ignores case, the accents on transliterated letters ("agape" finds "agápē") and
// the apostrophes and backquotes Strong uses for aleph and ayin ("elohiym" finds
// "'elohiym"). Greek lemmas match by case only, so "ἀγάπ" finds "ἀγάπη" but "αγαπ" does
// not. A language other than AnyLanguage limits the search to one dictionary. An empty
// prefix matches nothing.
func (d *Dictionary) Search(prefix string, language Language, limit int) []Entry {
	var found []Entry
	key := fold(prefix)
	if key == "" {
		return found
	}
	for _, l := range []Language{Hebrew, Greek} {
		if language != AnyLanguage && language != l {
			continue
		}
		t := d.table(l)
		for i, k := range t.keys {
			if len(found) >= limit {
				return found
			}
			if strings.HasPrefix(k[0], key) || strings.HasPrefix(k[1], key) {
				found = append(found, t.entries[i].clone())
			}
		}
	}
	return found
}

func (d *Dictionary) table(language Language) *table {
	switch language {
	case Hebrew:
		return &d.hebrew
	case Greek:
		return &d.greek
	}
	return &table{}
}

func (e Entry) clone() Entry {
	e.Refs = slices.Clone(e.Refs)
	return e
}

func parseTable(text string, language Language, file string) (table, error) {
	bad := func(line int, format string, args ...any) (table, error) {
		return table{}, &DataError{File: file, Line: line, Reason: fmt.Sprintf(format, args...)}
	}
	ls := lines(text)
	if len(ls) == 0 || ls[0] != Header {
		return bad(1, "missing or unexpected header row")
	}
	t := table{entries: make([]Entry, 0, len(ls)-1), keys: make([][2]string, 0, len(ls)-1)}
	for i := 1; i < len(ls); i++ {
		lineNo := i + 1
		f := strings.Split(ls[i], "\t")
		if len(f) != 9 {
			return bad(lineNo, "expected 9 tab-separated columns, found %d", len(f))
		}
		id, err := Parse(f[0])
		if err != nil {
			return bad(lineNo, `bad number "%s"`, f[0])
		}
		if id.Language != language || id.Number != i {
			return bad(lineNo, "expected %s%d, found %s", language.Prefix(), i, f[0])
		}
		var refs []ID
		if f[8] != "" {
			for _, r := range strings.Split(f[8], ",") {
				ref, err := Parse(r)
				if err != nil {
					return bad(lineNo, `bad reference "%s"`, r)
				}
				refs = append(refs, ref)
			}
		}
		t.entries = append(t.entries, Entry{
			ID:              id,
			Lemma:           f[1],
			Transliteration: f[2],
			Pronunciation:   f[3],
			Variants:        f[4],
			Derivation:      f[5],
			Definition:      f[6],
			Usage:           f[7],
			Refs:            refs,
		})
		t.keys = append(t.keys, [2]string{fold(f[2]), fold(f[1])})
	}
	return t, nil
}

// lines splits text at each "\n", drops one "\r" before a line's end, and yields no empty
// line after a final "\n".
func lines(text string) []string {
	if text == "" {
		return nil
	}
	ls := strings.Split(strings.TrimSuffix(text, "\n"), "\n")
	for i, l := range ls {
		ls[i] = strings.TrimSuffix(l, "\r")
	}
	return ls
}

// fold returns s in lower case (simple case folding), with accents dropped from the Latin
// letters Strong's transliterations use, and without apostrophes or backquotes.
func fold(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		r = foldLatin(r)
		if r == 0 {
			continue
		}
		b.WriteRune(foldCase(r))
	}
	return b.String()
}

// foldCase maps r to its simple case folding: the lower case of its upper case, so that
// "Σ", "σ" and final "ς" all fold to "σ".
func foldCase(r rune) rune {
	if r < utf8.RuneSelf {
		if 'A' <= r && r <= 'Z' {
			return r + 'a' - 'A'
		}
		return r
	}
	return unicode.ToLower(unicode.ToUpper(r))
}

// foldLatin returns the unaccented letter for an accented Latin letter, 0 for a character
// search ignores, or r itself.
func foldLatin(r rune) rune {
	switch r {
	case 0x27, 0x60, 0x2019:
		return 0
	case 0xC0, 0xC1, 0xC2, 0xC3, 0xC4, 0xC5, 0xE0, 0xE1, 0xE2, 0xE3, 0xE4, 0xE5, 0x100, 0x101:
		return 'a'
	case 0xC8, 0xC9, 0xCA, 0xCB, 0xE8, 0xE9, 0xEA, 0xEB, 0x112, 0x113, 0x1E14, 0x1E15, 0x1E16, 0x1E17:
		return 'e'
	case 0xCC, 0xCD, 0xCE, 0xCF, 0xEC, 0xED, 0xEE, 0xEF, 0x12A, 0x12B, 0x1E2E, 0x1E2F:
		return 'i'
	case 0xD2, 0xD3, 0xD4, 0xD5, 0xD6, 0xF2, 0xF3, 0xF4, 0xF5, 0xF6, 0x14C, 0x14D, 0x1E50, 0x1E51, 0x1E52, 0x1E53:
		return 'o'
	case 0xD9, 0xDA, 0xDB, 0xDC, 0xF9, 0xFA, 0xFB, 0xFC, 0x16A, 0x16B:
		return 'u'
	case 0xDD, 0xFD, 0xFF, 0x176, 0x177:
		return 'y'
	}
	return r
}
