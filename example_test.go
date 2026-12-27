package strongs_test

import (
	"fmt"
	"log"

	strongs "github.com/coreyhaines31/go-strongs"
)

func Example() {
	d, err := strongs.Load("data")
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
	// Output:
	// G26 ἀγάπη agápē: love, i.e. affection or benevolence; specially (plural) a love-feast
	// G3056
}
