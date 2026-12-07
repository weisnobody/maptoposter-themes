package utilities

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

type Options struct {
	City, Themes, Images, Sources, OutputDir, PalettesFile, MarkdownFile string
	Create, JPG, Extended, DryRun, Help                                  bool
	Dynamic                                                              []string
}
type Theme struct{ Key, File, Name, Description string }
type Image struct{ Program, Quality, City, Theme, Name, Path string }
type Catalog struct {
	Themes map[string]Theme
	Images map[string]Image
	Cities map[string]string
}
type Issue struct{ Type, City, Message string }

var goPattern = regexp.MustCompile(`^(.+)-([^-]+)-([0-9]+d)-([0-9]+w)-([0-9]+h)-(72q|300q)-([0-9]{8}_[0-9]{6}|example)\.png$`)
var pyPattern = regexp.MustCompile(`^(.+)_([0-9]{8}_[0-9]{6}|example)\.png$`)

func LoadThemes(dir string) (map[string]Theme, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	out := map[string]Theme{}
	for _, e := range entries {
		if e.IsDir() || filepath.Ext(e.Name()) != ".json" {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			return nil, err
		}
		var raw struct{ Name, Description string }
		if err = json.Unmarshal(data, &raw); err != nil {
			return nil, fmt.Errorf("%s: invalid JSON: %w", e.Name(), err)
		}
		key := strings.TrimSuffix(e.Name(), ".json")
		out[key] = Theme{key, e.Name(), raw.Name, raw.Description}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no .json themes found in %s", dir)
	}
	return out, nil
}
func NormalizeCity(v string) string {
	v = strings.ToLower(strings.TrimSpace(v))
	v = strings.ReplaceAll(v, " ", "_")
	v = strings.ReplaceAll(v, ",", "-")
	v = strings.ReplaceAll(v, "'", "")
	return strings.ReplaceAll(v, "-_", "-")
}
func FilenameForName(name string) string {
	return SanitizeFilename(strings.ReplaceAll(strings.ToLower(name), " ", "_"))
}
func SanitizeFilename(filename string) string {
	filename = strings.NewReplacer("-", "", "&", "").Replace(filename)
	for strings.Contains(filename, "__") {
		filename = strings.ReplaceAll(filename, "__", "_")
	}
	return filename
}
func ThemeKeys(m map[string]Theme) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
func ResolveThemeKey(key string, themes map[string]Theme) (string, bool) {
	if _, ok := themes[key]; ok {
		return key, true
	}
	for _, k := range ThemeKeys(themes) {
		if FilenameForName(themes[k].Name) == key {
			return k, true
		}
	}
	return key, false
}
func QualityFromMarker(v string) string {
	if v == "72q" {
		return "web"
	}
	return "standard"
}
func ParseImage(program, quality, name string, themes map[string]Theme, knownCities map[string]bool) (Image, bool) {
	if program == "go" {
		m := goPattern.FindStringSubmatch(name)
		if m == nil {
			return Image{}, false
		}
		return Image{"go", QualityFromMarker(m[6]), m[1], m[2], strings.Replace(name, m[7], "example", 1), ""}, true
	}
	m := pyPattern.FindStringSubmatch(name)
	if m == nil {
		return Image{}, false
	}
	base, suffix := m[1], "_"+m[2]
	for city := range knownCities {
		if strings.HasPrefix(base, city+"_") {
			theme := strings.TrimPrefix(base, city+"_")
			if theme != "" {
				return Image{"python", quality, city, theme, strings.Replace(name, m[2], "example", 1), ""}, true
			}
		}
	}
	for theme := range themes {
		marker := "_" + theme
		if strings.HasSuffix(base, marker) || strings.HasSuffix(base, marker+suffix) {
			city := strings.TrimSuffix(strings.TrimSuffix(base, marker), suffix)
			if city != "" {
				return Image{"python", quality, city, theme, strings.Replace(name, m[2], "example", 1), ""}, true
			}
		}
	}
	return Image{}, false
}
func ImageKey(city, theme, program, quality string) string {
	return strings.Join([]string{city, theme, program, quality}, "\x00")
}
func LoadCatalog(imagesDir string, themes map[string]Theme) (Catalog, error) {
	cat := Catalog{Themes: themes, Images: map[string]Image{}, Cities: map[string]string{}}
	known := map[string]bool{}
	for _, p := range []string{"go", "python"} {
		for _, q := range []string{"web", "standard"} {
			dir := filepath.Join(imagesDir, p, q)
			entries, err := os.ReadDir(dir)
			if err != nil {
				return cat, fmt.Errorf("scan %s: %w", dir, err)
			}
			for _, e := range entries {
				if e.IsDir() {
					continue
				}
				item, ok := ParseImage(p, q, e.Name(), themes, known)
				if !ok {
					continue
				}
				if resolved, found := ResolveThemeKey(item.Theme, themes); found {
					item.Theme = resolved
				}
				item.Path = filepath.Join(dir, e.Name())
				cat.Images[ImageKey(item.City, item.Theme, p, q)] = item
				cat.Cities[item.City] = item.City
				known[item.City] = true
			}
		}
	}
	return cat, nil
}

