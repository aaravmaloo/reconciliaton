package reconcile

import (
	"encoding/csv"
	"io"
	"sort"
	"strings"
)

type CSVNormalizer struct{}

func (n *CSVNormalizer) Normalize(r io.Reader, ignoreCase bool) ([]string, error) {
	reader := csv.NewReader(r)
	records, err := reader.ReadAll()
	if err != nil {
		return nil, err
	}

	var formattedRecords []string
	for _, record := range records {
		var fields []string
		for _, field := range record {
			if ignoreCase {
				field = strings.ToLower(field)
			}
			fields = append(fields, field)
		}
		formattedRecords = append(formattedRecords, strings.Join(fields, ","))
	}

	sort.Strings(formattedRecords)
	return formattedRecords, nil
}
