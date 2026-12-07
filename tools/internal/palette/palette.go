package palette

import (
	"encoding/json"
	"fmt"
	"html"
	"io"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/lucasb-eyer/go-colorful"
	"m2p-themes/internal/utilities"
)

var colorFields = []string{"bg", "text", "gradient_color", "water", "parks", "road_motorway", "road_primary", "road_secondary", "road_tertiary", "road_residential", "road_default"}
var reservedFields = map[string]bool{"name": true, "description": true}

type fieldType int

const (
	fieldString fieldType = iota
	fieldNumber
	fieldBoolean
	fieldColor
)

type row struct {
	File, Name string
	Colors     map[string]string
	Values     map[string]any
}

type browserCommand struct {
	program string
	prefix  []string
}

func Run(opts utilities.Options, cat utilities.Catalog, out, errOut io.Writer) error {
	if opts.DryRun {
		return nil
	}
	rows, err := loadRows(opts.Themes)
	if err != nil {
		return err
	}
	path := filepath.Join(opts.OutputDir, opts.PalettesFile)
	if err := utilities.RequireDirectory(opts.OutputDir, "output"); err != nil {
		return err
	}
	page := render(rows, opts, cat, path)
	if err := os.WriteFile(path, []byte(page), 0644); err != nil {
		return err
	}
	if opts.JPG {
		return screenshot(path, strings.TrimSuffix(path, filepath.Ext(path))+".jpg", len(rows))
	}
	fmt.Fprintf(out, "Wrote %d palettes to %s\n", len(rows), path)
	return nil
}

func loadRows(dir string) ([]row, error) {
	themes, err := utilities.LoadThemes(dir)
	if err != nil {
		return nil, err
	}
	rows := make([]row, 0, len(themes))
	for _, key := range utilities.ThemeKeys(themes) {
		t := themes[key]
		data, err := os.ReadFile(filepath.Join(dir, t.File))
		if err != nil {
			return nil, err
		}
		var raw map[string]any
		if err = json.Unmarshal(data, &raw); err != nil {
			return nil, err
		}
		r := row{File: t.File, Values: raw, Colors: map[string]string{}}
		if s, ok := raw["name"].(string); ok {
			r.Name = s
		}
		for _, f := range colorFields {
			if s, ok := raw[f].(string); ok {
				r.Colors[f] = strings.TrimSpace(s)
			}
		}
		rows = append(rows, r)
	}
	return rows, nil
}

