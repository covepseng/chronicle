# Chronicle

Chronicle is a CLI tool that turns a raw [Apple Privacy Portal](https://privacy.apple.com/) iCloud Photos export into a deduplicated, chronologically organized library.

![Chronicle](static/imgs/og-image-readme.svg)

## The problem

Apple's [Data and Privacy portal](https://privacy.apple.com/) lets you request a full export of your iCloud Photos library. It's the right way to get your data out without paying for iCloud storage indefinitely — but the export itself is, as delivered, barely usable:

- Apple splits the library into a series of large zip archives, each capped at a fixed size, with **no chronological structure** inside or across them. A single day's photos can be split across two different archives; a single archive can span over a decade.
- Live Photos arrive as **two separate files** (a HEIC and a MOV) with no obvious link between them other than internal metadata.
- Because exports can be requested multiple times, or arrive in multiple batches, the **same asset can appear more than once** across archives, with no built-in way to detect that.
- File and directory naming gives no usable signal — sorting by filename or folder does not sort by date taken.

The practical result: you're left with tens of thousands of files across dozens of folders, no way to browse them by year, and no way to know what's a duplicate without opening every file.

## What Chronicle does

Chronicle walks an extracted export tree, reads the *actual* media metadata (not filenames or folder structure), and rebuilds the library as:

```
target/
  2019/
    photos/
    video/
  2021/
    photos/
    video/
  Unknown/
    photos/
    video/
  index.json
```

Specifically, it:

- **Extracts real capture dates** via `exiftool`, with a priority chain per asset type (`SubSecDateTimeOriginal` → `DateTimeOriginal` → `CreateDate` for photos; `CreationDate` → `MediaCreateDate` → `TrackCreateDate` → `CreateDate` for video). Assets with no usable date in a sane range are routed to an `Unknown/` bucket instead of being silently mis-sorted.
- **Pairs Live Photos.** A video is matched to its still image via a shared `ContentIdentifier`, falling back to a shared filename (sans extension), if the identifier is missing. Matched pairs are kept together under `photos/<year>/` rather than being split across `photos/` and `video/`.
- **Deduplicates across runs.** Each asset is keyed by its Apple `PhotoIdentifier`/`ContentIdentifier` (or a SHA-256 of its contents, if neither is present), and checked against a persistent `index.json` at the root of the target directory. Re-running Chronicle against a new export batch — or the same one twice — won't recopy or duplicate anything already indexed.
- **Processes directories concurrently.** `exiftool` is invoked once per source directory (not once per file) to keep startup overhead manageable on libraries with tens of thousands of files, and directories are distributed across a configurable worker pool.
- **Never overwrites on name collision.** If two distinct assets would land on the same destination filename, the second is suffixed `(1)`, `(2)`, etc. Original filenames are otherwise preserved.
- **Optionally verifies copies.** With `--verify-copy`, Chronicle hashes both source and destination after copying and aborts the copy if they don't match.
- **Supports a dry run.** `--dry-run` walks the whole pipeline — metadata extraction, dedup checks, year/type classification — without writing anything, so you can sanity-check the outcome before committing to a real run.

## Installation

### Prerequisites

- A Go toolchain (see `go.mod` for the minimum version)
- [`exiftool`](https://exiftool.org/) available on `PATH`
  - Debian/Ubuntu: `sudo apt-get install -y libimage-exiftool-perl`
  - macOS: `brew install exiftool`

### Build

```bash
go build -o chronicle ./cmd/chronicle
```

## Usage

```bash
./chronicle --source ./icloud-export --target ./photo-library --dry-run
```

Once you've reviewed the dry-run output:

```bash
./chronicle --source ./icloud-export --target ./photo-library --workers 8 --verify-copy
```

### Flags

| Flag | Default | Description |
|---|---|---|
| `--source` | *(required)* | Root directory of the extracted iCloud export |
| `--target` | *(required)* | Destination root for the organized library |
| `--workers` | `8` | Number of source directories processed concurrently |
| `--dry-run` | `false` | Run the full pipeline without copying or writing the index |
| `--verify-copy` | `false` | Hash source and destination after each copy and fail on mismatch |

## Notes

- **`index.json` is the source of truth for dedup state.** Back it up alongside your library if you intend to run Chronicle again later against new export batches — deleting it will cause everything to be treated as new on the next run.
- Live Photo detection depends on `ContentIdentifier` metadata surviving the export; if Apple strips it for a given pair, Chronicle falls back to matching on shared filename, which is reliable for unmodified exports but may miss pairs that were renamed.
- Progress is logged every 5 seconds during processing, and a final summary (processed / copied / skipped / errors / photos / videos / live photos / duration) is printed at the end of the run.
- Logging is structured JSON (`slog`), suitable for piping into `jq` or a log aggregator.

## License

See [`LICENSE`](./LICENSE) for terms.
