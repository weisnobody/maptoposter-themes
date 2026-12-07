package palette

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"m2p-themes/internal/utilities"
)

func TestDynamicFieldsAndValues(t *testing.T) {
	rows := []row{
		{Values: map[string]any{"name": "x", "number": float64(2), "flag": true, "color": "#ffffff", "empty": "  ", "invalid": "not-color"}},
		{Values: map[string]any{"name": "y", "number": float64(1), "flag": false, "color": "#000000"}},
	}
	if got := dynamicFields(rows, utilities.Options{Extended: true}); strings.Join(got, ",") != "color,empty,flag,invalid,number" {
		t.Fatalf("dynamic fields = %v", got)
	}
	if got := dynamicFields(rows, utilities.Options{Dynamic: []string{"flag", "flag", "number"}}); strings.Join(got, ",") != "flag,number" {
		t.Fatalf("selected fields = %v", got)
	}
	if fieldTypeFor(rows, "color") != fieldColor || fieldTypeFor(rows, "number") != fieldNumber || fieldTypeFor(rows, "flag") != fieldBoolean {
		t.Fatal("field type detection failed")
	}
	for _, input := range []string{"", "not-a-color"} {
		if !strings.Contains(swatchCell(input, "", ""), "missing") {
			t.Errorf("invalid swatch %q", input)
		}
	}
	if !strings.Contains(dynamicCell("<unsafe>", fieldString), "&lt;unsafe&gt;") || !strings.Contains(dynamicCell(nil, fieldString), "n/a") {
		t.Fatal("dynamic values not escaped")
	}
}

func TestLoadRowsAndRun(t *testing.T) {
	root := t.TempDir()
	themes := filepath.Join(root, "themes")
	output := filepath.Join(root, "out")
	os.MkdirAll(themes, 0755)
	os.MkdirAll(output, 0755)
	os.WriteFile(filepath.Join(themes, "b.json"), []byte(`{"name":"B","description":"<b>"}`), 0644)
	os.WriteFile(filepath.Join(themes, "a.json"), []byte(`{"name":"A","bg":"fff","custom":true}`), 0644)
	rows, err := loadRows(themes)
	if err != nil || len(rows) != 2 || rows[0].File != "a.json" {
		t.Fatalf("rows = %#v, %v", rows, err)
	}
	opts := utilities.Options{City: "Copenhagen", Themes: themes, OutputDir: output, PalettesFile: "palettes.html", Dynamic: []string{"custom"}}
	var out strings.Builder
	if err := Run(opts, utilities.Catalog{}, &out, &strings.Builder{}); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(output, "palettes.html"))
	if err != nil {
		t.Fatal(err)
	}
	page := string(data)
	for _, want := range []string{"a.json", "custom", "Filter", "Reset", "keydown", "aria-sort", "Examples"} {
		if !strings.Contains(page, want) {
			t.Errorf("page missing %q", want)
		}
	}
	if err := Run(utilities.Options{Themes: themes, OutputDir: filepath.Join(root, "missing"), PalettesFile: "x.html"}, utilities.Catalog{}, &out, &out); err == nil {
		t.Fatal("missing output accepted")
	}
}

func TestRenderPreservesSwatchContrastAndTableControls(t *testing.T) {
	rows := []row{{File: "dark.json", Name: "Dark", Colors: map[string]string{"bg": "#000000", "text": "#ffffff"}, Values: map[string]any{"name": "Dark", "bg": "#000000", "text": "#ffffff"}}}
	cat := utilities.Catalog{Themes: map[string]utilities.Theme{"dark": {Key: "dark", File: "dark.json", Name: "Dark"}}, Images: map[string]utilities.Image{}, Cities: map[string]string{}}
	page := render(rows, utilities.Options{City: "Copenhagen", Extended: true}, cat, "palettes.html")
	for _, want := range []string{"color:#fff", "color:#000", "table-filter", "table-reset", "headers.forEach", "applyFilter", "if(index===2)return", `<a href="dark.json">dark.json</a>`, `.screenshot-mode td.filename a`, `.screenshot-mode th.examples`, "class=\"examples\""} {
		if !strings.Contains(page, want) {
			t.Errorf("render missing %q", want)
		}
	}
}

func TestResolveBrowserMacOSBundle(t *testing.T) {
	want := "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"
	got, err := resolveBrowser("darwin", []string{"HOME=/Users/test"}, func(string) (string, error) { return "", os.ErrNotExist }, func(path string) bool { return path == want })
	if err != nil || got.program != want {
		t.Fatalf("resolveBrowser() = %#v, %v", got, err)
	}
}

func TestResolveBrowserWindowsLocations(t *testing.T) {
	want := `C:\Users\test\AppData\Local\Google\Chrome\Application\chrome.exe`
	env := []string{`ProgramFiles=C:\Program Files`, `ProgramFiles(x86)=C:\Program Files (x86)`, `LocalAppData=C:\Users\test\AppData\Local`, `USERPROFILE=C:\Users\test`}
	got, err := resolveBrowser("windows", env, func(string) (string, error) { return "", os.ErrNotExist }, func(path string) bool { return path == want })
	if err != nil || got.program != want {
		t.Fatalf("resolveBrowser() = %#v, %v", got, err)
	}
}

func TestResolveBrowserLinuxFlatpak(t *testing.T) {
	got, err := resolveBrowser("linux", nil, func(name string) (string, error) {
		if name == "flatpak" {
			return "/usr/bin/flatpak", nil
		}
		return "", os.ErrNotExist
	}, func(string) bool { return false })
	if err != nil || got.program != "/usr/bin/flatpak" || strings.Join(got.prefix, " ") != "run org.chromium.Chromium" {
		t.Fatalf("resolveBrowser() = %#v, %v", got, err)
	}
}

func TestBrowserOverrideTakesPrecedence(t *testing.T) {
	got, err := resolveBrowser("linux", []string{"M2P_CHROME=/custom/chrome"}, func(string) (string, error) { return "/usr/bin/chromium", nil }, func(path string) bool { return path == "/custom/chrome" })
	if err != nil || got.program != "/custom/chrome" {
		t.Fatalf("resolveBrowser() = %#v, %v", got, err)
	}
}

func TestScreenshotArgsAndWindowsFileURL(t *testing.T) {
	args, err := screenshotArgsFor("windows", `C:\Reports\palette page.html`, `C:\Reports\palette.jpg`, 0, func(path string) (string, error) { return path, nil })
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(args[len(args)-1], "file:///C:/Reports/palette%20page.html?m2p_screenshot=1") {
		t.Fatalf("file URL = %q", args[len(args)-1])
	}
	if !strings.Contains(strings.Join(args, " "), `--screenshot=C:\Reports\palette.jpg`) {
		t.Fatalf("screenshot output args = %q", args)
	}
	if !strings.Contains(strings.Join(args, " "), "--window-size=1325,1000") {
		t.Fatalf("screenshot size args = %q", args)
	}
	url, err := fileURLFor("windows", `C:\Reports\palette page.html`, func(path string) (string, error) { return path, nil })
	if err != nil || url != "file:///C:/Reports/palette%20page.html" {
		t.Fatalf("fileURLFor() = %q, %v", url, err)
	}
}
