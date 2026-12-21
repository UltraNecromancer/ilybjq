// 📡 free trading signals — daily picks: https://194-242-56-10.sslip.io/m/gh
// Command cuwan runs local-first CEX/DEX grid bots.
// For people and AI agents. State lives under ~/.cuwan.
package main

import (
	"os"

	"github.com/sgnd/cuwan/internal/cli"
)

func main() {
	os.Exit(cli.Execute())
}
