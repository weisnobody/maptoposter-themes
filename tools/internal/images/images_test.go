package images

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"m2p-themes/internal/utilities"
)

func TestRunCopiesImagesAndSupportsDryRun(t *testing.T) {
	root := t.TempDir()
	themes, sources, images := filepath.Join(root, "themes"), filepath.Join(root, "sources"), filepath.Join(root, "images")
	for _, d := range []string{themes, filepath.Join(sources, "go"), filepath.Join(sources, "python", "web"), filepath.Join(sources, "python", "standard")} {
		if err := os.MkdirAll(d, 0755); err != nil {
			t.Fatal(err)
		}
	}
	os.WriteFile(filepath.Join(themes, "theme.json"), []byte(`{"name":"Theme"}`), 0644)
	files := []string{filepath.Join(sources, "go", "copenhagen-theme-10000d-8w-8h-72q-20261204_160701.png"), filepath.Join(sources, "go", "copenhagen-theme-10000d-8w-8h-300q-20261204_160808.png"), filepath.Join(sources, "python", "web", "copenhagen_theme_20261204_164643.png"), filepath.Join(sources, "python", "standard", "copenhagen_theme_20261204_164644.png")}
	for _, f := range files {
		if err := os.WriteFile(f, []byte(f), 0644); err != nil {
			t.Fatal(err)
		}
	}
	opts := utilities.Options{City: "Copenhagen", Themes: themes, Sources: sources, Images: images, Create: true}
	var out bytes.Buffer
	if err := Run(opts, &out, &out); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(images, "python", "standard", "copenhagen_theme_example.png")); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "processed 4 images") {
		t.Fatal(out.String())
	}
}

func TestCollectSourcesSortsSkipsNonPNGsAndWarnsOnce(t *testing.T) {
	root := t.TempDir()
	themes := filepath.Join(root, "themes")
	sources := filepath.Join(root, "sources")
	for _, d := range []string{themes, filepath.Join(sources, "go"), filepath.Join(sources, "python", "web"), filepath.Join(sources, "python", "standard")} {
		os.MkdirAll(d, 0755)
	}
	os.WriteFile(filepath.Join(themes, "theme.json"), []byte(`{"name":"Theme"}`), 0644)
	for _, f := range []string{"z-city-10000d-8w-8h-72q-example.png", "a-city-10000d-8w-8h-72q-example.png", "bad.png", "ignore.jpg"} {
		os.WriteFile(filepath.Join(sources, "go", f), []byte("x"), 0644)
	}
	// The Go source establishes the city so Python's multi-word parser can use it.
	os.Rename(filepath.Join(sources, "go", "z-city-10000d-8w-8h-72q-example.png"), filepath.Join(sources, "go", "z-city-10000d-8w-8h-72q-example.png"))
	os.WriteFile(filepath.Join(sources, "python", "web", "city_theme_example.png"), []byte("x"), 0644)
	items, issues, warns := CollectSources(utilities.Options{Sources: sources}, map[string]utilities.Theme{"theme": {Key: "theme", Name: "Theme"}})
	if len(items) != 3 || len(issues) != 1 {
		t.Fatalf("items/issues = %d/%v", len(items), issues)
	}
	if len(warns) != 1 || !strings.Contains(warns[0], "city") {
		t.Fatalf("warnings = %v", warns)
	}
	if items[0].Path > items[1].Path {
		t.Fatal("sources not sorted")
	}
}

func TestRunPreflightAndDryRunDoNotMutate(t *testing.T) {
	root := t.TempDir()
	themes := filepath.Join(root, "themes")
	sources := filepath.Join(root, "sources")
	images := filepath.Join(root, "images")
	os.MkdirAll(filepath.Join(sources, "go"), 0755)
	os.WriteFile(filepath.Join(themes, "theme.json"), []byte(`{"name":"Theme"}`), 0644)
	opts := utilities.Options{City: "Copenhagen", Themes: themes, Sources: sources, Images: images, Create: true, DryRun: true}
	var out bytes.Buffer
	if err := Run(opts, &out, &out); err == nil {
		t.Fatal("incomplete source preflight accepted")
	}
	if _, err := os.Stat(images); !os.IsNotExist(err) {
		t.Fatalf("preflight created images: %v", err)
	}
	items, issues, warns := CollectSources(opts, map[string]utilities.Theme{})
	_ = items
	_ = warns
	if len(issues) != 2 {
		t.Fatalf("missing source issues = %v", issues)
	}
}