func Prepare(opts Options, errOut io.Writer) (Catalog, error) {
	themes, err := LoadThemes(opts.Themes)
	if err != nil {
		return Catalog{}, err
	}
	cat, err := LoadCatalog(opts.Images, themes)
	if err != nil {
		return Catalog{}, err
	}
	issues := ValidateCatalog(cat, NormalizeCity(opts.City))
	if len(issues) > 0 {
		PrintSummary(errOut, issues)
		return Catalog{}, fmt.Errorf("image validation failed")
	}
	return cat, nil
}
func ValidateCatalog(cat Catalog, primary string) []Issue {
	var issues []Issue
	for _, theme := range ThemeKeys(cat.Themes) {
		for _, p := range []string{"go", "python"} {
			for _, q := range []string{"web", "standard"} {
				if _, ok := cat.Images[ImageKey(primary, theme, p, q)]; !ok {
					issues = append(issues, Issue{"missing_primary_image", primary, fmt.Sprintf("missing primary image: %s %s %s", theme, p, q)})
				}
			}
		}
	}
	for city := range cat.Cities {
		if city == primary {
			continue
		}
		for theme := range cat.Themes {
			count := 0
			for _, p := range []string{"go", "python"} {
				for _, q := range []string{"web", "standard"} {
					if _, ok := cat.Images[ImageKey(city, theme, p, q)]; ok {
						count++
					}
				}
			}
			if count > 0 && count < 4 {
				missing := []string{}
				for _, p := range []string{"python", "go"} {
					mq := []string{}
					for _, q := range []string{"web", "standard"} {
						if _, ok := cat.Images[ImageKey(city, theme, p, q)]; !ok {
							mq = append(mq, q)
						}
					}
					if len(mq) > 0 {
						missing = append(missing, fmt.Sprintf("%s: %s", p, strings.Join(mq, ", ")))
					}
				}
				issues = append(issues, Issue{"incomplete_image_set", city, fmt.Sprintf("incomplete image set: %s %s (missing: %s)", city, theme, strings.Join(missing, ", "))})
			}
		}
	}
	return issues
}
func PrintSummary(w io.Writer, issues []Issue) {
	fmt.Fprintf(w, "image validation errors (%d):\n", len(issues))
	type key struct{ typ, city string }
	counts := map[key]int{}
	for _, i := range issues {
		city := i.City
		if city == "" {
			city = "(unknown)"
		}
		counts[key{i.Type, city}]++
	}
	for _, i := range issues {
		fmt.Fprintf(w, "  - %s\n", i.Message)
	}
	fmt.Fprintln(w, "summary:")
	keys := make([]key, 0, len(counts))
	for k := range counts {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].typ == keys[j].typ {
			return keys[i].city < keys[j].city
		}
		return keys[i].typ < keys[j].typ
	})
	for _, k := range keys {
		fmt.Fprintf(w, "  %s: %s=%d\n", k.typ, k.city, counts[k])
	}
}
func SameFile(a, b string) (bool, error) {
	ad, err := os.ReadFile(a)
	if err != nil {
		return false, err
	}
	bd, err := os.ReadFile(b)
	if os.IsNotExist(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return sha256.Sum256(ad) == sha256.Sum256(bd), nil
}
func CopyFile(a, b string) error {
	in, err := os.Open(a)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(b)
	if err != nil {
		return err
	}
	if _, err = io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}
func RelativePath(from, to string) string {
	if to == "" {
		return ""
	}
	r, err := filepath.Rel(filepath.Dir(from), to)
	if err != nil {
		return to
	}
	return filepath.ToSlash(r)
}
func Escape(v string) string { return html.EscapeString(v) }

func RequireDirectory(path, label string) error {
	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("%s directory: %w", label, err)
	}
	if !info.IsDir() {
		return fmt.Errorf("%s path is not a directory: %s", label, path)
	}
	return nil
}

func EnsureImageDirectories(root string, createRoot bool) error {
	info, err := os.Stat(root)
	if os.IsNotExist(err) {
		if !createRoot {
			return fmt.Errorf("images directory does not exist (use --create): %w", err)
		}
		if err := os.Mkdir(root, 0755); err != nil {
			return err
		}
	} else if err != nil {
		return err
	} else if !info.IsDir() {
		return fmt.Errorf("images path is not a directory: %s", root)
	}
	for _, dir := range []string{"go", "go/web", "go/standard", "python", "python/web", "python/standard"} {
		path := filepath.Join(root, dir)
		if _, err := os.Stat(path); os.IsNotExist(err) {
			if err := os.Mkdir(path, 0755); err != nil {
				return err
			}
		} else if err != nil {
			return err
		} else if info, _ := os.Stat(path); !info.IsDir() {
			return fmt.Errorf("images path is not a directory: %s", path)
		}
	}
	return nil
}
