package images

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"m2p-themes/internal/utilities"
)

func Run(opts utilities.Options, out, errOut io.Writer) error {
	if _, err := os.Stat(opts.Sources); err != nil {
		return fmt.Errorf("sources directory: %w", err)
	}
	missing := false
	if st, err := os.Stat(opts.Images); err != nil {
		if !opts.Create {
			return fmt.Errorf("images directory does not exist (use --create): %w", err)
		}
		missing = true
	} else if !st.IsDir() {
		return fmt.Errorf("images path is not a directory: %s", opts.Images)
	}
	themes, err := utilities.LoadThemes(opts.Themes)
	if err != nil {
		return err
	}
	items, issues, warns := CollectSources(opts, themes)
	for _, w := range warns {
		fmt.Fprintln(errOut, "warning:", w)
	}
	if len(issues) > 0 {
		utilities.PrintSummary(errOut, issues)
		return fmt.Errorf("image source preflight failed")
	}
	if opts.DryRun {
		for _, item := range items {
			fmt.Fprintf(out, "would copy %s -> %s\n", item.Path, filepath.Join(opts.Images, item.Program, item.Quality, item.Name))
		}
		cat := prospectiveCatalog(opts, themes, items)
		issues = utilities.ValidateCatalog(cat, utilities.NormalizeCity(opts.City))
		if len(issues) > 0 {
			utilities.PrintSummary(errOut, issues)
			return fmt.Errorf("image validation failed")
		}
		fmt.Fprintf(out, "dry-run: would process %d images\n", len(items))
		return nil
	}
	if err := utilities.EnsureImageDirectories(opts.Images, missing || opts.Create); err != nil {
		return err
	}
	for _, item := range items {
		dest := filepath.Join(opts.Images, item.Program, item.Quality, item.Name)
		same, err := utilities.SameFile(item.Path, dest)
		if err != nil {
			return err
		}
		if !same {
			if err := utilities.CopyFile(item.Path, dest); err != nil {
				return err
			}
			fmt.Fprintf(out, "copied %s\n", dest)
		}
	}
	cat, err := utilities.LoadCatalog(opts.Images, themes)
	if err != nil {
		return err
	}
	issues = utilities.ValidateCatalog(cat, utilities.NormalizeCity(opts.City))
	if len(issues) > 0 {
		utilities.PrintSummary(errOut, issues)
		return fmt.Errorf("image validation failed")
	}
	fmt.Fprintf(out, "processed %d images\n", len(items))
	return nil
}

func CollectSources(opts utilities.Options, themes map[string]utilities.Theme) ([]utilities.Image, []utilities.Issue, []string) {
	var items []utilities.Image
	var issues []utilities.Issue
	var warns []string
	seen := map[string]bool{}
	cities := map[string]bool{}
	entries, err := os.ReadDir(filepath.Join(opts.Sources, "go"))
	if err != nil {
		issues = append(issues, utilities.Issue{Type: "missing_source_directory", Message: fmt.Sprintf("missing source directory: %s", filepath.Join(opts.Sources, "go"))})
	} else {
		for _, e := range entries {
			if e.IsDir() || strings.ToLower(filepath.Ext(e.Name())) != ".png" {
				continue
			}
			item, ok := utilities.ParseImage("go", "source", e.Name(), themes, cities)
			if !ok {
				issues = append(issues, utilities.Issue{Type: "invalid_source_filename", Message: "unrecognized source filename: " + filepath.Join(opts.Sources, "go", e.Name())})
				continue
			}
			cities[item.City] = true
			item.Path = filepath.Join(opts.Sources, "go", e.Name())
			item, warns = resolve(item, themes, warns, seen)
			items = append(items, item)
		}
	}
	for _, q := range []string{"web", "standard"} {
		dir := filepath.Join(opts.Sources, "python", q)
		entries, err := os.ReadDir(dir)
		if err != nil {
			issues = append(issues, utilities.Issue{Type: "missing_source_directory", Message: "missing source directory: " + dir})
			continue
		}
		for _, e := range entries {
			if e.IsDir() || strings.ToLower(filepath.Ext(e.Name())) != ".png" {
				continue
			}
			item, ok := utilities.ParseImage("python", q, e.Name(), themes, cities)
			if !ok {
				issues = append(issues, utilities.Issue{Type: "invalid_source_filename", Message: "unrecognized source filename: " + filepath.Join(dir, e.Name())})
				continue
			}
			item.Path = filepath.Join(dir, e.Name())
			item, warns = resolve(item, themes, warns, seen)
			items = append(items, item)
		}
	}
	sort.Slice(items, func(i, j int) bool { return items[i].Path < items[j].Path })
	return items, issues, warns
}
func resolve(item utilities.Image, themes map[string]utilities.Theme, warns []string, seen map[string]bool) (utilities.Image, []string) {
	original := item.Theme
	if key, ok := utilities.ResolveThemeKey(item.Theme, themes); ok {
		item.Theme = key
	} else if !seen[original] {
		warns = append(warns, "source theme not found: "+original)
		seen[original] = true
	}
	return item, warns
}
func prospectiveCatalog(opts utilities.Options, themes map[string]utilities.Theme, items []utilities.Image) utilities.Catalog {
	cat := utilities.Catalog{Themes: themes, Images: map[string]utilities.Image{}, Cities: map[string]string{}}
	if existing, err := utilities.LoadCatalog(opts.Images, themes); err == nil {
		cat = existing
	}
	for _, item := range items {
		item.Path = filepath.Join(opts.Images, item.Program, item.Quality, item.Name)
		cat.Images[utilities.ImageKey(item.City, item.Theme, item.Program, item.Quality)] = item
		cat.Cities[item.City] = item.City
	}
	return cat
}
