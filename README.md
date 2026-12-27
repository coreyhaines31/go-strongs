# go-strongs

Go library and command that look up public-domain Strong's Hebrew and Greek dictionary entries
by Strong's number.

This is the Go version of [blood-strongs](https://github.com/coreyhaines31/blood-strongs), with
the same behavior. There is also a Rust version, [rust-strongs](https://github.com/coreyhaines31/rust-strongs).

Give it a Strong's number such as `H430`, `h0430`, `G26` or `g0026` and it returns the entry from
James Strong's 1890 dictionaries: the lemma (Greek only, see [Limits](#limits-of-v1)), the
transliteration, the pronunciation, and Strong's derivation, definition and King James
renderings. It also finds entries whose transliteration or Greek lemma starts with a prefix.

It works with references (Strong's numbers) and dictionary entries only, and contains no Bible
text: it does not fetch, store, search or display Bible verse text, and it makes no network
calls.

## Build

You need Go 1.24 or later. There are no third-party dependencies; everything uses the Go
standard library.

```sh
go vet ./...
go test -race ./...
go build -o bin/strongs ./cmd/strongs
sh tools/smoke.sh bin/strongs
```

Or install the command with `go install github.com/coreyhaines31/go-strongs/cmd/strongs@latest`
(it then needs `--data` or `STRONGS_DATA`, see below).

## Command line

```console
$ bin/strongs H430
H430  'elohiym
  pronunciation: el-o-heem'
  derivation:    plural of 433;
  definition:    gods in the ordinary sense; but specifically used (in the plural thus, especially with the article) of the supreme God; occasionally applied by way of deference to magistrates; and sometimes as a superlative
  KJV usage:     angels, X exceeding, God (gods)(-dess, -ly), X (very) great, judges, X mighty.
  see also:      H433

$ bin/strongs G26 --json
{"query":"G26","found":true,"number":"G26","padded":"G0026","language":"greek","lemma":"ἀγάπη","transliteration":"agápē","pronunciation":"ag-ah'-pay","variants":null,"derivation":"from G25;","definition":"love, i.e. affection or benevolence; specially (plural) a love-feast","usage":"(feast of) charity(-ably), dear, love.","refs":["G25"]}

$ bin/strongs 430 --hebrew      # a bare number needs --hebrew or --greek
$ bin/strongs H1 G3056 --json   # several numbers: one JSON object per line
$ bin/strongs search agape      # prefix search on transliteration or Greek lemma
G26	ἀγάπη agápē	love, i.e. affection or benevolence; specially (plural) a love-feast
G27	ἀγαπητός agapētós	beloved
```

Numbers are case-insensitive and may have leading zeros. Options may come before or after the
numbers. Run `strongs --help` for every option.

| Exit status | Meaning |
|---|---|
| 0 | every number was found (or the search found something) |
| 1 | a number is past the end of the dictionary or one Strong left unused, or the search found nothing |
| 2 | bad usage or an invalid number such as `X1`, `H0` or a bare `430` |
| 3 | the data files could not be read |

With `--json`, numbers that were not found print an object with `"found":false`, an `error` of
`not_found`, `unused` or `invalid_number`, and a `message`. Empty text fields are `null`.

### Where the data comes from

The binary does not embed the dictionary. It reads `hebrew.tsv` and `greek.tsv` from, in order:
the directory given with `--data DIR`, the directory in `$STRONGS_DATA`, or `./data`. Running it
from the repository root therefore just works; elsewhere, pass `--data` or set `STRONGS_DATA`.

## Library

```sh
go get github.com/coreyhaines31/go-strongs
```

The package is named `strongs`:

```go
package main

import (
	"fmt"
	"log"

	strongs "github.com/coreyhaines31/go-strongs"
)

func main() {
	d, err := strongs.Load("path/to/go-strongs/data")
	if err != nil {
		log.Fatal(err)
	}
	id, err := strongs.Parse("g0026")
	if err != nil {
		log.Fatal(err) // an *strongs.InvalidNumberError
	}
	if e, status := d.Lookup(id); status == strongs.Found {
		fmt.Printf("%s %s %s: %s\n", e.ID, e.Lemma, e.Transliteration, e.Definition)
	}
	for _, e := range d.Search("logos", strongs.Greek, 5) {
		fmt.Println(e.ID.Padded())
	}
}
```

The main pieces:

- `strongs.Parse(text)` and `strongs.ParseWith(text, strongs.Hebrew)` normalize a number, or
  fail with an `*InvalidNumberError{Input, Problem}`. `id.String()` gives `H430`,
  `id.Padded()` gives `H0430`. `strongs.AnyLanguage` means no default language.
- `strongs.Load(dir)` reads the TSV files; `strongs.ParseDictionary(hebrewTSV, greekTSV)`
  builds a dictionary from text you already hold, with no file access. Malformed data fails
  with a `*DataError{File, Line, Reason}`.
- `d.Lookup(id)` returns the entry and a status: `Found`, `Unused` (G2717 and G3203 to G3302)
  or `Missing`. `d.LookupString(text, language)` parses and looks up in one call.
- `d.Search(prefix, language, limit)` returns entries whose transliteration or Greek lemma starts
  with `prefix`, ignoring case, transliteration accents, and the `'` and `` ` `` marks for aleph
  and ayin. `strongs.AnyLanguage` searches both dictionaries.
- `Entry` has `ID`, `Lemma`, `Transliteration`, `Pronunciation`, `Variants`, `Derivation`,
  `Definition`, `Usage` (the King James renderings after Strong's ":--") and `Refs`.
- The `cli` package holds the command itself (`cli.Run`) and its text and JSON formatters.

A `*Dictionary` is read-only after loading and safe for concurrent use.

## Limits of v1

- **No Hebrew script.** The public-domain Hebrew source has transliterations only, in the
  e-text's ASCII scheme (`'elohiym`), so Hebrew entries have an empty `Lemma`.
- **Strong's text only.** No Thayer, Brown-Driver-Briggs, Abbott-Smith or later expansions, and
  no word counts or verse lists.
- **Field splits follow the sources.** For Hebrew, the derivation is the text up to Strong's first
  semicolon. A few Greek entries keep their whole text in `derivation` because the source marks
  them up that way.
- **Search is prefix-only.** Greek lemmas match exactly apart from case, so `αγαπ` without accents
  does not find `ἀγάπη`; search the transliteration (`agap`) instead. There is no full-text
  search of definitions.
- **The data is read from disk.** Like blood-strongs, the binary does not embed the data files,
  so it needs the `data` directory at run time.

## Data source and license

The code is MIT licensed (see [LICENSE](LICENSE)). The data in [`data/`](data) is not: it is
Strong's public-domain text, byte-identical to the files in blood-strongs (a test checks their
SHA-256), and [`data/DATA-LICENSE.md`](data/DATA-LICENSE.md) records exactly where it came from,
how each license statement was verified, and what the conversion changed.

- Hebrew: the CrossWire SWORD module
  [StrongsHebrew](https://www.crosswire.org/ftpmirror/pub/sword/packages/rawzip/StrongsHebrew.zip)
  1.2, marked `DistributionLicense=Public Domain` ("Strong's Exhaustive Concordance by James
  Strong ... 1890 ... Public Domain -- Copy Freely").
- Greek: [`strongsgreek.xml`](https://github.com/morphgnt/strongs-dictionary-xml) 1.9 by Ulrik
  Sandborg-Petersen, released under the Creative Commons CC0 waiver; its prologue says "Public
  Domain -- Copy Freely".

`tools/convert.py` (Python 3, standard library only) regenerates the TSV files from those
downloads.

## Related

[Scholion Bible](https://scholionbible.com) is a free study Bible.

## Other Go church libraries

- [go-versification](https://github.com/coreyhaines31/go-versification): a versification mapper that converts Bible references between numbering systems
- [go-cross-references](https://github.com/coreyhaines31/go-cross-references): looks up public-domain Treasury of Scripture Knowledge cross references for a verse
- [go-lectionary](https://github.com/coreyhaines31/go-lectionary): returns the appointed readings for a date from the 1871 revision of the 1662 Book of Common Prayer Table of Lessons, as references
- [go-liturgical-calendar](https://github.com/coreyhaines31/go-liturgical-calendar): computes Western church-year dates and seasons for a given year
