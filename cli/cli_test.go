package cli_test

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/coreyhaines31/go-strongs/cli"
)

// root is the module root; go test starts in the package directory.
var root = func() string {
	dir, err := filepath.Abs("..")
	if err != nil {
		panic(err)
	}
	return dir
}()

// run runs the command from the module root, so the default ./data directory is the
// bundled data, with $STRONGS_DATA unset. It returns the exit status, stdout and stderr.
func run(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	t.Chdir(root)
	t.Setenv("STRONGS_DATA", "")
	var out, errOut strings.Builder
	status := cli.Run(args, &out, &errOut)
	return status, out.String(), errOut.String()
}

func TestH430PrintsTheEntry(t *testing.T) {
	status, out, errOut := run(t, "H430")
	if status != cli.ExitOK || errOut != "" {
		t.Fatalf("status %d, stderr %q", status, errOut)
	}
	if !strings.HasPrefix(out, "H430  'elohiym\n  pronunciation: el-o-heem'\n  derivation:    plural of 433;\n") ||
		!strings.Contains(out, "\n  KJV usage:     angels, X exceeding,") ||
		!strings.HasSuffix(out, "\n  see also:      H433\n") {
		t.Errorf("stdout = %q", out)
	}
}

func TestG26JSONPrintsOneObject(t *testing.T) {
	status, out, _ := run(t, "G26", "--json")
	if status != cli.ExitOK {
		t.Fatalf("status %d", status)
	}
	line := strings.TrimSuffix(out, "\n")
	if strings.Contains(line, "\n") {
		t.Fatalf("more than one line: %q", out)
	}
	var got map[string]any
	if err := json.Unmarshal([]byte(line), &got); err != nil {
		t.Fatal(err)
	}
	want := map[string]any{
		"query": "G26", "found": true, "number": "G26", "padded": "G0026", "language": "greek",
		"lemma": "ἀγάπη", "transliteration": "agápē", "pronunciation": "ag-ah'-pay", "variants": nil,
		"derivation": "from G25;", "definition": "love, i.e. affection or benevolence; specially (plural) a love-feast",
		"usage": "(feast of) charity(-ably), dear, love.", "refs": []any{"G25"},
	}
	for k, v := range want {
		if g, _ := json.Marshal(got[k]); string(g) != mustJSON(v) {
			t.Errorf("%s = %s, want %s", k, g, mustJSON(v))
		}
	}
	if len(got) != len(want) {
		t.Errorf("got %d fields, want %d: %s", len(got), len(want), line)
	}
	// Field order and the exact line, as in the README.
	wantLine := `{"query":"G26","found":true,"number":"G26","padded":"G0026","language":"greek","lemma":"ἀγάπη","transliteration":"agápē","pronunciation":"ag-ah'-pay","variants":null,"derivation":"from G25;","definition":"love, i.e. affection or benevolence; specially (plural) a love-feast","usage":"(feast of) charity(-ably), dear, love.","refs":["G25"]}`
	if line != wantLine {
		t.Errorf("line =\n%s\nwant\n%s", line, wantLine)
	}
}

func mustJSON(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}

func TestHebrewJSONHasNullLemma(t *testing.T) {
	status, out, _ := run(t, "--json", "--hebrew", "0430")
	if status != cli.ExitOK || !strings.HasPrefix(out, `{"query":"0430","found":true,"number":"H430","padded":"H0430","language":"hebrew","lemma":null,`) {
		t.Errorf("status %d, stdout %q", status, out)
	}
	// H433's variants hold a ">", which must not be escaped as \u003e.
	_, out, _ = run(t, "--json", "H433")
	if !strings.Contains(out, `"variants":"rarely (shortened) >eloahh {el-o'-ah"`) {
		t.Errorf("stdout %q", out)
	}
}

