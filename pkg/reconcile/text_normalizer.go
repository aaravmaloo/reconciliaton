package reconcile

import (
	"bufio"
	"io"
	"sort"
	"strings"
)

type TextNormalizer struct{}

func (n *TextNormalizer) Normalize(r io.Reader, ignoreCase bool) ([]string, error) {
	var lines []string
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		line := scanner.Text()
		if ignoreCase {
			line = strings.ToLower(line)
		}
		lines = append(lines, line)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	sort.Strings(lines)
	return lines, nil
}
