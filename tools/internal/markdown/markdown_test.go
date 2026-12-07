package markdown

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"m2p-themes/internal/utilities"
)

func markdownCatalog() utilities.Catalog {
	themes := map[string]utilities.Theme{"dark": {Key: "dark", File: "dark.json", Name: "Dark", Description: "Dark description"}, "light": {Key: "light", File: "light.json", Name: "Light", Description: "Light description"}}
	images := map[string]utilities.Image{}
	for _, theme := range []string{"dark", "light"} {
		for _, program := range []string{"python", "go"} {
			for _, quality := range []string{"web", "standard"} {
				images[utilities.ImageKey("copenhagen", theme, program, quality)] = utilities.Image{City: "copenhagen", Theme: theme, Program: program, Quality: quality, Path: filepath.Join("images", program, quality, theme+".png")}
			}
		}
	}
	return utilities.Catalog{Themes: themes, Images: images}
}

func TestRunMarkdownWritesDeterministicContent(t *testing.T) {
	root := t.TempDir()
	themes := filepath.Join(root, "themes")
	output := filepath.Join(root, "out")
	os.MkdirAll(themes, 0755)
	os.MkdirAll(output, 0755)
	for _, name := range []string{"dark.json", "light.json"} {
		if err := os.WriteFile(filepath.Join(themes, name), []byte(`{"name":"`+strings.TrimSuffix(name, ".json")+`"}`), 0644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.MkdirAll(filepath.Join(root, "tools", "scripts"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "tools", "scripts", "generate.sh"), []byte("create_map_poster.py --city Copenhagen \\\n  --theme dark\ngomaptoposter -city Copenhagen --theme dark\n"), 0644); err != nil {
		t.Fatal(err)
	}
	opts := utilities.Options{City: "Copenhagen", Themes: themes, OutputDir: output, MarkdownFile: "EXAMPLES.md"}
	cat := markdownCatalog()
	cat.Cities = map[string]string{"amsterdam": "amsterdam", "london": "london"}
	for _, city := range []string{"london", "amsterdam"} {
		for _, program := range []string{"python", "go"} {
			cat.Images[utilities.ImageKey(city, "dark", program, "standard")] = utilities.Image{
				City: city, Theme: "dark", Program: program, Quality: "standard",
				Path: filepath.Join("images", program, "standard", city+"-dark.png"),
			}
		}
	}
	for key, image := range cat.Images {
		image.Path = filepath.Join(root, image.Path)
		cat.Images[key] = image
	}
	var out bytes.Buffer
	if err := Run(opts, cat, &out, &out); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(output, "EXAMPLES.md"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	for _, want := range []string{"Dark description", "dark.json", "../images/python/standard/dark.png", "create_map_poster.py", "gomaptoposter", "Updated:"} {
		if !strings.Contains(text, want) {
			t.Errorf("markdown missing %q", want)
		}
	}
	for _, want := range []string{
		"* Amsterdam: [Python](../images/python/standard/amsterdam-dark.png) \\| [Go](../images/go/standard/amsterdam-dark.png)",
		"* London: [Python](../images/python/standard/london-dark.png) \\| [Go](../images/go/standard/london-dark.png)",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("markdown missing additional-city bullet %q", want)
		}
	}
	if strings.Index(text, "* Amsterdam:") > strings.Index(text, "* London:") {
		t.Fatal("additional cities are not sorted")
	}
	if strings.Index(text, "* Copenhagen:") > strings.Index(text, "* Amsterdam:") {
		t.Fatal("additional-city bullets are not after primary city")
	}
	if strings.Index(text, "dark.json") > strings.Index(text, "light.json") {
		t.Fatal("theme rows are not sorted")
	}
}

func TestRunMarkdownDryRunAndMissingOutput(t *testing.T) {
	root := t.TempDir()
	opts := utilities.Options{City: "Copenhagen", OutputDir: filepath.Join(root, "missing"), MarkdownFile: "x.md", DryRun: true}
	if err := Run(opts, markdownCatalog(), &bytes.Buffer{}, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(opts.OutputDir); !os.IsNotExist(err) {
		t.Fatal("dry-run created output directory")
	}
	opts.DryRun = false
	if err := Run(opts, markdownCatalog(), &bytes.Buffer{}, &bytes.Buffer{}); err == nil {
		t.Fatal("missing output accepted")
	}
}
