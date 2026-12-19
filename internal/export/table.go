package export

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"fmt"
	"io"
	"os"
	"slices"
)

// maxLine is the longest accepted row, in bytes. Competition descriptions are
// free text.
const maxLine = 1 << 20

// ReadTable calls fn for each row of a table saved by Download, with the values
// of the given columns in that order. Columns are matched by header name.
//
// Values are the raw text of the export, where "NULL" means no value. They are
// only valid until fn returns. The checksum is verified at the end of the file,
// so rows already seen must be discarded if ReadTable returns an error.
func ReadTable(dir, table string, columns []string, fn func(values [][]byte) error) error {
	f, err := os.Open(tablePath(dir, table))
	if err != nil {
		return err
	}
	defer f.Close()
	gz, err := gzip.NewReader(bufio.NewReaderSize(f, 256<<10))
	if err != nil {
		return fmt.Errorf("read table %s: %w", table, err)
	}
	if err := readRows(gz, columns, fn); err != nil {
		return fmt.Errorf("read table %s: %w", table, err)
	}
	return nil
}

func readRows(r io.Reader, columns []string, fn func(values [][]byte) error) error {
	lines := bufio.NewScanner(r)
	lines.Buffer(make([]byte, 256<<10), maxLine)
	if !lines.Scan() {
		if err := lines.Err(); err != nil {
			return err
		}
		return fmt.Errorf("no header")
	}
	header := bytes.Split(bytes.Clone(lines.Bytes()), []byte{'\t'})

	// position[i] is the place of header field i in values, or -1.
	position := make([]int, len(header))
	found := 0
	for i, name := range header {
		position[i] = slices.Index(columns, string(name))
		if position[i] >= 0 {
			found++
		}
	}
	for _, column := range columns {
		if !slices.ContainsFunc(header, func(name []byte) bool { return string(name) == column }) {
			return fmt.Errorf("no column %q", column)
		}
	}
	if found != len(columns) {
		return fmt.Errorf("repeated columns in header or request")
	}

	values := make([][]byte, len(columns))
	for row := 1; lines.Scan(); row++ {
		rest := lines.Bytes()
		for i, p := range position {
			tab := bytes.IndexByte(rest, '\t')
			if last := i == len(position)-1; last != (tab < 0) {
				return fmt.Errorf("row %d: %d fields, want %d", row, bytes.Count(lines.Bytes(), []byte{'\t'})+1, len(position))
			}
			value := rest
			if tab >= 0 {
				value, rest = rest[:tab], rest[tab+1:]
			}
			if p >= 0 {
				values[p] = value
			}
		}
		if err := fn(values); err != nil {
			return fmt.Errorf("row %d: %w", row, err)
		}
	}
	return lines.Err()
}