func TestJSONEscapesOnlyWhatJSONRequires(t *testing.T) {
	query := "<a\"\\\x01\t\u2028>"
	status, out, _ := run(t, "--json", query)
	want := `{"query":"<a\"\\\u0001\t` + "\u2028" + `>","found":false,"error":"invalid_number","message":"\"<a\"\\\u0001\t` + "\u2028" + `>\" is not a Strong's number like H430 or G26"}` + "\n"
	if status != cli.ExitUsage || out != want {
		t.Errorf("stdout =\n%q\nwant\n%q", out, want)
	}
	var got struct{ Query string }
	if err := json.Unmarshal([]byte(out), &got); err != nil || got.Query != query {
		t.Errorf("round trip: %q, %v", got.Query, err)
	}
}

func TestEntryWithoutRefsHasEmptyRefsArray(t *testing.T) {
	_, out, _ := run(t, "--json", "H1")
	if !strings.HasSuffix(out, `,"refs":[]}`+"\n") {
		t.Errorf("stdout %q", out)
	}
	_, out, _ = run(t, "H1")
	if strings.Contains(out, "see also") || strings.Contains(out, "variants") {
		t.Errorf("empty fields printed: %q", out)
	}
}

func TestBareNumbersNeedALanguage(t *testing.T) {
	status, out, errOut := run(t, "430")
	if status != cli.ExitUsage || out != "" || !strings.Contains(errOut, `"430" has no H or G prefix`) {
		t.Errorf("status %d, stdout %q, stderr %q", status, out, errOut)
	}
	status, out, _ = run(t, "430", "--greek")
	if status != cli.ExitOK || !strings.HasPrefix(out, "G430  ") {
		t.Errorf("status %d, stdout %q", status, out)
	}
}

func TestUnknownAndUnusedNumbersExit1(t *testing.T) {
	status, _, errOut := run(t, "H9999")
	if status != cli.ExitNotFound || errOut != "strongs: H9999 is not in Strong's dictionary (H1 to H8674)\n" {
		t.Errorf("status %d, stderr %q", status, errOut)
	}
	status, _, errOut = run(t, "G3203")
	if status != cli.ExitNotFound || errOut != "strongs: G3203 is a number Strong left unused\n" {
		t.Errorf("status %d, stderr %q", status, errOut)
	}
	status, out, _ := run(t, "G5625", "--json")
	if status != cli.ExitNotFound || out != `{"query":"G5625","found":false,"number":"G5625","language":"greek","error":"not_found","message":"G5625 is not in Strong's dictionary (G1 to G5624)"}`+"\n" {
		t.Errorf("status %d, stdout %q", status, out)
	}
	status, out, _ = run(t, "g2717", "--json")
	if status != cli.ExitNotFound || out != `{"query":"g2717","found":false,"number":"G2717","language":"greek","error":"unused","message":"G2717 is a number Strong left unused"}`+"\n" {
		t.Errorf("status %d, stdout %q", status, out)
	}
}

func TestInvalidInputExits2EvenNextToGoodNumbers(t *testing.T) {
	status, out, errOut := run(t, "G26", "X1", "H9999")
	if status != cli.ExitUsage || !strings.HasPrefix(out, "G26  ") || !strings.Contains(errOut, `"X1" is not a Strong's number`) {
		t.Errorf("status %d, stdout %q, stderr %q", status, out, errOut)
	}
	status, _, _ = run(t, "X1", "H9999")
	if status != cli.ExitUsage {
		t.Errorf("an invalid number before a missing one: status %d, want 2", status)
	}
	status, out, _ = run(t, "--json", "H0")
	if status != cli.ExitUsage || out != `{"query":"H0","found":false,"error":"invalid_number","message":"\"H0\" is zero; Strong's numbers start at 1"}`+"\n" {
		t.Errorf("status %d, stdout %q", status, out)
	}
}