func render(rows []row, opts utilities.Options, cat utilities.Catalog, outputPath string) string {
	extra := dynamicFields(rows, opts)
	var b strings.Builder
	b.WriteString(`<!DOCTYPE html>
<html lang="en"><head><meta charset="utf-8"><title>Palettes</title><style>
body{font-family:system-ui,sans-serif;margin:24px;color:#222}table{border-collapse:collapse;font-size:13px}th,td{border:1px solid #ccc;padding:6px 8px;white-space:normal}th{background:#f4f4f4;position:sticky;top:0}th.sortable{cursor:pointer;user-select:none}th.sortable::after{content:" ↕";color:#888;font-size:11px}th.sortable[aria-sort="ascending"]::after{content:" ▲";color:#222}th.sortable[aria-sort="descending"]::after{content:" ▼";color:#222}.controls{display:flex;gap:8px;align-items:center;margin:16px 0 8px}.controls label{font-weight:600}.controls input{min-width:18rem;padding:5px 7px}th.dynamic{max-width:12rem;white-space:normal;overflow-wrap:normal;word-break:normal}td.swatch{font-family:ui-monospace,monospace;text-align:center;width:55px;max-width:60px}td.na{color:#b00;text-align:center;background:repeating-linear-gradient(-45deg,#fff,#fff 4px,#c0 2px,#c0 5px)}td.missing{color:#b00;text-align:center;background:repeating-linear-gradient(45deg,#fff,#fff 4px,#fdd 4px,#fdd 8px)}.note{color:#666;font-size:12px}.screenshot-mode .controls{display:none}.screenshot-mode th.sortable::after{content:"" !important}.screenshot-mode th{position:static}.screenshot-mode td.filename a{color:inherit;text-decoration:none}.screenshot-mode th.examples,.screenshot-mode td.examples{display:none}
</style></head><body>`)
	b.WriteString(`<p class="note">Colors defined by the themes collected in this repository.`)
	b.WriteString(`<noscript><p>Enable JavaScript for sorting/filtering of table</p></noscript><div class="controls" data-table-controls><label for="table-filter">Filter</label><input id="table-filter" type="search" placeholder="Filter any column..." autocomplete="off"><button type="button" id="table-reset">Reset</button></div><table><thead><tr><th>file</th><th>name</th><th class="examples">Examples</th>`)
	for _, f := range colorFields {
		fmt.Fprintf(&b, "<th>%s</th>", html.EscapeString(strings.ReplaceAll(f, "_", " ")))
	}
	for _, f := range extra {
		fmt.Fprintf(&b, `<th class="dynamic">%s</th>`, html.EscapeString(strings.ReplaceAll(f, "_", " ")))
	}
	b.WriteString("</tr></thead><tbody>\n")
	primary := utilities.NormalizeCity(opts.City)
	for _, r := range rows {
		fmt.Fprintf(&b, "<tr><td class=\"filename\"><a href=\"%s\">%s</a></td><td>%s</td>", html.EscapeString(utilities.RelativePath(outputPath, filepath.Join(opts.Themes, r.File))), html.EscapeString(r.File), html.EscapeString(r.Name))
		py := cat.Images[utilities.ImageKey(primary, strings.TrimSuffix(r.File, ".json"), "python", "standard")]
		goi := cat.Images[utilities.ImageKey(primary, strings.TrimSuffix(r.File, ".json"), "go", "standard")]
		pyw := cat.Images[utilities.ImageKey(primary, strings.TrimSuffix(r.File, ".json"), "python", "web")]
		gow := cat.Images[utilities.ImageKey(primary, strings.TrimSuffix(r.File, ".json"), "go", "web")]
		fmt.Fprintf(&b, "<td class=\"examples\"><a title=\"%s\" href=\"%s\">Py</a>&nbsp; | &nbsp;<a title=\"%s\" href=\"%s\">Go</a></td>", html.EscapeString(utilities.RelativePath(outputPath, pyw.Path)), html.EscapeString(utilities.RelativePath(outputPath, py.Path)), html.EscapeString(utilities.RelativePath(outputPath, gow.Path)), html.EscapeString(utilities.RelativePath(outputPath, goi.Path)))
		for _, f := range colorFields {
			b.WriteString(swatchCell(r.Colors[f], "", ""))
		}
		for _, f := range extra {
			b.WriteString(dynamicCell(r.Values[f], fieldTypeFor(rows, f)))
		}
		b.WriteString("</tr>\n")
	}
	b.WriteString(`</tbody></table>`)

	fmt.Fprintf(&b, `<p class="note">Updated: %s</p>\n`, time.Now().Format("2006/01/02 15:04:05 MST"))

	b.WriteString(`<script>if(location.search.indexOf("m2p_screenshot=1")!==-1)document.body.classList.add("screenshot-mode");(function(){"use strict";var table=document.querySelector("table"),headers=Array.prototype.slice.call(table.querySelectorAll("thead th")),body=table.tBodies[0],rows=Array.prototype.slice.call(body.rows),originalRows=rows.slice(),filter=document.getElementById("table-filter"),reset=document.getElementById("table-reset"),sortColumn=0,descending=false;headers.forEach(function(header,index){if(index===2)return;header.classList.add("sortable");header.tabIndex=0;header.setAttribute("role","button");header.setAttribute("aria-label","Sort by "+header.textContent.trim());header.addEventListener("click",function(){sort(index)});header.addEventListener("keydown",function(e){if(e.key==="Enter"||e.key===" "){e.preventDefault();sort(index)}})});function value(row,column){return row.cells[column].textContent.trim()}function sort(column){if(sortColumn===column)descending=!descending;else{sortColumn=column;descending=false}rows.sort(function(a,b){var l=value(a,sortColumn).toLowerCase(),r=value(b,sortColumn).toLowerCase(),ln=Number(l),rn=Number(r),c=l!==""&&r!==""&&isFinite(ln)&&isFinite(rn)?ln-rn:l.localeCompare(r,undefined,{numeric:true,sensitivity:"base"});return(descending?-1:1)*c});rows.forEach(function(row){body.appendChild(row)});headers.forEach(function(h,i){h.removeAttribute("aria-sort");if(i===sortColumn)h.setAttribute("aria-sort",descending?"descending":"ascending")});applyFilter()}function applyFilter(){var q=filter.value.trim().toLowerCase();rows.forEach(function(row){row.hidden=q!==""&&row.textContent.toLowerCase().indexOf(q)===-1})}filter.addEventListener("input",applyFilter);reset.addEventListener("click",function(){filter.value="";sortColumn=0;descending=false;rows=originalRows.slice();rows.forEach(function(row){body.appendChild(row);row.hidden=false});headers.forEach(function(h){h.removeAttribute("aria-sort")});headers[0].setAttribute("aria-sort","ascending")});headers[0].setAttribute("aria-sort","ascending")})();</script>`)
	b.WriteString(`</body></html>`)

	return b.String()
}

