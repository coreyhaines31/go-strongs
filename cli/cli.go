// Package cli implements the strongs command: look up or search Strong's dictionary
// entries from the shell.
package cli

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"strconv"
	"strings"

	strongs "github.com/coreyhaines31/go-strongs"
)

// Usage is the text --help prints. Like blood-strongs, it does not end in a newline.
const Usage = `usage: strongs [options] NUMBER...
       strongs search [options] PREFIX

Look up entries in Strong's public-domain Hebrew and Greek dictionaries (1890).

  NUMBER         a Strong's number: H430, G26, h0430, g0026, or 430 with --hebrew or --greek
  search PREFIX  list entries whose transliteration or Greek lemma starts with PREFIX
                 (ignores case and transliteration accents: "agape" finds agápē)

options:
  --hebrew       read bare numbers as Hebrew; search only Hebrew
  --greek        read bare numbers as Greek; search only Greek
  --json         print one JSON object per line
  --data DIR     directory holding hebrew.tsv and greek.tsv
                 (default: $STRONGS_DATA, else ./data)
  --limit N      search: print at most N entries (default 20)
  -h, --help     show this help

exit status: 0 all found, 1 a number or search found nothing,
             2 bad usage or an invalid number, 3 the data could not be read`

// Exit statuses.
const (
	ExitOK       = 0
	ExitNotFound = 1
	ExitUsage    = 2
	ExitData     = 3
)

const defaultLimit = 20

// Request is what the command line asked for.
type Request struct {
	Search   bool
	Queries  []string
	Language strongs.Language
	JSON     bool
	Data     *string // nil: not given
	Limit    int
	Help     bool
}

// UsageError reports a command line that made no sense.
type UsageError struct {
	Message string
}

func (e *UsageError) Error() string { return e.Message }

// ParseArgs parses arguments (without the program name). Options and operands may come in
// any order. It fails with a *UsageError.
func ParseArgs(args []string) (Request, error) {
	r := Request{Limit: defaultLimit}
	usage := func(format string, a ...any) (Request, error) {
		return Request{}, &UsageError{Message: fmt.Sprintf(format, a...)}
	}
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "-h" || a == "--help":
			r.Help = true
		case a == "--json":
			r.JSON = true
		case a == "--hebrew" || a == "--greek":
			l := strongs.Hebrew
			if a == "--greek" {
				l = strongs.Greek
			}
			if r.Language != strongs.AnyLanguage && r.Language != l {
				return usage("--hebrew and --greek cannot be used together")
			}
			r.Language = l
		case a == "--data" || a == "--limit":
			if i+1 >= len(args) {
				return usage("%s needs a value", a)
			}
			i++
			v := args[i]
			if a == "--data" {
				r.Data = &v
				continue
			}
			n, err := strconv.ParseUint(strings.TrimPrefix(v, "+"), 10, 64)
			if err != nil || n == 0 {
				return usage(`--limit needs a positive number, not "%s"`, v)
			}
			r.Limit = int(min(n, uint64(maxInt)))
		case strings.HasPrefix(a, "-") && len(a) > 1:
			return usage("unknown option %s", a)
		case a == "search" && len(r.Queries) == 0 && !r.Search:
			r.Search = true
		default:
			r.Queries = append(r.Queries, a)
		}
	}
	if r.Help {
		return r, nil
	}
	if r.Search && len(r.Queries) != 1 {
		return usage("search takes one PREFIX")
	}
	if len(r.Queries) == 0 {
		return usage("give a Strong's number such as H430 or G26")
	}
	return r, nil
}

const maxInt = int(^uint(0) >> 1)

