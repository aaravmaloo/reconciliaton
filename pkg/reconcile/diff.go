package reconcile

import (
	"fmt"

	"github.com/fatih/color"
)

func (r *Reconciler) Compare(fileA, fileB []string) DiffResult {
	result := DiffResult{IsIdentical: true}

	maxLen := len(fileA)
	if len(fileB) > maxLen {
		maxLen = len(fileB)
	}

	for i := 0; i < maxLen; i++ {
		if i < len(fileA) && i < len(fileB) {
			if fileA[i] == fileB[i] {
				result.Lines = append(result.Lines, DiffLine{Type: LineMatch, Content: fileA[i], Index: i})
			} else {
				result.IsIdentical = false
				result.Lines = append(result.Lines, DiffLine{Type: LineMismatch, Content: fmt.Sprintf("%s != %s", fileA[i], fileB[i]), Index: i})
			}
		} else if i < len(fileA) {
			result.IsIdentical = false
			result.Lines = append(result.Lines, DiffLine{Type: LineMissing, Content: fileA[i], Index: i})
		} else {
			result.IsIdentical = false
			result.Lines = append(result.Lines, DiffLine{Type: LineExtra, Content: fileB[i], Index: i})
		}
	}

	return result
}

func (r *Reconciler) PrintDiff(result DiffResult) {
	if result.IsIdentical {
		color.Green("Files are identical.")
		return
	}

	color.Yellow("Differences found:")
	for _, line := range result.Lines {
		switch line.Type {
		case LineMatch:
			color.Green("  [MATCH] %s", line.Content)
		case LineMismatch:
			color.Red("  [MISMATCH] %s", line.Content)
		case LineMissing:
			color.Yellow("  [MISSING] %s", line.Content)
		case LineExtra:
			color.Cyan("  [EXTRA] %s", line.Content)
		}
	}
}
