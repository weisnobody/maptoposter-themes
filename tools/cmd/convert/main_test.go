package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunUsesOutputDirAndWritesConversionTable(t *testing.T) {
	root := t.TempDir()
	input := filepath.Join(root, "themes.json")
	output := filepath.Join(root, "converted")
	if err := os.WriteFile(input, []byte(`{"id":"greenSpaces","name":"Green"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if err := run([]string{"--output-dir", output, input}, &out, &errOut); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(output, "green_spaces.json")); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "green_spaces.json") || errOut.Len() != 0 {
		t.Fatalf("out=%q errOut=%q", out.String(), errOut.String())
	}
}

func TestRunSupportsDirectoriesMultipleInputsAndDryRun(t *testing.T) {
	root := t.TempDir()
	inputDir := filepath.Join(root, "inputs")
	if err := os.MkdirAll(inputDir, 0o755); err != nil {
		t.Fatal(err)
	}
	first := filepath.Join(inputDir, "first.json")
	second := filepath.Join(root, "second.json")
	if err := os.WriteFile(first, []byte(`{"id":"firstTheme","name":"First"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(second, []byte(`{"id":"secondTheme","name":"Second"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	output := filepath.Join(root, "dry-run-output")
	var out bytes.Buffer
	if err := run([]string{"--dryrun", "--output-dir", output, inputDir, second}, &out, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(output); !os.IsNotExist(err) {
		t.Fatalf("dry-run output directory status = %v", err)
	}
	for _, name := range []string{"first_theme.json", "second_theme.json"} {
		if !strings.Contains(out.String(), "would convert "+name) {
			t.Fatalf("dry-run output = %q", out.String())
		}
	}
	if !strings.Contains(out.String(), "would convert 2 theme(s)") {
		t.Fatalf("dry-run summary = %q", out.String())
	}
}

func TestRunUsageErrors(t *testing.T) {
	var errOut bytes.Buffer
	if err := run([]string{}, &bytes.Buffer{}, &errOut); !errors.Is(err, errUsage) {
		t.Fatalf("run() error = %v", err)
	}
	if !strings.Contains(errOut.String(), "Usage:") {
		t.Fatalf("run() usage = %q", errOut.String())
	}
}

func TestRunHelp(t *testing.T) {
	for _, alias := range []string{"--help", "-h"} {
		var out, errOut bytes.Buffer
		if err := run([]string{alias}, &out, &errOut); err != nil {
			t.Fatalf("run(%s) = %v", alias, err)
		}
		if !strings.Contains(errOut.String(), "--dry-run") || !strings.Contains(errOut.String(), "input.json [...]") || !strings.Contains(errOut.String(), "multiple files and/or directories") {
			t.Fatalf("help(%s) = %q", alias, errOut.String())
		}
	}
}
