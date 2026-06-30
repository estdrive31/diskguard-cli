// Command diskguard fails when a mount exceeds a usage threshold.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/estdrive31/diskguard-cli/internal/guard"
	"github.com/estdrive31/diskguard-cli/internal/report"
)

const (
	exitOK       = 0
	exitExceeded = 1
	exitError    = 2
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("diskguard", flag.ContinueOnError)
	fs.SetOutput(stderr)
	max := fs.Float64("max", 85, "fail when used percent exceeds this value")
	asJSON := fs.Bool("json", false, "write a JSON report instead of text")
	if err := fs.Parse(args); err != nil {
		return exitError
	}
	if fs.NArg() != 1 {
		fmt.Fprintln(stderr, "usage: diskguard [--max 85] [--json] <path>")
		return exitError
	}
	if err := guard.ValidateThreshold(*max); err != nil {
		fmt.Fprintf(stderr, "diskguard: %v\n", err)
		return exitError
	}
	usage, err := guard.ReadUsage(fs.Arg(0))
	if err != nil {
		fmt.Fprintf(stderr, "diskguard: %v\n", err)
		return exitError
	}
	result, err := guard.Evaluate(usage, *max)
	if err != nil {
		fmt.Fprintf(stderr, "diskguard: %v\n", err)
		return exitError
	}
	if *asJSON {
		if err := report.Write(stdout, report.New([]guard.Result{result})); err != nil {
			fmt.Fprintf(stderr, "diskguard: %v\n", err)
			return exitError
		}
	} else {
		fmt.Fprintf(stdout, "%s: %.2f%% used (max %.2f%%)\n", result.Mount, result.UsedPct, result.MaxPct)
	}
	if result.Exceeded {
		return exitExceeded
	}
	return exitOK
}
