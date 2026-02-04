# Reconciliation Tool

A robust Go-based utility for comparing two files with content normalization. It ensures that files are compared based on their logical content rather than their physical structure (like line order).

## Features

| Feature | Description |
| :--- | :--- |
| **Normalization** | Aligns data by sorting lines or records before comparison. |
| **Format Support** | Supports TXT, CSV, and JSON out of the box. |
| **Fuzzy Matching** | Optional case-insensitive comparison mode. |
| **Visual Diff** | Color-coded output highlighting Matches, Mismatches, Missing, and Extra lines. |
| **Auto-Detection** | Automatically detects file format based on extension. |

## Usage

### Commands

| Command | Description |
| :--- | :--- |
| `go run cmd/reconcile/main.go <file1> <file2>` | Compare two files with default settings. |
| `-ignore-case` | Perform case-insensitive comparison. |
| `-format <format>` | Manually specify format (`text`, `csv`, `json`). |

### Example Output

```text
Differences found:
  [MATCH] apple
  [MATCH] banana
  [MATCH] cherry
  [MISMATCH] date != fig
  [MISSING] elderberry
```

## Algorithm

The reconciliation process follows these steps:

1. **Format Detection**: Determines the file type (TXT, CSV, or JSON).
2. **Normalization**:
   - **TXT**: Trims lines, handles casing if requested, and sorts lines alphabetically.
   - **CSV**: Parses rows, handles casing, and sorts rows as joined strings.
   - **JSON**: Decodes the structure, sorts object keys recursively, and flattens data for comparison.
3. **Comparison**: Performs a line-by-line comparison of the normalized streams.
4. **Reporting**: Identifies matching and differing segments, generating a colorized report for the user.

## Requirements

- Go 1.18+
- `github.com/fatih/color` for CLI aesthetics.