func TestSeveralNumbersPrintInOrder(t *testing.T) {
	status, out, _ := run(t, "H1", "G3056", "--json")
	lines := strings.Split(strings.TrimSuffix(out, "\n"), "\n")
	if status != cli.ExitOK || len(lines) != 2 || !strings.HasPrefix(lines[0], `{"query":"H1",`) || !strings.HasPrefix(lines[1], `{"query":"G3056",`) {
		t.Errorf("status %d, stdout %q", status, out)
	}
	// Text entries are separated by one blank line.
	_, out, _ = run(t, "H2", "H4")
	if want := "H2  'ab\n  pronunciation: ab\n  definition:    (Aramaic) corresponding to 1\n  KJV usage:     father.\n  see also:      H1\n\nH4  'eb\n"; !strings.HasPrefix(out, want) {
		t.Errorf("stdout %q, want prefix %q", out, want)
	}
}

func TestSearchListsMatchingEntries(t *testing.T) {
	status, out, _ := run(t, "search", "agape")
	if want := "G26\tἀγάπη agápē\tlove, i.e. affection or benevolence; specially (plural) a love-feast\nG27\tἀγαπητός agapētós\tbeloved\n"; status != cli.ExitOK || out != want {
		t.Errorf("status %d, stdout %q", status, out)
	}
	status, out, _ = run(t, "search", "--hebrew", "--limit", "1", "ab")
	if status != cli.ExitOK || strings.Count(out, "\n") != 1 || !strings.HasPrefix(out, "H1\t'ab\t") {
		t.Errorf("status %d, stdout %q", status, out)
	}
	status, out, _ = run(t, "--limit", "+2", "search", "a")
	if status != cli.ExitOK || strings.Count(out, "\n") != 2 {
		t.Errorf("--limit +2: status %d, stdout %q", status, out)
	}
	status, out, _ = run(t, "search", "search")
	if status != cli.ExitNotFound || out != "" {
		t.Errorf("search search: status %d, stdout %q", status, out)
	}
	status, _, errOut := run(t, "search", "qqqq")
	if status != cli.ExitNotFound || errOut != "strongs: no entry starts with \"qqqq\"\n" {
		t.Errorf("status %d, stderr %q", status, errOut)
	}
	status, out, _ = run(t, "search", "qqqq", "--json")
	if status != cli.ExitNotFound || out != `{"query":"qqqq","found":false,"error":"not_found","message":"no entry starts with \"qqqq\""}`+"\n" {
		t.Errorf("status %d, stdout %q", status, out)
	}
	status, out, _ = run(t, "search", "logos", "--json")
	if status != cli.ExitOK || !strings.HasPrefix(out, `{"query":"logos","found":true,"number":"G3056",`) {
		t.Errorf("status %d, stdout %q", status, out)
	}
}

func TestHelpPrintsUsage(t *testing.T) {
	for _, args := range [][]string{{"--help"}, {"-h"}, {"search", "-h"}, {"X1", "--help"}} {
		status, out, _ := run(t, args...)
		if status != cli.ExitOK || out != cli.Usage {
			t.Errorf("%q: status %d, stdout %q", args, status, out)
		}
	}
	// An unknown option is an error even next to --help.
	if status, _, _ := run(t, "--help", "--bogus"); status != cli.ExitUsage {
		t.Errorf("--help --bogus: status %d, want 2", status)
	}
	if !strings.Contains(cli.Usage, "(default: $STRONGS_DATA, else ./data)") || !strings.HasPrefix(cli.Usage, "usage: strongs [options] NUMBER...\n") {
		t.Errorf("Usage = %q", cli.Usage)
	}
}

func TestBadUsageExits2(t *testing.T) {
	cases := [][]string{
		{},
		{"--frobnicate"},
		{"--data"},
		{"--limit", "0", "search", "a"},
		{"--limit", "-1", "search", "a"},
		{"--limit", "x", "search", "a"},
		{"--limit", "99999999999999999999999", "search", "a"},
		{"--hebrew", "--greek", "1"},
		{"search"},
		{"search", "a", "b"},
		{"--data=data", "H1"},
	}
	for _, args := range cases {
		status, out, errOut := run(t, args...)
		if status != cli.ExitUsage || out != "" || !strings.HasSuffix(errOut, "\nTry 'strongs --help'.\n") {
			t.Errorf("%q: status %d, stdout %q, stderr %q", args, status, out, errOut)
		}
	}
	_, _, errOut := run(t, "--limit", "0", "search", "a")
	if want := "strongs: --limit needs a positive number, not \"0\"\nTry 'strongs --help'.\n"; errOut != want {
		t.Errorf("stderr %q, want %q", errOut, want)
	}
}

