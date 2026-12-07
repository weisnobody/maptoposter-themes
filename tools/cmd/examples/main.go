package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"m2p-themes/internal/images"
	"m2p-themes/internal/markdown"
	"m2p-themes/internal/palette"
	"m2p-themes/internal/utilities"
)

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func run(args []string, out, errOut io.Writer) error {
	if len(args) == 0 || args[0] == "--help" || args[0] == "-h" {
		printHelp(out, "")
		return nil
	}
	command := args[0]
	if command == "help" {
		target := ""
		if len(args) > 1 {
			target = args[1]
		}
		printHelp(out, target)
		return nil
	}
	if !isCommand(command) {
		return fmt.Errorf("unknown command %q", command)
	}
	opts, positional, err := parseArgs(command, args[1:], errOut)
	if err != nil {
		return err
	}
	if opts.Help {
		printHelp(out, command)
		return nil
	}
	if opts.City == "" {
		return errors.New("--city is required")
	}
	if len(positional) > 0 {
		return fmt.Errorf("unexpected arguments: %s", strings.Join(positional, " "))
	}
	switch command {
	case "images":
		return images.Run(opts, out, errOut)
	case "markdown":
		catalog, err := utilities.Prepare(opts, errOut)
		if err != nil {
			return err
		}
		if opts.DryRun {
			fmt.Fprintf(out, "dry-run: would write %s\n", filepath.Join(opts.OutputDir, opts.MarkdownFile))
			return nil
		}
		return markdown.Run(opts, catalog, out, errOut)
	case "palettes":
		catalog, err := utilities.Prepare(opts, errOut)
		if err != nil {
			return err
		}
		if opts.DryRun {
			fmt.Fprintf(out, "dry-run: would write %s\n", filepath.Join(opts.OutputDir, opts.PalettesFile))
			return nil
		}
		return palette.Run(opts, catalog, out, errOut)
	case "all":
		if err := images.Run(opts, out, errOut); err != nil {
			return err
		}
		if opts.DryRun {
			fmt.Fprintln(out, "dry-run: would generate markdown and palettes")
			return nil
		}
		catalog, err := utilities.Prepare(opts, errOut)
		if err != nil {
			return err
		}
		if err := markdown.Run(opts, catalog, out, errOut); err != nil {
			return err
		}
		return palette.Run(opts, catalog, out, errOut)
	}
	return nil
}

func isCommand(value string) bool {
	return value == "images" || value == "markdown" || value == "palettes" || value == "all"
}

func parseArgs(command string, args []string, errOut io.Writer) (utilities.Options, []string, error) {
	opts := utilities.Options{Themes: "./themes", Images: "./images", Sources: "./sources", OutputDir: ".", PalettesFile: "palettes.html", MarkdownFile: "EXAMPLES.md"}
	f := flag.NewFlagSet(command, flag.ContinueOnError)
	f.SetOutput(errOut)
	f.StringVar(&opts.City, "city", "", "primary city")
	f.StringVar(&opts.Themes, "themes", opts.Themes, "themes directory")
	f.StringVar(&opts.Images, "images", opts.Images, "repository images directory")
	f.StringVar(&opts.Sources, "sources", opts.Sources, "source images directory")
	f.StringVar(&opts.OutputDir, "output-dir", opts.OutputDir, "generated output directory")
	f.StringVar(&opts.PalettesFile, "palettes-file", opts.PalettesFile, "palette HTML filename")
	f.StringVar(&opts.MarkdownFile, "markdown-file", opts.MarkdownFile, "Markdown filename")
	f.BoolVar(&opts.Create, "create", false, "create a missing images directory")
	f.BoolVar(&opts.JPG, "jpg", false, "write a companion JPG screenshot")
	f.BoolVar(&opts.Extended, "extended", false, "include extended palette fields")
	f.BoolVar(&opts.DryRun, "dryrun", false, "validate and report actions without changing files")
	f.BoolVar(&opts.DryRun, "dry-run", false, "validate and report actions without changing files")
	f.BoolVar(&opts.Help, "help", false, "show command help")
	f.BoolVar(&opts.Help, "h", false, "show command help")
	var dynamic dynamicFlag
	f.Var(&dynamic, "dynamic", "dynamic field list, comma-separated (repeatable)")
	if err := f.Parse(args); err != nil {
		return opts, nil, err
	}
	opts.Dynamic = dynamic.values
	return opts, f.Args(), nil
}

type dynamicFlag struct{ values []string }

func (f *dynamicFlag) String() string { return strings.Join(f.values, ",") }
func (f *dynamicFlag) Set(value string) error {
	for _, item := range strings.Split(value, ",") {
		if item = strings.TrimSpace(item); item != "" {
			f.values = append(f.values, item)
		}
	}
	return nil
}

func printHelp(w io.Writer, command string) {
	if command == "" {
		fmt.Fprintln(w, "Usage: examples <command> [flags]\n\nCommands:")
		fmt.Fprintln(w, "  palettes  Generate the palette HTML table\n  images    Validate and collect source images\n  markdown  Generate EXAMPLES.md\n  all       Run images, markdown, and palettes\n  help      Show this help or help for a command")
		fmt.Fprintln(w, "\nUse examples <command> --help for command-specific flags.")
		return
	}
	fmt.Fprintln(w, "Flags:")
	fmt.Fprintln(w, "  --city string              primary city (required)")
	fmt.Fprintln(w, "  --themes string            themes directory (default \"./themes\")")
	fmt.Fprintln(w, "  --images string            repository images directory (default \"./images\")")
	fmt.Fprintln(w, "  --sources string            source images directory (default \"./sources\")")
	fmt.Fprintln(w, "  --output-dir string        generated output directory (default \".\")")
	fmt.Fprintln(w, "  --palettes-file string     palette HTML filename (default \"palettes.html\")")
	fmt.Fprintln(w, "  --markdown-file string     Markdown filename (default \"EXAMPLES.md\")")
	fmt.Fprintln(w, "  --create                   create a missing images directory")
	fmt.Fprintln(w, "  --jpg                      write a companion JPG screenshot")
	fmt.Fprintln(w, "  --extended                 include extended palette fields")
	fmt.Fprintln(w, "  --dynamic string           dynamic field list, comma-separated (repeatable)")
	fmt.Fprintln(w, "  --dryrun, --dry-run        validate and report actions without changing files")
	fmt.Fprintln(w, "  --help, -h                 show command help")
}
