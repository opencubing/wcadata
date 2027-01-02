package chart

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"strconv"
	"strings"
)

func CSV(c *Chart) ([]byte, error) {
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	if err := w.Write(c.Head); err != nil {
		return nil, err
	}
	row := make([]string, len(c.Head))
	for _, values := range c.Rows {
		if len(values) != len(row) {
			return nil, fmt.Errorf("row has %d fields, expected %d", len(values), len(row))
		}
		for i, value := range values {
			row[i] = csvCell(value)
		}
		if err := w.Write(row); err != nil {
			return nil, err
		}
	}
	w.Flush()
	return buf.Bytes(), w.Error()
}

func csvCell(value string) string {
	// CSV quoting does not stop spreadsheets from evaluating a cell as a formula.
	text := strings.TrimSpace(value)
	if text == "" || !strings.ContainsRune("=+-@", rune(text[0])) {
		return value
	}
	if text[0] == '+' || text[0] == '-' {
		number := strings.TrimSuffix(text, "%")
		if number == text {
			number = strings.TrimSuffix(text, " pp")
		}
		if _, err := strconv.ParseFloat(number, 64); err == nil {
			return value
		}
	}
	return "'" + value
}
