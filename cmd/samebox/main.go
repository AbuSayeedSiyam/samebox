// Command samebox is a local-first development environment comparison
// tool. It captures environment fingerprints, compares snapshots, ranks
// compatibility risks, and generates portable diagnostic reports.
package main

import (
	"os"

	"github.com/AbuSayeedSiyam/samebox/internal/cli"
)

func main() {
	// Colors are for humans reading a terminal, not for files and pipes.
	// Disabled when: NO_COLOR is set (https://no-color.org/), TERM is dumb,
	// or stdout is not an interactive terminal (piped, redirected, CI logs).
	noColor := os.Getenv("NO_COLOR") != "" ||
		os.Getenv("TERM") == "dumb" ||
		!cli.StdoutIsInteractive()

	code := cli.Run(cli.Config{
		Args:    os.Args[1:],
		Stdout:  os.Stdout,
		Stderr:  os.Stderr,
		NoColor: noColor,
	})
	os.Exit(code)
}
