// Package convert converts source map themes into the theme files consumed by
// this repository.
package convert

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unicode"
)

type sourceTheme struct {
	ID          string        `json:"id"`
	Name        string        `json:"name"`
	Description string        `json:"description"`
	BG          string        `json:"bg"`
	Text        string        `json:"text"`
	Gradient    string        `json:"gradient"`
	WaterFill   string        `json:"waterFill"`
	ParkFill    string        `json:"parkFill"`
	RoadMajor   string        `json:"roadMajor"`
	RoadMedium  string        `json:"roadMedium"`
	RoadMinor   string        `json:"roadMinor"`
	RoadCasing  string        `json:"roadCasing"`
	Colors      *sourceColors `json:"colors"`
}

type sourceColors struct {
	BG              string `json:"bg"`
	Text            string `json:"text"`
	GradientColor   string `json:"gradient_color"`
	POIColor        string `json:"poi_color"`
	POIIconColor    string `json:"poi_icon_color"`
	Water           string `json:"water"`
	Parks           string `json:"parks"`
	RoadMotorway    string `json:"road_motorway"`
	RoadPrimary     string `json:"road_primary"`
	RoadSecondary   string `json:"road_secondary"`
	RoadTertiary    string `json:"road_tertiary"`
	RoadResidential string `json:"road_residential"`
	RoadDefault     string `json:"road_default"`
}

type outputTheme struct {
	Name            string `json:"name"`
	Description     string `json:"description"`
	BG              string `json:"bg"`
	Text            string `json:"text"`
	GradientColor   string `json:"gradient_color"`
	Water           string `json:"water"`
	Parks           string `json:"parks"`
	RoadMotorway    string `json:"road_motorway"`
	RoadPrimary     string `json:"road_primary"`
	RoadSecondary   string `json:"road_secondary"`
	RoadTertiary    string `json:"road_tertiary"`
	RoadResidential string `json:"road_residential"`
	RoadDefault     string `json:"road_default"`
	POIColor        string `json:"poi_color,omitempty"`
	POIIconColor    string `json:"poi_icon_color,omitempty"`
}

type conversionRecord struct {
	inputPath string
	inputName string
	source    sourceTheme
	filename  string
	encoded   []byte
}

// Convert reads source themes from inputPath and writes converted theme files
// into outputDir. Generated conversion-table rows are written to out.
func Convert(inputPath, outputDir string, out io.Writer) error {
	return ConvertInputs([]string{inputPath}, outputDir, false, out)
}

// ConvertInputs converts themes from one or more files or directories. A
// directory contributes its regular files in lexical order. With dryRun set,
// all inputs are parsed and validated but no output directory or files are
// created.
func ConvertInputs(inputs []string, outputDir string, dryRun bool, out io.Writer) error {
	inputFiles, err := expandInputs(inputs)
	if err != nil {
		return err
	}
	if err := validateOutputDir(outputDir); err != nil {
		return err
	}

	records := make([]conversionRecord, 0)
	seenFilenames := make(map[string]string)
	for _, inputPath := range inputFiles {
		data, err := os.ReadFile(inputPath)
		if err != nil {
			return fmt.Errorf("read %s: %w", inputPath, err)
		}
		themes, err := parseThemes(data)
		if err != nil {
			return fmt.Errorf("parse %s: %w", inputPath, err)
		}
		inputName := strings.TrimSuffix(filepath.Base(inputPath), filepath.Ext(inputPath))
		for i, source := range themes {
			filename, err := outputFilename(source)
			if err != nil {
				return fmt.Errorf("%s record %d: %w", inputPath, i+1, err)
			}
			if previousInput, exists := seenFilenames[filename]; exists {
				return fmt.Errorf("output filename %s would be produced by both %s and %s", filename, previousInput, inputPath)
			}
			seenFilenames[filename] = inputPath
			encoded, err := json.MarshalIndent(convertTheme(source), "", "  ")
			if err != nil {
				return fmt.Errorf("encode %s: %w", filename, err)
			}
			records = append(records, conversionRecord{
				inputPath: inputPath,
				inputName: inputName,
				source:    source,
				filename:  filename,
				encoded:   append(encoded, '\n'),
			})
		}
	}

	if dryRun {
		if out != nil {
			for _, record := range records {
				fmt.Fprintf(out, "dry-run: would convert %s from %s\n", record.filename, record.inputPath)
			}
			fmt.Fprintf(out, "dry-run: would convert %d theme(s)\n", len(records))
		}
		return nil
	}
	if err := os.MkdirAll(outputDir, 0o755); err != nil {
		return fmt.Errorf("create output directory %s: %w", outputDir, err)
	}
	for _, record := range records {
		if err := os.WriteFile(filepath.Join(outputDir, record.filename), record.encoded, 0o644); err != nil {
			return fmt.Errorf("write %s: %w", record.filename, err)
		}
		if out != nil {
			fmt.Fprintf(out, "| %s | %s | %s | [%s](XXXX) |\n", record.filename, record.source.Name, record.source.Name, record.inputName)
		}
	}
	return nil
}