func swatchCell(value, extra, title string) string {
	cls := strings.TrimSpace("swatch " + extra)
	c, err := parse(value)
	if err != nil {
		label := "missing"
		if value != "" {
			label = "invalid: " + value
		}
		return fmt.Sprintf("<td class=\"%s missing\">%s</td>", cls, html.EscapeString(label))
	}
	hex := strings.ToUpper(c.Hex())
	attr := ""
	if title != "" {
		attr = ` title="` + html.EscapeString(title) + `"`
	}
	return fmt.Sprintf("<td class=\"%s\" style=\"background:%s;color:%s\"%s>%s</td>", cls, hex, labelColor(c), attr, hex)
}
func parse(s string) (colorful.Color, error) {
	if s == "" {
		return colorful.Color{}, fmt.Errorf("empty")
	}
	if !strings.HasPrefix(s, "#") {
		s = "#" + s
	}
	return colorful.Hex(s)
}
func labelColor(c colorful.Color) string {
	l, _, _ := c.OkLab()
	if l > 0.65 {
		return "#000"
	}
	return "#fff"
}
func dynamicCell(value any, typ fieldType) string {
	if value == nil {
		return `<td class="na">n/a</td>`
	}
	if s, ok := value.(string); ok {
		s = strings.TrimSpace(s)
		if s == "" {
			return `<td class="na">empty</td>`
		}
		if typ == fieldColor {
			return swatchCell(s, "", "")
		}
		return fmt.Sprintf("<td>%s</td>", html.EscapeString(s))
	}
	return fmt.Sprintf("<td>%s</td>", html.EscapeString(formatValue(value)))
}
func formatValue(v any) string {
	if n, ok := v.(float64); ok {
		return strconv.FormatFloat(n, 'f', -1, 64)
	}
	if b, ok := v.(bool); ok {
		return strconv.FormatBool(b)
	}
	data, err := json.Marshal(v)
	if err != nil {
		return fmt.Sprint(v)
	}
	return string(data)
}
func dynamicFields(rows []row, opts utilities.Options) []string {
	reserved := map[string]bool{}
	for k := range reservedFields {
		reserved[k] = true
	}
	for _, f := range colorFields {
		reserved[f] = true
	}
	seen := map[string]bool{}
	for _, r := range rows {
		for f := range r.Values {
			if !reserved[f] {
				seen[f] = true
			}
		}
	}
	if !opts.Extended {
		seen = map[string]bool{}
		for _, f := range opts.Dynamic {
			seen[f] = true
		}
	} else {
		for _, f := range opts.Dynamic {
			delete(seen, f)
		}
	}
	out := []string{}
	for f := range seen {
		out = append(out, f)
	}
	sort.Strings(out)
	return out
}
func fieldTypeFor(rows []row, field string) fieldType {
	counts := [3]int{}
	colors, total := 0, 0
	for _, r := range rows {
		v, ok := r.Values[field]
		if !ok || v == nil {
			continue
		}
		switch x := v.(type) {
		case string:
			counts[fieldString]++
			total++
			if strings.TrimSpace(x) != "" {
				if _, err := parse(strings.TrimSpace(x)); err == nil {
					colors++
				}
			}
		case float64:
			counts[fieldNumber]++
		case bool:
			counts[fieldBoolean]++
		}
	}
	best, n := fieldString, 0
	for _, t := range []fieldType{fieldString, fieldNumber, fieldBoolean} {
		if counts[t] > n {
			best, n = t, counts[t]
		}
	}
	if n == 0 {
		return fieldString
	}
	if best == fieldString && colors == total {
		return fieldColor
	}
	return best
}
func screenshot(htmlPath, jpgPath string, rowCount int) error {
	browser, err := resolveBrowser(runtime.GOOS, os.Environ(), exec.LookPath, pathExists)
	if err != nil {
		return err
	}
	args, err := screenshotArgs(runtime.GOOS, htmlPath, jpgPath, rowCount)
	if err != nil {
		return err
	}
	return exec.Command(browser.program, append(browser.prefix, args...)...).Run()
}

func pathExists(path string) bool { info, err := os.Stat(path); return err == nil && !info.IsDir() }