// Run runs the command with args (without the program name), writing to stdout and stderr,
// and returns its exit status. It reads $STRONGS_DATA when --data is not given.
func Run(args []string, stdout, stderr io.Writer) int {
	req, err := ParseArgs(args)
	if err != nil {
		fmt.Fprintf(stderr, "strongs: %s\nTry 'strongs --help'.\n", err)
		return ExitUsage
	}
	if req.Help {
		return emit(stdout, Usage, ExitOK)
	}
	dir := os.Getenv("STRONGS_DATA")
	if req.Data != nil {
		dir = *req.Data
	} else if dir == "" {
		dir = "data"
	}
	d, err := strongs.Load(dir)
	if err != nil {
		var why string
		var pe *fs.PathError
		var de *strongs.DataError
		switch {
		case errors.As(err, &pe):
			why = "cannot read " + pe.Path
		case errors.Is(err, strongs.ErrNotUTF8):
			why = strongs.ErrNotUTF8.Error()
		case errors.As(err, &de):
			why = de.Error()
		default:
			why = err.Error()
		}
		fmt.Fprintf(stderr, "strongs: no Strong's data in \"%s\": %s\nPass --data DIR or set STRONGS_DATA to the directory holding hebrew.tsv and greek.tsv.\n", dir, why)
		return ExitData
	}
	if req.Search {
		return search(d, req, stdout, stderr)
	}
	return lookup(d, req, stdout, stderr)
}

// emit writes out. A failed write, such as to a closed pipe, turns success into ExitNotFound.
func emit(w io.Writer, out string, status int) int {
	if _, err := io.WriteString(w, out); err != nil && status == ExitOK {
		return ExitNotFound
	}
	return status
}

func lookup(d *strongs.Dictionary, req Request, stdout, stderr io.Writer) int {
	var out strings.Builder
	status := ExitOK
	for _, q := range req.Queries {
		id, e, s, err := d.LookupString(q, req.Language)
		if err != nil {
			if req.JSON {
				out.WriteString(ErrorJSON(q, nil, "invalid_number", err.Error()))
			} else {
				fmt.Fprintf(stderr, "strongs: %s\n", err)
			}
			status = ExitUsage
			continue
		}
		var code, message string
		switch s {
		case strongs.Found:
			if req.JSON {
				out.WriteString(EntryJSON(q, e))
			} else {
				if out.Len() > 0 {
					out.WriteString("\n")
				}
				out.WriteString(EntryText(e))
			}
			continue
		case strongs.Unused:
			code, message = "unused", id.String()+" is a number Strong left unused"
		default:
			p := id.Language.Prefix()
			code, message = "not_found", fmt.Sprintf("%s is not in Strong's dictionary (%s1 to %s%d)", id, p, p, d.Count(id.Language))
		}
		if req.JSON {
			out.WriteString(ErrorJSON(q, &id, code, message))
		} else {
			fmt.Fprintf(stderr, "strongs: %s\n", message)
		}
		if status == ExitOK {
			status = ExitNotFound
		}
	}
	return emit(stdout, out.String(), status)
}

func search(d *strongs.Dictionary, req Request, stdout, stderr io.Writer) int {
	q := req.Queries[0]
	hits := d.Search(q, req.Language, req.Limit)
	var out strings.Builder
	for _, e := range hits {
		if req.JSON {
			out.WriteString(EntryJSON(q, e))
		} else {
			out.WriteString(SummaryText(e))
		}
	}
	if len(hits) == 0 {
		message := `no entry starts with "` + q + `"`
		if req.JSON {
			out.WriteString(ErrorJSON(q, nil, "not_found", message))
		} else {
			fmt.Fprintf(stderr, "strongs: %s\n", message)
		}
		return emit(stdout, out.String(), ExitNotFound)
	}
	return emit(stdout, out.String(), ExitOK)
}

// EntryText formats an entry as labeled lines, for reading in a terminal.
func EntryText(e strongs.Entry) string {
	var b strings.Builder
	b.WriteString(e.ID.String())
	if e.Lemma != "" {
		b.WriteString("  " + e.Lemma)
	}
	b.WriteString("  " + e.Transliteration + "\n")
	field(&b, "pronunciation", e.Pronunciation)
	field(&b, "variants", e.Variants)
	field(&b, "derivation", e.Derivation)
	field(&b, "definition", e.Definition)
	field(&b, "KJV usage", e.Usage)
	field(&b, "see also", strings.Join(refStrings(e.Refs), ", "))
	return b.String()
}

