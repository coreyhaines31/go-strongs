// Command strongs looks up or searches Strong's dictionary entries:
//
//	strongs H430
//	strongs G26 --json
//	strongs search agape
//
// Run strongs --help for every option.
package main

import (
	"os"

	"github.com/coreyhaines31/go-strongs/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr))
}
