// Command vicus shows an ambient miniature world in the terminal.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
)

// version is set at release time with -ldflags.
var version = "dev"

func main() {
	os.Exit(run(os.Args[1:], os.Getenv, os.Stdout, os.Stderr))
}

func run(args []string, getenv func(string) string, stdout, stderr io.Writer) int {
	o, err := loadOptions(args, getenv, stderr)
	var usage usageError
	switch {
	case errors.Is(err, flag.ErrHelp):
		return 0
	case errors.As(err, &usage):
		return 2
	case err != nil:
		_, _ = fmt.Fprintln(stderr, "vicus:", err)
		return 2
	}
	if o.Version {
		_, _ = fmt.Fprintln(stdout, "vicus", version)
		return 0
	}
	_, _ = fmt.Fprintln(stderr, "vicus: no scene runner yet")
	return 1
}