func TestDataDirectory(t *testing.T) {
	status, _, errOut := run(t, "--data", "no/such/dir", "H1")
	if status != cli.ExitData || !strings.HasPrefix(errOut, "strongs: no Strong's data in \"no/such/dir\": cannot read no/such/dir/hebrew.tsv\n") {
		t.Errorf("status %d, stderr %q", status, errOut)
	}

	// $STRONGS_DATA is used when --data is not given, and --data wins over it.
	data := filepath.Join(root, "data")
	t.Chdir(t.TempDir())
	t.Setenv("STRONGS_DATA", data)
	var out, e strings.Builder
	if status := cli.Run([]string{"G26"}, &out, &e); status != cli.ExitOK {
		t.Errorf("with STRONGS_DATA: status %d, stderr %q", status, e.String())
	}
	if status := cli.Run([]string{"--data", "nowhere", "G26"}, &out, &e); status != cli.ExitData {
		t.Errorf("--data over STRONGS_DATA: status %d", status)
	}
	t.Setenv("STRONGS_DATA", "")
	if status := cli.Run([]string{"G26"}, &out, &e); status != cli.ExitData {
		t.Errorf("no ./data here: status %d", status)
	}
}

func TestMalformedDataExits3(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "hebrew.tsv"), []byte("bad\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "greek.tsv"), []byte("bad\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errOut strings.Builder
	status := cli.Run([]string{"--data", dir, "H1"}, &out, &errOut)
	if want := "strongs: no Strong's data in \"" + dir + "\": hebrew.tsv:1: missing or unexpected header row\n"; status != cli.ExitData || !strings.HasPrefix(errOut.String(), want) {
		t.Errorf("status %d, stderr %q", status, errOut.String())
	}
	if err := os.WriteFile(filepath.Join(dir, "hebrew.tsv"), []byte("\xfe\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	errOut.Reset()
	status = cli.Run([]string{"--data", dir, "H1"}, &out, &errOut)
	if status != cli.ExitData || !strings.Contains(errOut.String(), ": a data file is not valid UTF-8\n") {
		t.Errorf("status %d, stderr %q", status, errOut.String())
	}
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errors.New("broken pipe") }

func TestFailedWriteExits1(t *testing.T) {
	t.Chdir(root)
	t.Setenv("STRONGS_DATA", "")
	var errOut strings.Builder
	if status := cli.Run([]string{"H1"}, failingWriter{}, &errOut); status != cli.ExitNotFound {
		t.Errorf("status %d, want 1", status)
	}
	if status := cli.Run([]string{"X1"}, failingWriter{}, &errOut); status != cli.ExitUsage {
		t.Errorf("status %d, want 2", status)
	}
}

func TestParseArgs(t *testing.T) {
	r, err := cli.ParseArgs([]string{"--greek", "-", "search", "--limit", "5", "--data", ""})
	if err != nil {
		t.Fatal(err)
	}
	// "search" after a number is a query, "-" is an operand, and --data "" is kept.
	if r.Search || len(r.Queries) != 2 || r.Queries[0] != "-" || r.Queries[1] != "search" || r.Limit != 5 || r.Data == nil || *r.Data != "" || r.JSON {
		t.Errorf("ParseArgs = %+v", r)
	}
	var ue *cli.UsageError
	if _, err := cli.ParseArgs([]string{"--greek", "--hebrew", "1"}); !errors.As(err, &ue) || ue.Message != "--hebrew and --greek cannot be used together" {
		t.Errorf("error = %v", err)
	}
}