func expandInputs(inputs []string) ([]string, error) {
	if len(inputs) == 0 {
		return nil, errors.New("at least one input file or directory is required")
	}
	var files []string
	for _, input := range inputs {
		info, err := os.Stat(input)
		if err != nil {
			return nil, fmt.Errorf("stat input %s: %w", input, err)
		}
		if !info.IsDir() {
			files = append(files, input)
			continue
		}
		entries, err := os.ReadDir(input)
		if err != nil {
			return nil, fmt.Errorf("read input directory %s: %w", input, err)
		}
		found := 0
		for _, entry := range entries {
			entryInfo, err := entry.Info()
			if err != nil {
				return nil, fmt.Errorf("stat input %s: %w", entry.Name(), err)
			}
			if entryInfo.Mode().IsRegular() {
				files = append(files, filepath.Join(input, entry.Name()))
				found++
			}
		}
		if found == 0 {
			return nil, fmt.Errorf("input directory %s contains no regular files", input)
		}
	}
	return files, nil
}

func validateOutputDir(outputDir string) error {
	info, err := os.Stat(outputDir)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("stat output directory %s: %w", outputDir, err)
	}
	if !info.IsDir() {
		return fmt.Errorf("output path %s is not a directory", outputDir)
	}
	return nil
}

func parseThemes(data []byte) ([]sourceTheme, error) {
	data = removeTrailingCommas(data)
	trimmed := strings.TrimSpace(string(data))
	trimmed = strings.TrimSuffix(trimmed, ",")
	if strings.HasPrefix(trimmed, "{") {
		trimmed = "[" + trimmed + "]"
	}
	var themes []sourceTheme
	if err := json.Unmarshal([]byte(trimmed), &themes); err != nil {
		return nil, err
	}
	return themes, nil
}

// removeTrailingCommas accepts the JSON-like export used by tmp/ianho7.json
// without changing commas that occur inside quoted strings.
func removeTrailingCommas(data []byte) []byte {
	result := make([]byte, 0, len(data))
	inString, escaped := false, false
	for i := 0; i < len(data); i++ {
		char := data[i]
		if inString {
			result = append(result, char)
			if escaped {
				escaped = false
			} else if char == '\\' {
				escaped = true
			} else if char == '"' {
				inString = false
			}
			continue
		}
		if char == '"' {
			inString = true
			result = append(result, char)
			continue
		}
		if char == ',' {
			j := i + 1
			for j < len(data) && (data[j] == ' ' || data[j] == '\n' || data[j] == '\r' || data[j] == '\t') {
				j++
			}
			if j < len(data) && (data[j] == '}' || data[j] == ']') {
				continue
			}
		}
		result = append(result, char)
	}
	return result
}

func convertTheme(source sourceTheme) outputTheme {
	converted := outputTheme{Name: source.Name, Description: source.Description}
	if source.Colors != nil {
		colors := source.Colors
		converted.BG = colors.BG
		converted.Text = colors.Text
		converted.GradientColor = colors.GradientColor
		converted.Water = colors.Water
		converted.Parks = colors.Parks
		converted.RoadMotorway = colors.RoadMotorway
		converted.RoadPrimary = colors.RoadPrimary
		converted.RoadSecondary = colors.RoadSecondary
		converted.RoadTertiary = colors.RoadTertiary
		converted.RoadResidential = colors.RoadResidential
		converted.RoadDefault = colors.RoadDefault
		converted.POIColor = colors.POIColor
		converted.POIIconColor = colors.POIIconColor
		if converted.Description == "" {
			converted.Description = source.Name
		}
		return converted
	}
	converted.BG = source.BG
	converted.Text = source.Text
	converted.GradientColor = source.Gradient
	converted.Water = source.WaterFill
	converted.Parks = source.ParkFill
	converted.RoadMotorway = source.RoadMajor
	converted.RoadPrimary = source.RoadMedium
	converted.RoadSecondary = source.RoadMinor
	converted.RoadTertiary = source.RoadMinor
	converted.RoadResidential = source.RoadCasing
	converted.RoadDefault = source.RoadCasing
	return converted
}

func outputFilename(source sourceTheme) (string, error) {
	id := source.ID
	const prefix, suffix = "system-", "-v1"
	if strings.HasPrefix(id, prefix) || strings.HasSuffix(id, suffix) {
		if !strings.HasPrefix(id, prefix) || !strings.HasSuffix(id, suffix) {
			return "", errors.New(`id must start with "system-" and end with "-v1"`)
		}
		name := strings.TrimSuffix(strings.TrimPrefix(id, prefix), suffix)
		if name == "" {
			return "", errors.New("id has no name between system- and -v1")
		}
		return snakeCaseFilename(name) + ".json", nil
	}
	if id == "" {
		return "", errors.New("id must not be empty")
	}
	if strings.ContainsAny(id, `/\\`) {
		return "", errors.New("id must not contain path separators")
	}
	return snakeCaseFilename(id) + ".json", nil
}

func snakeCaseFilename(name string) string {
	var result strings.Builder
	previousWasUnderscore := false
	for i, char := range name {
		if char == '-' {
			char = '_'
		}
		if unicode.IsUpper(char) && i > 0 && !previousWasUnderscore {
			result.WriteByte('_')
		}
		result.WriteRune(unicode.ToLower(char))
		previousWasUnderscore = char == '_'
	}
	return result.String()
}