// SummaryText formats an entry on one line, for search results.
func SummaryText(e strongs.Entry) string {
	var b strings.Builder
	b.WriteString(e.ID.String() + "\t")
	if e.Lemma != "" {
		b.WriteString(e.Lemma + " ")
	}
	b.WriteString(e.Transliteration + "\t")
	if e.Definition != "" {
		b.WriteString(e.Definition)
	} else {
		b.WriteString(e.Derivation)
	}
	b.WriteString("\n")
	return b.String()
}

func field(b *strings.Builder, label, value string) {
	if value == "" {
		return
	}
	b.WriteString("  " + label + ":" + strings.Repeat(" ", max(0, 14-len(label))) + value + "\n")
}

func refStrings(refs []strongs.ID) []string {
	out := make([]string, 0, len(refs))
	for _, r := range refs {
		out = append(out, r.String())
	}
	return out
}

// EntryJSON formats an entry as one line of JSON, ending in a newline. Empty text fields
// are null.
func EntryJSON(query string, e strongs.Entry) string {
	var b strings.Builder
	b.WriteString(`{"query":`)
	jsonString(&b, query)
	b.WriteString(`,"found":true,"number":`)
	jsonString(&b, e.ID.String())
	b.WriteString(`,"padded":`)
	jsonString(&b, e.ID.Padded())
	b.WriteString(`,"language":`)
	jsonString(&b, e.ID.Language.Name())
	for _, f := range [...]struct{ name, value string }{
		{"lemma", e.Lemma},
		{"transliteration", e.Transliteration},
		{"pronunciation", e.Pronunciation},
		{"variants", e.Variants},
		{"derivation", e.Derivation},
		{"definition", e.Definition},
		{"usage", e.Usage},
	} {
		b.WriteString(`,"` + f.name + `":`)
		if f.value == "" {
			b.WriteString("null")
		} else {
			jsonString(&b, f.value)
		}
	}
	b.WriteString(`,"refs":[`)
	for i, r := range e.Refs {
		if i > 0 {
			b.WriteString(",")
		}
		jsonString(&b, r.String())
	}
	b.WriteString("]}\n")
	return b.String()
}

// ErrorJSON formats a query that found no entry as one line of JSON, ending in a newline.
// id is nil when the query was not a valid number.
func ErrorJSON(query string, id *strongs.ID, code, message string) string {
	var b strings.Builder
	b.WriteString(`{"query":`)
	jsonString(&b, query)
	b.WriteString(`,"found":false`)
	if id != nil {
		b.WriteString(`,"number":`)
		jsonString(&b, id.String())
		b.WriteString(`,"language":`)
		jsonString(&b, id.Language.Name())
	}
	b.WriteString(`,"error":`)
	jsonString(&b, code)
	b.WriteString(`,"message":`)
	jsonString(&b, message)
	b.WriteString("}\n")
	return b.String()
}

// jsonString writes s as a JSON string, escaping only what RFC 8259 requires: '"', '\\'
// and control characters. Other text, including "<", ">", "&" and U+2028, is written as is.
func jsonString(b *strings.Builder, s string) {
	const hex = "0123456789abcdef"
	b.WriteByte('"')
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c == '"' || c == '\\':
			b.WriteByte('\\')
			b.WriteByte(c)
		case c == '\b':
			b.WriteString(`\b`)
		case c == '\t':
			b.WriteString(`\t`)
		case c == '\n':
			b.WriteString(`\n`)
		case c == '\f':
			b.WriteString(`\f`)
		case c == '\r':
			b.WriteString(`\r`)
		case c < 0x20:
			b.WriteString(`\u00`)
			b.WriteByte(hex[c>>4])
			b.WriteByte(hex[c&0xf])
		default:
			b.WriteByte(c)
		}
	}
	b.WriteByte('"')
}
