package export

import (
	"bytes"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
)

func TestReadRows(t *testing.T) {
	tests := []struct {
		name, input string
		columns     []string
		want        []string // values joined with "|"
		wantErr     string
	}{
		{"requested order", "a\tb\tc\n1\t2\t3\n", []string{"c", "a"}, []string{"3|1"}, ""},
		{"columns moved", "c\tb\ta\n3\t2\t1\n", []string{"c", "a"}, []string{"3|1"}, ""},
		{"empty, NULL and quoted values", "a\tb\n\tNULL\n\"x\t\n", []string{"a", "b"}, []string{"|NULL", "\"x|"}, ""},
		{"no final newline", "a\n1\n2", []string{"a"}, []string{"1", "2"}, ""},
		{"header only", "a\n", []string{"a"}, nil, ""},
		{"empty file", "", []string{"a"}, nil, "no header"},
		{"missing column", "a\n1\n", []string{"b"}, nil, `no column "b"`},
		{"repeated column in header", "a\ta\n1\t2\n", []string{"a"}, nil, "repeated"},
		{"repeated column in request", "a\n1\n", []string{"a", "a"}, nil, "repeated"},
		{"too few fields", "a\tb\n1\t2\n3\n", []string{"a"}, []string{"1"}, "row 2: 1 fields, want 2"},
		{"too many fields", "a\tb\n1\t2\t3\n", []string{"a"}, nil, "row 1: 3 fields, want 2"},
		{"row too long", "a\n" + strings.Repeat("x", maxLine+1), []string{"a"}, nil, "too long"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got []string
			err := readRows(strings.NewReader(tt.input), tt.columns, func(values [][]byte) error {
				got = append(got, string(bytes.Join(values, []byte("|"))))
				return nil
			})
			if !slices.Equal(got, tt.want) {
				t.Errorf("got rows %q, want %q", got, tt.want)
			}
			if tt.wantErr == "" && err != nil || tt.wantErr != "" && (err == nil || !strings.Contains(err.Error(), tt.wantErr)) {
				t.Errorf("got error %v, want %q", err, tt.wantErr)
			}
		})
	}
}

func TestReadRowsStopsOnCallbackError(t *testing.T) {
	stop := errors.New("stop")
	calls := 0
	err := readRows(strings.NewReader("a\n1\n2\n"), []string{"a"}, func([][]byte) error {
		calls++
		return stop
	})
	if !errors.Is(err, stop) || calls != 1 {
		t.Errorf("got %v after %d calls", err, calls)
	}
}

// FuzzReadRows compares the reader with a direct split of each line.
func FuzzReadRows(f *testing.F) {
	f.Add("1\t2\t3\n4\t5\t6\n")
	f.Add("\t\t\n\n")
	f.Add("1\t2\n")
	f.Add("1\t2\t3\r\n")
	f.Fuzz(func(t *testing.T, body string) {
		if len(body) >= maxLine {
			t.Skip()
		}
		var want []string
		valid := true
		for line := range strings.Lines(body) {
			line = strings.TrimSuffix(strings.TrimSuffix(line, "\n"), "\r")
			fields := strings.Split(line, "\t")
			if len(fields) != 3 {
				valid = false
				break
			}
			want = append(want, fields[2]+"\t"+fields[0])
		}

		var got []string
		err := readRows(strings.NewReader("a\tb\tc\n"+body), []string{"c", "a"}, func(values [][]byte) error {
			got = append(got, string(bytes.Join(values, []byte("\t"))))
			return nil
		})
		if (err == nil) != valid || !slices.Equal(got, want) {
			t.Errorf("body %q: got %q, %v; want %q, valid %v", body, got, err, want, valid)
		}
	})
}

func BenchmarkReadRows(b *testing.B) {
	// Same columns as the results table of the export, with made-up rows.
	var data bytes.Buffer
	data.WriteString("id\tpos\tbest\taverage\tcompetition_id\tround_type_id\tevent_id\tperson_name\tperson_id\tformat_id\tregional_single_record\tregional_average_record\tperson_country_id\n")
	const rows = 100_000
	for i := range rows {
		fmt.Fprintf(&data, "%d\t15\t1968\t2128\tMadeUpOpen2007\t1\t333\tMade Up Person\t2007MADE01\ta\tNULL\tNULL\tNowhere\n", i)
	}
	b.SetBytes(int64(data.Len()))
	b.ReportAllocs()
	for b.Loop() {
		err := readRows(bytes.NewReader(data.Bytes()), []string{"best", "average", "competition_id", "event_id", "person_id"}, func([][]byte) error { return nil })
		if err != nil {
			b.Fatal(err)
		}
	}
	b.ReportMetric(float64(b.N)*rows/b.Elapsed().Seconds(), "rows/s")
}
