package snapshot

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestOpenRejectsBadFiles(t *testing.T) {
	s := &Snapshot{
		PersonID:            []PersonID{PersonID([]byte("2001ANNN01"))},
		PersonCountry:       []uint16{0},
		PersonDNFs:          []uint32{0},
		CompetitionDate:     []uint32{20200101},
		CompetitionCountry:  []uint16{0},
		GenderByYear:        []GenderYear{{Women: 1, Known: 1}},
		ResultPerson:        []uint32{0},
		ResultCountry:       []uint16{0},
		ResultCompetition:   []uint32{0},
		ResultSingle:        []int32{900},
		ResultAverage:       []int32{0},
		ResultFlags:         []Flags{0},
		ResultValidAttempts: []uint8{2},
	}
	s.Events = []Event{{ID: "333"}}
	s.Countries = []Country{{ISO2: "AA"}}
	s.PersonName.Append("Ann")
	s.CompetitionID.Append("C1")
	s.CompetitionName.Append("First")
	s.BuildRankings([]uint8{0})
	path := filepath.Join(t.TempDir(), "good.snap")
	if err := s.Write(path); err != nil {
		t.Fatal(err)
	}
	good, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct{ name, data, wantErr string }{
		{"good", string(good), ""},
		{"empty", "", "empty"},
		{"other file", "<!doctype html>.........", "not a snapshot"},
		{"other version", strings.Replace(string(good), "\n"+string(rune(formatVersion)), "\n\x63", 1), "format version 99"},
		{"cut header", string(good[:40]), "truncated header"},
		{"cut columns", string(good[:len(good)-8]), "truncated"},
		{"other column", strings.Replace(string(good), `"result single"`, `"result double"`, 1), "misplaced"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "x.snap")
			if err := os.WriteFile(path, []byte(tt.data), 0o644); err != nil {
				t.Fatal(err)
			}
			s, err := Open(path)
			if tt.wantErr == "" {
				if err != nil {
					t.Fatal(err)
				}
				if name := s.PersonName.At(0); name != "Ann" {
					t.Errorf("name = %q", name)
				}
				s.Close()
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("got error %v, want %q", err, tt.wantErr)
			}
		})
	}
}

func TestWriteRejectsIncompleteColumns(t *testing.T) {
	dir := t.TempDir()
	s := &Snapshot{ResultPerson: []uint32{0}}
	if err := s.Write(filepath.Join(dir, "x.snap")); err == nil {
		t.Error("a snapshot with missing columns was written")
	}
	if left, _ := os.ReadDir(dir); len(left) != 0 {
		t.Errorf("left %v", left)
	}
}

func TestPrune(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "snapshots"), 0o755); err != nil {
		t.Fatal(err)
	}
	other := filepath.Join(dir, "snapshots", "20200101T000000Z.v0.snap")
	for _, name := range []string{"20200104T000000Z", "20200101T000000Z", "20200103T000000Z", "20200102T000000Z"} {
		if err := os.WriteFile(Path(dir, name), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(other, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := Prune(dir, 2); err != nil {
		t.Fatal(err)
	}
	got, _ := filepath.Glob(filepath.Join(dir, "snapshots", "*"))
	want := []string{other, Path(dir, "20200103T000000Z"), Path(dir, "20200104T000000Z")}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("kept\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if err := Prune(t.TempDir(), 2); err != nil {
		t.Errorf("empty directory: %v", err)
	}
}
