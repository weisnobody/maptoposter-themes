package utilities

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
}

func testThemes(t *testing.T, dir string) map[string]Theme {
	t.Helper()
	writeFile(t, filepath.Join(dir, "dark.json"), `{"name":"Dark - Dimmed","description":"A dark theme"}`)
	writeFile(t, filepath.Join(dir, "light.json"), `{"name":"Light","description":"A light theme"}`)
	return map[string]Theme{
		"dark":  {Key: "dark", File: "dark.json", Name: "Dark - Dimmed", Description: "A dark theme"},
		"light": {Key: "light", File: "light.json", Name: "Light", Description: "A light theme"},
	}
}

func TestFilenameAndCityNormalization(t *testing.T) {
	if got := NormalizeCity("City of Orange, CA"); got != "city_of_orange-ca" {
		t.Fatalf("NormalizeCity = %q", got)
	}
	if got := FilenameForName("Grand Prix Dark - Dimmed"); got != "grand_prix_dark_dimmed" {
		t.Fatalf("FilenameForName = %q", got)
	}
}

func TestEnsureImageDirectoriesDoesNotCreateMissingParents(t *testing.T) {
	root := filepath.Join(t.TempDir(), "missing", "images")
	if err := EnsureImageDirectories(root, true); err == nil {
		t.Fatal("expected missing parent error")
	}
	if _, err := os.Stat(filepath.Dir(root)); !os.IsNotExist(err) {
		t.Fatalf("created a parent directory: %v", err)
	}
}

func TestResolveThemeAlias(t *testing.T) {
	themes := map[string]Theme{"grand_prix_dimmed": {Key: "grand_prix_dimmed", Name: "Grand Prix Dark - Dimmed"}}
	if got, ok := ResolveThemeKey("grand_prix_dark_dimmed", themes); !ok || got != "grand_prix_dimmed" {
		t.Fatalf("ResolveThemeKey = %q, %v", got, ok)
	}
}

func TestLoadThemesAndThemeKeys(t *testing.T) {
	dir := t.TempDir()
	if _, err := LoadThemes(filepath.Join(dir, "missing")); err == nil {
		t.Fatal("expected missing directory error")
	}
	if err := os.Mkdir(filepath.Join(dir, "empty"), 0755); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadThemes(filepath.Join(dir, "empty")); err == nil {
		t.Fatal("expected empty themes error")
	}
	writeFile(t, filepath.Join(dir, "themes", "readme.txt"), "ignored")
	if err := os.Mkdir(filepath.Join(dir, "themes", "nested"), 0755); err != nil {
		t.Fatal(err)
	}
	themes := testThemes(t, filepath.Join(dir, "themes"))
	got, err := LoadThemes(filepath.Join(dir, "themes"))
	if err != nil || len(got) != 2 || got["dark"].Description != "A dark theme" {
		t.Fatalf("LoadThemes = %#v, %v", got, err)
	}
	if got := ThemeKeys(themes); strings.Join(got, ",") != "dark,light" {
		t.Fatalf("ThemeKeys = %v", got)
	}
	writeFile(t, filepath.Join(dir, "bad", "broken.json"), "{")
	if _, err := LoadThemes(filepath.Join(dir, "bad")); err == nil {
		t.Fatal("expected malformed JSON error")
	}
}

func TestNormalizationAndParsingVariants(t *testing.T) {
	for input, want := range map[string]string{" New York, NY ": "new_york-ny", "O'Fallon": "ofallon", "a-_b": "a-b"} {
		if got := NormalizeCity(input); got != want {
			t.Errorf("NormalizeCity(%q) = %q", input, got)
		}
	}
	if got := SanitizeFilename("a--b & c___d"); got != "ab  c_d" {
		t.Fatalf("SanitizeFilename = %q", got)
	}
	themes := map[string]Theme{"grand_prix": {Key: "grand_prix", Name: "Grand Prix"}}
	known := map[string]bool{"new_york": true}
	cases := []struct{ program, quality, name, city, theme, q string }{
		{"go", "source", "new_york-grand_prix-10000d-8w-8h-72q-example.png", "new_york", "grand_prix", "web"},
		{"go", "source", "new_york-grand_prix-10000d-8w-8h-300q-20261204_160701.png", "new_york", "grand_prix", "standard"},
		{"python", "web", "new_york_grand_prix_20261204_160701.png", "new_york", "grand_prix", "web"},
		{"python", "standard", "new_york_grand_prix_example.png", "new_york", "grand_prix", "standard"},
	}
	for _, tc := range cases {
		got, ok := ParseImage(tc.program, tc.quality, tc.name, themes, known)
		if !ok || got.City != tc.city || got.Theme != tc.theme || got.Quality != tc.q || !strings.Contains(got.Name, "example") {
			t.Errorf("ParseImage(%q) = %#v, %v", tc.name, got, ok)
		}
	}
	if _, ok := ParseImage("go", "source", "not-an-image.png", themes, known); ok {
		t.Fatal("invalid Go filename accepted")
	}
	if _, ok := ParseImage("python", "web", "new_york_unknown_20261204_160701.png", themes, map[string]bool{}); ok {
		t.Fatal("invalid Python filename accepted")
	}
	if ImageKey("a", "b", "c", "d") != "a\x00b\x00c\x00d" {
		t.Fatal("unexpected image key")
	}
}

