package convert

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestOutputFilenameConvertsCamelCaseToSnakeCase(t *testing.T) {
	tests := []struct {
		name string
		id   string
		want string
	}{
		{name: "system theme", id: "system-greenSpaces-v1", want: "green_spaces.json"},
		{name: "plain theme", id: "greenSpaces", want: "green_spaces.json"},
		{name: "hyphenated theme", id: "green-spaces", want: "green_spaces.json"},
		{name: "leading capital", id: "system-GreenSpaces-v1", want: "green_spaces.json"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := outputFilename(sourceTheme{ID: test.id})
			if err != nil {
				t.Fatalf("outputFilename() error = %v", err)
			}
			if got != test.want {
				t.Errorf("outputFilename() = %q, want %q", got, test.want)
			}
		})
	}
}

func TestParseThemesSupportsObjectArrayAndTrailingCommas(t *testing.T) {
	object, err := parseThemes([]byte(`{"id":"greenSpaces","name":"Green","description":"comma, inside"}`))
	if err != nil || len(object) != 1 || object[0].Description != "comma, inside" {
		t.Fatalf("object parse = %#v, %v", object, err)
	}
	themes, err := parseThemes([]byte(`[{"id":"one",}, {"id":"two", "name":"value, here",},]`))
	if err != nil || len(themes) != 2 || themes[1].Name != "value, here" {
		t.Fatalf("array parse = %#v, %v", themes, err)
	}
}

func TestConvertWritesBothSourceSchemas(t *testing.T) {
	root := t.TempDir()
	input := filepath.Join(root, "source.json")
	output := filepath.Join(root, "nested", "themes")
	data := `[
  {"id":"system-greenSpaces-v1","name":"Green","colors":{"bg":"#000","text":"#fff","gradient_color":"#111","water":"#222","parks":"#333","road_motorway":"#444","road_primary":"#555","road_secondary":"#666","road_tertiary":"#777","road_residential":"#888","road_default":"#999","poi_color":"#aaa","poi_icon_color":"#bbb"},},
  {"id":"oldTheme","name":"Old","bg":"#100","text":"#200","gradient":"#300","waterFill":"#400","parkFill":"#500","roadMajor":"#600","roadMedium":"#700","roadMinor":"#800","roadCasing":"#900",},
]`
	if err := os.WriteFile(input, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
	var table bytes.Buffer
	if err := Convert(input, output, &table); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"green_spaces.json", "old_theme.json"} {
		if _, err := os.Stat(filepath.Join(output, name)); err != nil {
			t.Fatal(err)
		}
	}
	var converted outputTheme
	encoded, err := os.ReadFile(filepath.Join(output, "green_spaces.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(encoded, &converted); err != nil {
		t.Fatal(err)
	}
	if converted.Description != "Green" || converted.POIIconColor != "#bbb" {
		t.Fatalf("converted colors = %#v", converted)
	}
	if !strings.Contains(table.String(), "| green_spaces.json | Green | Green | [source](XXXX) |") {
		t.Fatalf("table = %q", table.String())
	}
}

func TestConvertReportsInvalidIDsAndReadErrors(t *testing.T) {
	root := t.TempDir()
	input := filepath.Join(root, "source.json")
	if err := os.WriteFile(input, []byte(`{"id":"bad/name"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := Convert(input, filepath.Join(root, "out"), nil); err == nil || !strings.Contains(err.Error(), "path separators") {
		t.Fatalf("invalid id error = %v", err)
	}
	if err := Convert(filepath.Join(root, "missing.json"), filepath.Join(root, "out"), nil); err == nil || !strings.Contains(err.Error(), "stat input") {
		t.Fatalf("read error = %v", err)
	}
}

func TestConvertInputsRejectsDuplicateOutputNames(t *testing.T) {
	root := t.TempDir()
	first := filepath.Join(root, "first.json")
	second := filepath.Join(root, "second.json")
	for _, path := range []string{first, second} {
		if err := os.WriteFile(path, []byte(`{"id":"sameTheme"}`), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := ConvertInputs([]string{first, second}, filepath.Join(root, "out"), false, nil); err == nil || !strings.Contains(err.Error(), "both") {
		t.Fatalf("duplicate output error = %v", err)
	}
}

func TestConvertInputsRejectsEmptyDirectory(t *testing.T) {
	directory := t.TempDir()
	if err := ConvertInputs([]string{directory}, filepath.Join(directory, "out"), true, nil); err == nil || !strings.Contains(err.Error(), "no regular files") {
		t.Fatalf("empty directory error = %v", err)
	}
}
