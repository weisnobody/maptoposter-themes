package markdown

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"m2p-themes/internal/utilities"
)

func Run(opts utilities.Options, cat utilities.Catalog, out, errOut io.Writer) error {
	if opts.DryRun {
		return nil
	}
	path := filepath.Join(opts.OutputDir, opts.MarkdownFile)
	if err := utilities.RequireDirectory(opts.OutputDir, "output"); err != nil {
		return err
	}
	primary := utilities.NormalizeCity(opts.City)
	var b strings.Builder
	b.WriteString(`<style scoped>
table {
  font-size: .9em;
}
</style>
# Example Posters From Themes #\n\nExamples of poster outputs for the themes in this collection

## Examples

Images shown in this table are low quality versions. Click the image for a standard quality version

| maptoposter | gomaptoposter | Details |
|-------------|---------------|---------|
`)
	for _, k := range utilities.ThemeKeys(cat.Themes) {
		t := cat.Themes[k]
		py := cat.Images[utilities.ImageKey(primary, k, "python", "web")]
		goi := cat.Images[utilities.ImageKey(primary, k, "go", "web")]
		pstd := cat.Images[utilities.ImageKey(primary, k, "python", "standard")]
		gstd := cat.Images[utilities.ImageKey(primary, k, "go", "standard")]
		var additional strings.Builder
		for _, city := range additionalCities(cat, primary, k) {
			python := cat.Images[utilities.ImageKey(city, k, "python", "standard")]
			goImage := cat.Images[utilities.ImageKey(city, k, "go", "standard")]
			fmt.Fprintf(&additional, "<br>* %s: [Python](%s) \\| [Go](%s)", displayCity(city), utilities.RelativePath(path, python.Path), utilities.RelativePath(path, goImage.Path))
		}
		fmt.Fprintf(
			&b,
			"| [![%s](%s)](%s) | [![%s](%s)](%s) | * Theme: %s<br>* Theme File: [%s](%s)<br>* Description: %s<br>* %s: [Python](%s) \\| [Go](%s)%s |\n",
			opts.City,
			utilities.RelativePath(path, py.Path),
			utilities.RelativePath(path, pstd.Path),
			opts.City,
			utilities.RelativePath(path, goi.Path),
			utilities.RelativePath(path, gstd.Path),
			t.Name,
			t.File,
			utilities.RelativePath(path, filepath.Join(opts.Themes, t.File)),
			t.Description,
			opts.City,
			utilities.RelativePath(path, pstd.Path),
			utilities.RelativePath(path, gstd.Path),
			additional.String(),
		)
	}
	py, goes := generateCommands(opts)
	b.WriteString("\n## Notes ##\n\nPrograms used to create posters:\n\n" +
		"* [maptoposter fork](https://github.com/weisnobody/maptoposter) of [maptoposter](https://github.com/originalankur/maptoposter)\n")
	for _, c := range py {
		fmt.Fprintf(&b, "  - `%s`\n", c)
	}

	b.WriteString("* [gomaptoposter fork](https://github.com/weisnobody/gomaptoposter) of [gomaptoposter](https://github.com/langhorst/gomaptoposter)\n")

	for _, c := range goes {
		fmt.Fprintf(&b, "  - `%s`\n", c)
	}

	fmt.Fprintf(&b, `* Updated: %s\n`, time.Now().Format("2006/01/02 15:04:05 MST"))

	return os.WriteFile(path, []byte(b.String()), 0644)
}

func additionalCities(cat utilities.Catalog, primary, theme string) []string {
	seen := map[string]bool{}
	for city := range cat.Cities {
		seen[city] = true
	}
	for _, image := range cat.Images {
		if image.Theme == theme {
			seen[image.City] = true
		}
	}
	cities := make([]string, 0, len(seen))
	for city := range seen {
		if city == primary {
			continue
		}
		python := cat.Images[utilities.ImageKey(city, theme, "python", "standard")]
		goImage := cat.Images[utilities.ImageKey(city, theme, "go", "standard")]
		if python.Path == "" && goImage.Path == "" {
			continue
		}
		cities = append(cities, city)
	}
	sort.Strings(cities)
	return cities
}

func displayCity(city string) string {
	words := strings.Split(strings.ReplaceAll(city, "_", " "), " ")
	for i, word := range words {
		parts := strings.Split(word, "-")
		for j, part := range parts {
			if part == "" {
				continue
			}
			runes := []rune(part)
			runes[0] = []rune(strings.ToUpper(string(runes[0])))[0]
			parts[j] = string(runes)
		}
		words[i] = strings.Join(parts, "-")
	}
	return strings.Join(words, " ")
}

func generateCommands(opts utilities.Options) (python, goCommands []string) {
	for _, path := range []string{filepath.Join("tools", "scripts", "generate.sh"), filepath.Join(filepath.Dir(opts.Themes), "tools", "scripts", "generate.sh")} {

		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		for _, line := range strings.Split(string(data), "\n") {
			line = strings.TrimSpace(strings.TrimSuffix(line, "\\"))
			if strings.Contains(line, "create_map_poster.py") {
				python = append(python, line)
			}
			if strings.Contains(line, "gomaptoposter") || strings.Contains(line, "go run .") {
				if strings.Contains(line, "-city") {
					goCommands = append(goCommands, line)
				}
			}
		}
		break
	}
	return
}