func TestCatalogAndValidation(t *testing.T) {
	dir := t.TempDir()
	themes := testThemes(t, dir)
	images := filepath.Join(dir, "images")
	for _, p := range []string{"go/web", "go/standard", "python/web", "python/standard"} {
		if err := os.MkdirAll(filepath.Join(images, p), 0755); err != nil {
			t.Fatal(err)
		}
	}
	writeFile(t, filepath.Join(images, "go/web", "copenhagen-dark-10000d-8w-8h-72q-example.png"), "x")
	writeFile(t, filepath.Join(images, "go/standard", "invalid.txt"), "x")
	cat, err := LoadCatalog(images, themes)
	if err != nil {
		t.Fatal(err)
	}
	if len(cat.Images) != 1 {
		t.Fatalf("catalog images = %d", len(cat.Images))
	}
	issues := ValidateCatalog(cat, "copenhagen")
	if len(issues) != 7 {
		t.Fatalf("issues = %d, %#v", len(issues), issues)
	}
	var out bytes.Buffer
	PrintSummary(&out, []Issue{{Type: "z", Message: "z"}, {Type: "a", City: "london", Message: "a"}, {Type: "a", City: "london", Message: "a2"}})
	text := out.String()
	if !strings.Contains(text, "z: (unknown)=1") || !strings.Contains(text, "a: london=2") {
		t.Fatalf("summary grouping missing: %s", text)
	}
}

func TestFileAndPathHelpers(t *testing.T) {
	dir := t.TempDir()
	a, b := filepath.Join(dir, "a"), filepath.Join(dir, "b")
	writeFile(t, a, "same")
	writeFile(t, b, "same")
	if same, err := SameFile(a, b); err != nil || !same {
		t.Fatalf("SameFile equal = %v, %v", same, err)
	}
	writeFile(t, b, "different")
	if same, err := SameFile(a, b); err != nil || same {
		t.Fatalf("SameFile different = %v, %v", same, err)
	}
	if same, err := SameFile(a, filepath.Join(dir, "missing")); err != nil || same {
		t.Fatalf("SameFile missing = %v, %v", same, err)
	}
	destination := filepath.Join(dir, "destination")
	if err := CopyFile(a, destination); err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(destination); err != nil || string(data) != "same" {
		t.Fatalf("CopyFile result = %q, %v", data, err)
	}
	dest := filepath.Join(dir, "sub", "copy")
	if err := CopyFile(a, dest); err == nil {
		t.Fatal("expected copy failure for missing parent")
	}
	if got := RelativePath(filepath.Join(dir, "out", "x.md"), filepath.Join(dir, "out", "img.png")); got != "img.png" {
		t.Fatal(got)
	}
	if got := RelativePath(filepath.Join(dir, "out", "x.md"), filepath.Join(dir, "img.png")); got != "../img.png" {
		t.Fatal(got)
	}
	if RelativePath(a, "") != "" {
		t.Fatal("empty target should remain empty")
	}
	if err := RequireDirectory(filepath.Join(dir, "missing"), "output"); err == nil {
		t.Fatal("expected missing directory")
	}
	file := filepath.Join(dir, "file")
	writeFile(t, file, "x")
	if err := RequireDirectory(file, "output"); err == nil {
		t.Fatal("expected file error")
	}
}

func TestEnsureImageDirectories(t *testing.T) {
	dir := t.TempDir()
	root := filepath.Join(dir, "images")
	if err := EnsureImageDirectories(root, false); err == nil {
		t.Fatal("expected missing root error")
	}
	if err := EnsureImageDirectories(root, true); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{"go/web", "go/standard", "python/web", "python/standard"} {
		if _, err := os.Stat(filepath.Join(root, p)); err != nil {
			t.Fatal(err)
		}
	}
	bad := filepath.Join(dir, "bad")
	writeFile(t, filepath.Join(bad, "go"), "not a directory")
	if err := EnsureImageDirectories(bad, false); err == nil {
		t.Fatal("expected required directory error")
	}
}

func TestValidateAndPrintSummary(t *testing.T) {
	cat := Catalog{Themes: map[string]Theme{"theme": {Key: "theme"}}, Images: map[string]Image{ImageKey("london", "theme", "python", "web"): {}}, Cities: map[string]string{"london": "london"}}
	issues := ValidateCatalog(cat, "copenhagen")
	var out bytes.Buffer
	PrintSummary(&out, issues)
	text := out.String()
	if !strings.Contains(text, "incomplete image set: london theme (missing: python: standard, go: web, standard)") {
		t.Fatalf("details missing: %s", text)
	}
	if strings.Index(text, "summary:") < strings.Index(text, "incomplete image set") {
		t.Fatalf("summary printed before details: %s", text)
	}
}
