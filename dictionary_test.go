package strongs_test

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	strongs "github.com/coreyhaines31/go-strongs"
)

// The bundled data must stay byte-identical to blood-strongs' data files.
var dataSHA256 = map[string]string{
	"hebrew.tsv": "ce615d368641a64825b621f9d2e8c467e6845c0e9f22d736d2b6da6a738d2321",
	"greek.tsv":  "a8fe0caaa4d4b49a0c4cea117c5553427370ff8ec2b47540f5b26460b60b5180",
}

var bundled = sync.OnceValues(func() (*strongs.Dictionary, error) {
	return strongs.Load("data") // tests run from the module root
})

func dict(t *testing.T) *strongs.Dictionary {
	t.Helper()
	d, err := bundled()
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func found(t *testing.T, d *strongs.Dictionary, id strongs.ID) strongs.Entry {
	t.Helper()
	e, s := d.Lookup(id)
	if s != strongs.Found {
		t.Fatalf("Lookup(%v) status = %v, want Found", id, s)
	}
	return e
}

func ids(entries []strongs.Entry) []string {
	out := []string{}
	for _, e := range entries {
		out = append(out, e.ID.String())
	}
	return out
}

const rowH1 = "H1\t\t'ab\tawb\t\ta primitive word;\tfather\tchief.\t"

func TestBundledDataMatchesBlood(t *testing.T) {
	for name, want := range dataSHA256 {
		b, err := os.ReadFile(filepath.Join("data", name))
		if err != nil {
			t.Fatal(err)
		}
		sum := sha256.Sum256(b)
		if got := hex.EncodeToString(sum[:]); got != want {
			t.Errorf("data/%s SHA-256 = %s, want %s", name, got, want)
		}
	}
}

func TestBundledDataHasEveryNumber(t *testing.T) {
	d := dict(t)
	if got := d.Count(strongs.Hebrew); got != 8674 {
		t.Errorf("Hebrew count = %d, want 8674", got)
	}
	if got := d.Count(strongs.Greek); got != 5624 {
		t.Errorf("Greek count = %d, want 5624", got)
	}
}

func TestH1IsFather(t *testing.T) {
	e := found(t, dict(t), hebrew(1))
	if e.ID != hebrew(1) || e.Lemma != "" || e.Transliteration != "'ab" || e.Pronunciation != "awb" ||
		e.Derivation != "a primitive word;" ||
		!strings.HasPrefix(e.Definition, "father, in a literal and immediate") ||
		!strings.HasPrefix(e.Usage, "chief, (fore-)father(-less)") || len(e.Refs) != 0 {
		t.Errorf("H1 = %+v", e)
	}
}

func TestH430IsElohiym(t *testing.T) {
	e := found(t, dict(t), hebrew(430))
	if e.Transliteration != "'elohiym" || e.Pronunciation != "el-o-heem'" || e.Derivation != "plural of 433;" ||
		!strings.HasPrefix(e.Definition, "gods in the ordinary sense; but specifically used") ||
		e.Usage != "angels, X exceeding, God (gods)(-dess, -ly), X (very) great, judges, X mighty." ||
		!slices.Equal(e.Refs, []strongs.ID{hebrew(433)}) {
		t.Errorf("H430 = %+v", e)
	}
}

func TestG26IsAgape(t *testing.T) {
	e := found(t, dict(t), greek(26))
	if e.Lemma != "ἀγάπη" || e.Transliteration != "agápē" || e.Pronunciation != "ag-ah'-pay" ||
		e.Derivation != "from G25;" ||
		e.Definition != "love, i.e. affection or benevolence; specially (plural) a love-feast" ||
		e.Usage != "(feast of) charity(-ably), dear, love." || !slices.Equal(e.Refs, []strongs.ID{greek(25)}) {
		t.Errorf("G26 = %+v", e)
	}
}

func TestG3056IsLogos(t *testing.T) {
	e := found(t, dict(t), greek(3056))
	if e.Lemma != "λόγος" || e.Transliteration != "lógos" || e.Pronunciation != "log'-os" ||
		e.Derivation != "from G3004;" || !strings.Contains(e.Definition, "the Divine Expression (i.e. Christ)") ||
		!strings.HasSuffix(e.Usage, "utterance, word, work.") {
		t.Errorf("G3056 = %+v", e)
	}
}

func TestLastEntriesAndMissingNumbers(t *testing.T) {
	d := dict(t)
	if h := found(t, d, hebrew(8674)); h.Transliteration != "Tattnay" || h.Definition != "Tattenai, a Persian" {
		t.Errorf("H8674 = %+v", h)
	}
	if g := found(t, d, greek(5624)); g.Lemma != "ὠφέλιμος" || g.Usage != "profit(-able)." {
		t.Errorf("G5624 = %+v", g)
	}
	for _, id := range []strongs.ID{hebrew(8675), greek(5625), hebrew(99999), {Language: strongs.AnyLanguage, Number: 1}} {
		if _, s := d.Lookup(id); s != strongs.Missing {
			t.Errorf("Lookup(%#v) status = %v, want Missing", id, s)
		}
	}
}

func TestUnusedNumbers(t *testing.T) {
	d := dict(t)
	for id, want := range map[strongs.ID]strongs.Status{
		greek(2717): strongs.Unused,
		greek(3203): strongs.Unused,
		greek(3302): strongs.Unused,
		greek(2716): strongs.Found,
		greek(3303): strongs.Found,
	} {
		if _, s := d.Lookup(id); s != want {
			t.Errorf("Lookup(%v) status = %v, want %v", id, s, want)
		}
	}
}

func TestLookupStringNormalizes(t *testing.T) {
	d := dict(t)
	cases := []struct {
		text string
		lang strongs.Language
		want strongs.ID
	}{
		{"H430", strongs.AnyLanguage, hebrew(430)},
		{"h0430", strongs.AnyLanguage, hebrew(430)},
		{" H00430 ", strongs.AnyLanguage, hebrew(430)},
		{"0026", strongs.Greek, greek(26)},
		{"430", strongs.Hebrew, hebrew(430)},
	}
	for _, c := range cases {
		id, e, s, err := d.LookupString(c.text, c.lang)
		if err != nil || s != strongs.Found || id != c.want || e.ID != c.want {
			t.Errorf("LookupString(%q) = %v, %v, %v, %v", c.text, id, e.ID, s, err)
		}
	}
	_, _, _, err := d.LookupString("430", strongs.AnyLanguage)
	var inv *strongs.InvalidNumberError
	if !errors.As(err, &inv) || inv.Problem != strongs.ProblemNoLanguage {
		t.Errorf("LookupString(430) error = %v, want no language", err)
	}
}

func TestLookupReturnsACopy(t *testing.T) {
	d := dict(t)
	e := found(t, d, hebrew(430))
	e.Refs[0] = hebrew(1)
	if again := found(t, d, hebrew(430)); again.Refs[0] != hebrew(433) {
		t.Errorf("changing a returned entry changed the dictionary: %v", again.Refs)
	}
}

func TestVariantsAreKeptApart(t *testing.T) {
	d := dict(t)
	if g := found(t, d, greek(683)); g.Pronunciation != "ap-o-theh'-om-ahee" || g.Variants != "or ἀπώθομαι ap-o'-thom-ahee" {
		t.Errorf("G683 = %+v", g)
	}
	if h := found(t, d, hebrew(433)); h.Pronunciation != "el-o'-ah" || h.Variants != "rarely (shortened) >eloahh {el-o'-ah" {
		t.Errorf("H433 = %+v", h)
	}
}

func TestSearchIgnoresCaseAccentsAndAlephMarks(t *testing.T) {
	d := dict(t)
	cases := []struct {
		prefix string
		lang   strongs.Language
		limit  int
		want   []string
	}{
		{"agap", strongs.AnyLanguage, 10, []string{"G25", "G26", "G27"}},
		{"AGAPĒ", strongs.Greek, 10, []string{"G26", "G27"}},
		{"elohiym", strongs.Hebrew, 10, []string{"H430"}},
		{"'elohiym", strongs.AnyLanguage, 10, []string{"H430"}},
		{"λόγ", strongs.AnyLanguage, 10, []string{"G3051", "G3052", "G3056", "G3057"}},
		{"ΛΌΓΟΣ", strongs.AnyLanguage, 10, []string{"G3056"}},
		{"agap", strongs.Hebrew, 10, []string{}},
		{"a", strongs.AnyLanguage, 2, []string{"H1", "H2"}},
		{"a", strongs.AnyLanguage, 0, []string{}},
		{"", strongs.AnyLanguage, 10, []string{}},
		{"'", strongs.AnyLanguage, 10, []string{}},
		{"zzzz", strongs.AnyLanguage, 10, []string{}},
	}
	for _, c := range cases {
		if got := ids(d.Search(c.prefix, c.lang, c.limit)); !slices.Equal(got, c.want) {
			t.Errorf("Search(%q, %v, %d) = %v, want %v", c.prefix, c.lang, c.limit, got, c.want)
		}
	}
}

func TestParseDictionaryAcceptsMinimalTable(t *testing.T) {
	for _, text := range []string{strongs.Header + "\n" + rowH1 + "\n", strongs.Header + "\r\n" + rowH1} {
		d, err := strongs.ParseDictionary(text, strongs.Header+"\n")
		if err != nil {
			t.Fatal(err)
		}
		if d.Count(strongs.Hebrew) != 1 || d.Count(strongs.Greek) != 0 {
			t.Errorf("counts = %d, %d", d.Count(strongs.Hebrew), d.Count(strongs.Greek))
		}
		if _, s := d.Lookup(hebrew(1)); s != strongs.Found {
			t.Errorf("H1 status = %v", s)
		}
		if _, s := d.Lookup(greek(1)); s != strongs.Missing {
			t.Errorf("G1 status = %v", s)
		}
	}
}

func TestParseDictionaryRejectsMalformedTables(t *testing.T) {
	h := strongs.Header + "\n"
	cases := []struct {
		hebrew, greek string
		file          string
		line          int
	}{
		{"", h, "hebrew.tsv", 1},
		{"wrong header\n" + rowH1 + "\n", h, "hebrew.tsv", 1},
		{h + "H1\tonly three\tcolumns\n", h, "hebrew.tsv", 2},
		{h + strings.Replace(rowH1, "H1\t", "H2\t", 1) + "\n", h, "hebrew.tsv", 2},
		{h + strings.Replace(rowH1, "H1\t", "G1\t", 1) + "\n", h, "hebrew.tsv", 2},
		{h + strings.Replace(rowH1, "H1\t", "Hx\t", 1) + "\n", h, "hebrew.tsv", 2},
		{h + rowH1 + "\n" + strings.Replace(rowH1, "H1\t", "H2\t", 1) + "x,y\n", h, "hebrew.tsv", 3},
		{h + rowH1 + "\n\n", h, "hebrew.tsv", 3},
		{h + rowH1 + "\n", h + rowH1 + "\n", "greek.tsv", 2},
	}
	for i, c := range cases {
		_, err := strongs.ParseDictionary(c.hebrew, c.greek)
		var de *strongs.DataError
		if !errors.As(err, &de) || de.File != c.file || de.Line != c.line {
			t.Errorf("case %d: error = %v, want %s line %d", i, err, c.file, c.line)
		}
	}
	_, err := strongs.ParseDictionary(h+rowH1+"\n"+strings.Replace(rowH1, "H1\t", "H2\t", 1)+"x,y\n", h)
	if got, want := err.Error(), `hebrew.tsv:3: bad reference "x"`; got != want {
		t.Errorf("error = %q, want %q", got, want)
	}
}

func TestLoadErrors(t *testing.T) {
	_, err := strongs.Load(filepath.Join(t.TempDir(), "missing"))
	var pe *fs.PathError
	if !errors.As(err, &pe) || !strings.HasSuffix(pe.Path, "hebrew.tsv") {
		t.Errorf("Load(missing dir) error = %v, want a path error for hebrew.tsv", err)
	}

	dir := t.TempDir()
	write := func(name, text string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("hebrew.tsv", strongs.Header+"\n"+rowH1+"\n")
	write("greek.tsv", strongs.Header+"\n\xff\n")
	if _, err := strongs.Load(dir); !errors.Is(err, strongs.ErrNotUTF8) {
		t.Errorf("Load(bad UTF-8) error = %v, want ErrNotUTF8", err)
	}
	write("greek.tsv", "not a header\n")
	var de *strongs.DataError
	if _, err := strongs.Load(dir); !errors.As(err, &de) || de.File != "greek.tsv" || de.Line != 1 {
		t.Errorf("Load(bad header) error = %v, want greek.tsv line 1", err)
	}
	write("greek.tsv", strongs.Header+"\n")
	if d, err := strongs.Load(dir); err != nil || d.Count(strongs.Hebrew) != 1 {
		t.Errorf("Load(minimal) = %v, %v", d, err)
	}
}
