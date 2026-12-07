package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseArgsDefaultsAndFlags(t *testing.T) {
	opts, positional, err := parseArgs("images", []string{"--city", "Paris", "--extended", "--dynamic", "foo, bar", "--dynamic", "baz", "--dry-run", "--jpg", "extra"}, &bytes.Buffer{})
	if err != nil {
		t.Fatal(err)
	}
	if opts.City != "Paris" || opts.Themes != "./themes" || opts.Images != "./images" || opts.Sources != "./sources" || opts.OutputDir != "." || opts.PalettesFile != "palettes.html" || opts.MarkdownFile != "EXAMPLES.md" {
		t.Fatalf("defaults not preserved: %#v", opts)
	}
	if !opts.Extended || !opts.DryRun || !opts.JPG || strings.Join(opts.Dynamic, ",") != "foo,bar,baz" || len(positional) != 1 {
		t.Fatalf("flags = %#v, positional = %v", opts, positional)
	}
	if opts, _, err := parseArgs("images", []string{"--help"}, &bytes.Buffer{}); err != nil || !opts.Help {
		t.Fatalf("help = %#v, %v", opts, err)
	}
}

func TestRunHelpAndValidation(t *testing.T) {
	for _, args := range [][]string{{}, {"--help"}, {"-h"}, {"help"}, {"help", "images"}, {"images", "--help"}} {
		var out bytes.Buffer
		if err := run(args, &out, &bytes.Buffer{}); err != nil || !strings.Contains(out.String(), "Flags:") && len(args) > 1 {
			t.Errorf("run(%v) = %v, %q", args, err, out.String())
		}
	}
	if err := run([]string{"wat"}, &bytes.Buffer{}, &bytes.Buffer{}); err == nil {
		t.Fatal("unknown command accepted")
	}
	if err := run([]string{"images"}, &bytes.Buffer{}, &bytes.Buffer{}); err == nil || !strings.Contains(err.Error(), "--city") {
		t.Fatalf("missing city = %v", err)
	}
	if err := run([]string{"images", "--city", "Paris", "extra"}, &bytes.Buffer{}, &bytes.Buffer{}); err == nil || !strings.Contains(err.Error(), "unexpected arguments") {
		t.Fatalf("positional = %v", err)
	}
	if err := run([]string{"images", "--help"}, &bytes.Buffer{}, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
}

func fixture(t *testing.T) (themes, sources, images, output string) {
	t.Helper()
	root := t.TempDir()
	themes, sources, images, output = filepath.Join(root, "themes"), filepath.Join(root, "sources"), filepath.Join(root, "images"), filepath.Join(root, "output")
	for _, d := range []string{themes, filepath.Join(sources, "go"), filepath.Join(sources, "python", "web"), filepath.Join(sources, "python", "standard"), output} {
		if err := os.MkdirAll(d, 0755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(themes, "theme.json"), []byte(`{"name":"Theme","description":"Description"}`), 0644); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"copenhagen-theme-10000d-8w-8h-72q-20261204_160701.png", "copenhagen-theme-10000d-8w-8h-300q-20261204_160808.png"} {
		if err := os.WriteFile(filepath.Join(sources, "go", f), []byte(f), 0644); err != nil {
			t.Fatal(err)
		}
	}
	for _, q := range []string{"web", "standard"} {
		f := "copenhagen_theme_20261204_164643.png"
		if err := os.WriteFile(filepath.Join(sources, "python", q, f), []byte(f), 0644); err != nil {
			t.Fatal(err)
		}
	}
	return
}

func TestRunAllAndDryRun(t *testing.T) {
	themes, sources, images, output := fixture(t)
	args := []string{"all", "--city", "Copenhagen", "--themes", themes, "--sources", sources, "--images", images, "--output-dir", output, "--create"}
	var out bytes.Buffer
	if err := run(args, &out, &out); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"EXAMPLES.md", "palettes.html"} {
		if _, err := os.Stat(filepath.Join(output, name)); err != nil {
			t.Fatal(err)
		}
	}
	if !strings.Contains(out.String(), "processed 4 images") || !strings.Contains(out.String(), "Wrote 1 palettes") {
		t.Fatalf("output = %s", out.String())
	}
	root := t.TempDir()
	themes, sources, images, output = filepath.Join(root, "themes"), filepath.Join(root, "sources"), filepath.Join(root, "images"), filepath.Join(root, "out")
	os.MkdirAll(themes, 0755)
	os.MkdirAll(filepath.Join(sources, "go"), 0755)
	os.WriteFile(filepath.Join(themes, "theme.json"), []byte(`{"name":"Theme"}`), 0644)
	var dry bytes.Buffer
	err := run([]string{"all", "--city", "Copenhagen", "--themes", themes, "--sources", sources, "--images", images, "--output-dir", output, "--dryrun"}, &dry, &dry)
	if err == nil {
		t.Fatal("expected dry-run preflight failure with incomplete sources")
	}
	if _, statErr := os.Stat(images); !os.IsNotExist(statErr) {
		t.Fatalf("dry-run created images: %v", statErr)
	}
}
