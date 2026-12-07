package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"m2p-themes/internal/convert"
)

var errUsage = errors.New("usage error")

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		if errors.Is(err, errUsage) {
			os.Exit(2)
		}
		fmt.Fprintf(os.Stderr, "convert: %v\n", err)
		os.Exit(1)
	}
}

func run(args []string, out, errOut io.Writer) error {
	f := flag.NewFlagSet("convert", flag.ContinueOnError)
	f.SetOutput(errOut)
	outputDir := "themes"
	dryRun := false
	f.StringVar(&outputDir, "output-dir", outputDir, "directory for converted themes")
	f.BoolVar(&dryRun, "dry-run", false, "validate and report conversions without writing files")
	f.BoolVar(&dryRun, "dryrun", false, "validate and report conversions without writing files")
	f.Usage = func() {
		fmt.Fprintf(errOut, "Usage: %s [--output-dir output-dir] [--dry-run] input.json [...]\n", filepath.Base(os.Args[0]))

		fmt.Fprintln(errOut, "\nThe input arguments (input.json) can be a valid JSON file, a directory of such files")
		fmt.Fprintln(errOut, "  multiple files and/or directories can be provided.")
		fmt.Fprintln(errOut, "")

		fmt.Fprintln(errOut, `  --output-dir string    directory for converted themes (default "./themes/")`)
		fmt.Fprintln(errOut, "  --dryrun, --dry-run    validate and report conversions without writing files")
		fmt.Fprintln(errOut, "  --help, -h             show help")

		fmt.Fprintln(errOut, "\nConversion only works on files that we've run across.")
		//f.PrintDefaults()
	}
	if err := f.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if f.NArg() == 0 {
		f.Usage()
		return errUsage
	}
	return convert.ConvertInputs(f.Args(), outputDir, dryRun, out)
}