func resolveBrowser(goos string, environment []string, lookup func(string) (string, error), exists func(string) bool) (browserCommand, error) {
	env := map[string]string{}
	for _, item := range environment {
		if key, value, ok := strings.Cut(item, "="); ok {
			env[key] = value
		}
	}
	for _, key := range []string{"M2P_CHROME", "CHROME_PATH", "CHROMIUM_PATH"} {
		if candidate := env[key]; candidate != "" {
			if exists(candidate) {
				return browserCommand{program: candidate}, nil
			}
			return browserCommand{}, fmt.Errorf("browser override %s does not exist: %s", key, candidate)
		}
	}
	for _, name := range browserNames(goos) {
		if path, err := lookup(name); err == nil {
			return browserCommand{program: path}, nil
		}
	}
	for _, candidate := range browserPaths(goos, env) {
		if exists(candidate) {
			return browserCommand{program: candidate}, nil
		}
	}
	if goos == "linux" {
		if path, err := lookup("snap"); err == nil {
			return browserCommand{program: path, prefix: []string{"run", "chromium"}}, nil
		}
		if path, err := lookup("flatpak"); err == nil {
			return browserCommand{program: path, prefix: []string{"run", "org.chromium.Chromium"}}, nil
		}
	}
	return browserCommand{}, fmt.Errorf("--jpg requested but no Chrome/Chromium executable was found for %s", goos)
}

func browserNames(goos string) []string {
	names := []string{"google-chrome", "google-chrome-stable", "chromium", "chromium-browser"}
	if goos == "windows" {
		names = append(names, "chrome.exe", "chromium.exe")
	}
	return names
}

func browserPaths(goos string, env map[string]string) []string {
	paths := []string{}
	switch goos {
	case "darwin":
		home := env["HOME"]
		for _, base := range []string{"/Applications", filepath.Join(home, "Applications")} {
			for _, app := range []string{"Google Chrome.app/Contents/MacOS/Google Chrome", "Google Chrome Beta.app/Contents/MacOS/Google Chrome Beta", "Google Chrome Canary.app/Contents/MacOS/Google Chrome Canary", "Chromium.app/Contents/MacOS/Chromium"} {
				paths = append(paths, filepath.Join(base, app))
			}
		}
	case "windows":
		bases := []string{env["ProgramFiles"], env["ProgramFiles(x86)"], env["LocalAppData"], env["USERPROFILE"]}
		for _, base := range bases {
			if base == "" {
				continue
			}
			for _, rel := range []string{"Google/Chrome/Application/chrome.exe", "Google/Chrome Beta/Application/chrome.exe", "Google/Chrome Canary/Application/chrome.exe", "Chromium/Application/chrome.exe", "Chromium/Application/chromium.exe"} {
				paths = append(paths, joinBrowserPath(goos, base, rel))
			}
		}
	case "linux":
		paths = append(paths, "/usr/bin/google-chrome", "/usr/bin/google-chrome-stable", "/usr/bin/chromium", "/usr/bin/chromium-browser", "/usr/lib/chromium/chromium", "/opt/google/chrome/google-chrome", "/snap/bin/chromium")
	}
	return paths
}

func joinBrowserPath(goos, base, relative string) string {
	if goos == "windows" {
		return strings.TrimRight(base, `\/`) + `\` + strings.ReplaceAll(relative, "/", `\`)
	}
	return filepath.Join(base, filepath.FromSlash(relative))
}

func screenshotArgs(goos, htmlPath, jpgPath string, rowCount int) ([]string, error) {
	return screenshotArgsFor(goos, htmlPath, jpgPath, rowCount, filepath.Abs)
}

func screenshotArgsFor(goos, htmlPath, jpgPath string, rowCount int, absolute func(string) (string, error)) ([]string, error) {
	file, err := fileURLFor(goos, htmlPath, absolute)
	if err != nil {
		return nil, err
	}
	u, err := url.Parse(file)
	if err != nil {
		return nil, err
	}
	q := u.Query()
	q.Set("m2p_screenshot", "1")
	u.RawQuery = q.Encode()
	height := 400 + rowCount*32
	if height < 1000 {
		height = 1000
	}
	return []string{"--headless", "--disable-gpu", "--no-sandbox", "--hide-scrollbars", "--screenshot=" + jpgPath, fmt.Sprintf("--window-size=1325,%d", height), u.String()}, nil
}

func fileURL(goos, path string) (string, error) {
	return fileURLFor(goos, path, filepath.Abs)
}

func fileURLFor(goos, path string, absolute func(string) (string, error)) (string, error) {
	abs, err := absolute(path)
	if err != nil {
		return "", err
	}
	p := strings.ReplaceAll(abs, "\\", "/")
	if goos == "windows" && len(p) >= 2 && p[1] == ':' {
		p = "/" + p
	}
	u := &url.URL{Scheme: "file", Path: p}
	return u.String(), nil
}
