# m2p-examples

These tools / utilities were used while getting themes found online to work with `maptoposter` and then creating the documentation for the resulting collection of themes.  It covers converting some of the non-standard theme formats to the standard and creating some of the files in the main repository.

This directory contains two Go command-line programs:

- `convert` converts exported/source theme JSON into the individual theme JSON files consumed by the other tools.
- `examples` collects images from `sources`, validates the image catalog, and generates `EXAMPLES.md` and `palettes.html`.

The commands are intentionally conservative: image and theme problems are reported before generated documentation is written, and `--dry-run` can be used to validate a planned operation without changing files.

* Documents in root of the repository were created with `./tools/bin/examples all --city "Copenhagen"`

## Requirements

- Go 1.24.7 or newer
- A MapToPoster themes directory containing one or more `.json` files
- For `examples`, a source image tree and/or an existing image catalog, depending on the command
- Chrome or Chromium only when `--jpg` is used with `examples palettes`
- For example poster generation (via the `scripts/generate.sh` shell script:
  * [maptoposter fork](https://github.com/weisnobody/maptoposter/tree/dev)
  * [gomaptoposter fork](https://github.com/weisnobody/gomaptoposter/tree/dev) 
  * These versions allow specifying additional arguments on command line for creating the images we use

## Build

From this directory:

```sh
make build
```

This creates `bin/convert` and `bin/examples`. The individual targets are also available:

```sh
make convert
make examples
```

Alternatively, install both programs into Go's binary directory:

```sh
make install
```

## `convert`

Convert one or more source JSON files, or all regular files in a directory (typically from the base directory):

```sh
./tools/bin/convert --output-dir ./themes source.json
./tools/bin/convert --output-dir ./themes exports/first.json exports/second.json
./tools/bin/convert --output-dir ./themes exports/
```

The default output directory is `themes`. Each source record becomes an indented, newline-terminated `<theme>.json` file. The command also prints a Markdown-style conversion table row for each written theme.

Validate inputs without creating the output directory or files:

```sh
./tools/bin/convert --output-dir ./themes --dry-run source.json
```

The converter accepts a single theme object or an array of theme objects. It also accepts the trailing-comma JSON-like export used by the source data. Source records may use either the nested `colors` shape or the legacy top-level fields. IDs are converted to snake_case filenames; IDs in the `system-<name>-v1` form drop the `system-` prefix and `-v1` suffix. Duplicate output filenames across inputs are rejected.

## `generate.sh`

Create example images for the available themes.  This script currently requires weisnobody's forks of the originals to work (currently their dev branches)

* [gomaptoposter](https://github.com/weisnobody/gomaptoposter/tree/dev)
* [maptoposter](https://github.com/weisnobody/maptoposter/tree/dev)

Usage:

* Create all: `./tools/generate.sh`
* Create primary city: `./tools/generate.sh all all primary` (note: copenhagen also works as the primary city)
* Create specific city's "web" quality images: `./tools/generate.sh all web "london"`
* Create specific city's "standard" quality images via Go version: `./tools/generate.sh go standard "marseille"`
* Create specific city's "standard" quality images via Python version: `./tools/generate.sh python standard "marseille"`

The above commands work on the assumption they all three programs are in the same base directory:

```text
% ls -d1 ./*maptoposter*
./gomaptoposter
./maptoposter
./maptoposter-themes
```

## `examples`

### Commands

```text
examples images   Validate and collect source images
examples markdown Generate EXAMPLES.md
examples palettes Generate palettes.html
examples all      Run images, markdown, and palettes
```

`--city` is required for every command. It identifies the primary city whose complete set of images must be present. City names are normalized for matching by lowercasing, replacing spaces with `_`, replacing commas with `-`, removing apostrophes, and changing `-_` to `-`.

Show general or command-specific help with:

```sh
./tools/bin/examples --help
./tools/bin/examples palettes --help
```

### Common flags

| Flag | Default | Description |
| --- | --- | --- |
| `--city` | required | Primary city used for catalog validation and generated links. |
| `--themes` | `./themes` | Directory containing theme JSON files. |
| `--images` | `./images` | Repository image catalog. |
| `--sources` | `./sources` | Incoming source images; used by `images` and `all`. |
| `--output-dir` | `.` | Directory for generated documentation. |
| `--palettes-file` | `palettes.html` | Palette HTML filename. |
| `--markdown-file` | `EXAMPLES.md` | Markdown filename. |
| `--create` | off | Permit creation of a missing `--images` directory. |
| `--dry-run` / `--dryrun` | off | Validate and report planned work without writing files. |
| `--help` / `-h` | off | Print help. |

`--jpg` is specific to `palettes`; `--extended` and `--dynamic` control additional palette fields.

### Collect and validate images

```sh
./tools/bin/examples images \
  --city "Copenhagen" \
  --themes ./themes \
  --sources ./sources \
  --images ./images \
  --create
```

The command scans the source layout, copies new or changed files into the image catalog, and validates the resulting catalog. Existing files are compared by SHA-256 and are not recopied when unchanged. It prints copied paths and a final processed-image count.

Use a dry run to see the planned copies and validation result:

```sh
./tools/bin/examples images --city "Copenhagen" --dry-run
```

The command requires `sources` to exist. A missing `images` directory is an error unless `--create` is supplied. The four expected image variants for each theme/city are:

| Program | Web/small | Standard/large |
| --- | --- | --- |
| Go (`gomaptoposter`) | `images/go/web/` | `images/go/standard/` |
| Python (`maptoposter`) | `images/python/web/` | `images/python/standard/` |

For the primary city, all four variants are required for every theme. A non-primary city may have no images, but once any variant exists for a theme, all four variants are required.

### Generate Markdown

```sh
./tools/bin/examples markdown \
  --city "Copenhagen" \
  --themes ../themes \
  --images ../images \
  --output-dir .
```

This writes `EXAMPLES.md` by default. The output contains one row per theme, links web-sized previews to standard-sized images, includes theme metadata, and lists poster-generation commands found in `scripts/generate.sh` (or the corresponding scripts directory beside the themes directory).

Change the filename with `--markdown-file`, for example `--markdown-file examples.md`.

### Generate the palette table

```sh
./tools/bin/examples palettes \
  --city "Copenhagen" \
  --themes ../themes \
  --images ../images \
  --output-dir .
```

This writes a self-contained `palettes.html` table. It includes theme files, names, the standard color fields, links to the primary city's Python and Go examples, and browser-side sorting and filtering. Theme-file links are relative to the generated HTML file.

By default only the standard color fields are shown. Add selected fields explicitly:

```sh
./tools/bin/examples palettes --city "Copenhagen" --dynamic poi_color,poi_icon_color
```

Or include all non-reserved fields found in the theme JSON files and optionally add specific fields:

```sh
./tools/bin/examples palettes --city "Copenhagen" --extended --dynamic custom_field
```

With Chrome or Chromium installed, `--jpg` also writes a screenshot beside the HTML file, using the same base name:

```sh
./tools/bin/examples palettes --city "Copenhagen" --jpg
```

The browser can be selected with `M2P_CHROME`, `CHROME_PATH`, or `CHROMIUM_PATH`.

### Run the complete workflow

```sh
./tools/bin/examples all \
  --city "Copenhagen" \
  --themes ../../themes \
  --sources ./sources \
  --images ./images \
  --output-dir . \
  --create
```

`all` runs image collection and validation first, then generates Markdown and the palette HTML. If image validation fails, later outputs are not generated.

## Input and output layout

The default working layout is:

```text
themes/
  theme_name.json
sources/
  go/
    <city>-<theme>-<distance>-<width>-<height>-72q-<timestamp>.png
    <city>-<theme>-<distance>-<width>-<height>-300q-<timestamp>.png
  python/
    web/
      <city>_<theme>_<timestamp>.png
    standard/
      <city>_<theme>_<timestamp>.png
images/
  go/web/
  go/standard/
  python/web/
  python/standard/
```

Go filenames identify quality with `72q` (web) or `300q` (standard). Python filenames are collected from the `web` and `standard` source directories. Timestamps are replaced with `example` in the copied catalog filenames. Theme names are resolved against both theme filenames and sanitized theme display names.

Each theme JSON must at least be valid JSON and should provide `name` and `description`. The palette generator reads the standard color keys `bg`, `text`, `gradient_color`, `water`, `parks`, `road_motorway`, `road_primary`, `road_secondary`, `road_tertiary`, `road_residential`, and `road_default`; additional keys can be shown with `--extended` or `--dynamic`.

## Development

Run the normal quality checks:

```sh
make fmt
make vet
make test
```

The combined CI-style check is:

```sh
make check
```

It runs `gofmt` validation, `go vet`, and the complete test suite. Other useful targets include:

```sh
make help       # list targets
make test-v     # verbose tests
make cover      # write coverage.out and open an HTML report
make tidy       # synchronize go.mod and go.sum
make clean      # remove binaries and coverage.out
```

The Go module is `m2p-themes`. Application entry points live under `cmd/`; reusable implementation is under `internal/`. Keep generated files and source-image fixtures out of unit tests unless the test explicitly needs them; the test suite creates temporary fixtures for filesystem workflows.

## Troubleshooting

- `--city is required`: provide the city used by the image filenames, for example `--city "Copenhagen"`.
- `images directory does not exist (use --create)`: add `--create` when initializing a new catalog.
- `missing primary image` or `incomplete image set`: check the city spelling, theme filename/display name, quality marker, and all four program/quality variants.
- `unrecognized source filename`: rename the source file to match the Go or Python naming conventions above.
- `--jpg requested but no Chrome/Chromium executable was found`: install Chrome/Chromium or set one of the browser-path environment variables.


## AI/LLM Use

* Codex was used at times during development of this code