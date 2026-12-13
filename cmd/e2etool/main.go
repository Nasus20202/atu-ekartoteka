// Command e2etool gives the E2E suite and operators what they used to import
// from the server code. It is not part of the production image.
package main

import (
	"fmt"
	"io"
	"os"
	"sort"
	"strings"

	"github.com/nasus20202/atu-ekartoteka/internal/e2etool/cronclaims"
	"github.com/nasus20202/atu-ekartoteka/internal/e2etool/emailpreview"
	"github.com/nasus20202/atu-ekartoteka/internal/e2etool/settlementsamples"
	"github.com/nasus20202/atu-ekartoteka/internal/e2etool/settlementsparse"
)

const usageExitCode = 2

type command func(args []string, stdout io.Writer) error

var commands = map[string]command{
	"cron":               cronclaims.Run,
	"email-preview":      emailpreview.Run,
	"settlement-samples": settlementsamples.Run,
	"settlements-parse":  settlementsparse.Run,
}

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(usageExitCode)
	}
	run, known := commands[os.Args[1]]
	if !known {
		usage()
		os.Exit(usageExitCode)
	}
	if err := run(os.Args[2:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func usage() {
	names := make([]string, 0, len(commands))
	for name := range commands {
		names = append(names, name)
	}
	sort.Strings(names)
	fmt.Fprintf(os.Stderr, "usage: e2etool <%s> [arguments]\n", strings.Join(names, "|"))
}
