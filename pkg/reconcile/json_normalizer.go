package reconcile

import (
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strings"
)

type JSONNormalizer struct{}

func (n *JSONNormalizer) Normalize(r io.Reader, ignoreCase bool) ([]string, error) {
	var data interface{}
	decoder := json.NewDecoder(r)
	if err := decoder.Decode(&data); err != nil {
		return nil, err
	}

	var results []string
	if err := n.processJSON(data, ignoreCase, &results); err != nil {
		return nil, err
	}

	sort.Strings(results)
	return results, nil
}

func (n *JSONNormalizer) processJSON(data interface{}, ignoreCase bool, results *[]string) error {
	switch v := data.(type) {
	case map[string]interface{}:
		var keys []string
		for k := range v {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			val := v[k]
			valStr := fmt.Sprintf("%v", val)
			if ignoreCase {
				valStr = strings.ToLower(valStr)
			}
			*results = append(*results, fmt.Sprintf("%s: %s", k, valStr))
		}
	case []interface{}:
		for _, item := range v {
			if err := n.processJSON(item, ignoreCase, results); err != nil {
				return err
			}
		}
	default:
		valStr := fmt.Sprintf("%v", v)
		if ignoreCase {
			valStr = strings.ToLower(valStr)
		}
		*results = append(*results, valStr)
	}
	return nil
}
