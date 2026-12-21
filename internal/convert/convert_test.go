package convert

import (
	"compress/gzip"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

// Spaces separate fields, and "~" is a space inside one.
var fixture = map[string]string{
	"continents": "id name\n_E East\n_W West",
	"countries":  "id iso2 name continent_id\nAland AA A~Land _E\nBland BB B~Land _E\nCland CC C~Land _W",
	"events":     "id format name rank\n333mbf multi Multi 180\n333 time Cube 10\n333fm number Moves 80",
	"persons": "name gender wca_id sub_id country_id\n" +
		"Dee f 2001DEED01 1 Aland\n" +
		"Old~Dee m 2001DEED01 2 Cland\n" +
		"Ann f 2001ANNN01 1 Aland\n" +
		"Bob m 2002BOBB01 1 Bland\n" +
		"Cat f 2003CATT01 1 Cland\n" +
		"Eve NULL 2003EVEE01 1 Aland",
	"competitions": "country_id id name year month day\nBland C2 Second 2021 1 5\nCland C1 First 2020 12 31\nAland C3 Third 2021 6 1\nAland C4 Future 2030 1 1",
	"results": "person_id competition_id event_id best average person_country_id round_type_id regional_single_record regional_average_record id\n" +
		"2001ANNN01 C2 333 900 1100 Aland 2 NULL NULL 101\n" +
		"2001ANNN01 C1 333 1000 1200 Aland f NR NR 102\n" +
		"2002BOBB01 C1 333 900 0 Bland 2 NULL NULL 103\n" +
		"2001DEED01 C1 333 950 -1 Cland 2 NULL NULL 104\n" +
		"2001DEED01 C2 333 970 0 Aland 2 NULL NULL 105\n" +
		"2003CATT01 C3 333 800 1100 Cland c NULL WR 106\n" +
		"2003CATT01 C1 333 800 1500 Cland 1 WR WR 107\n" +
		"2003EVEE01 C2 333 -1 -1 Aland 2 NULL NULL 108\n" +
		"2003EVEE01 C3 333 -2 0 Aland 2 NULL NULL 109\n" +
		"2001ANNN01 C2 333fm 25 2633 Aland 2 NULL NULL 110\n" +
		"2001ANNN01 C2 333mbf 970360001 0 Aland 2 NULL NULL 111\n" +
		"2002BOBB01 C2 333mbf 1970299999 0 Bland 2 NULL NULL 112",
	"result_attempts": "attempt_number result_id value\n" +
		"1 101 900\n2 101 -1\n3 101 -2\n4 101 0\n" +
		"1 106 800\n2 106 1200\n1 107 800\n" +
		"5 101 1100\n1 108 -1\n1 109 -2\n1 110 25\n2 110 -1\n1 111 970360001",
	"ranks_single": "person_id event_id best world_rank continent_rank country_rank\n" +
		"2003CATT01 333 800 1 1 1\n" +
		"2002BOBB01 333 900 2 1 1\n" +
		"2001ANNN01 333 900 2 1 1\n" +
		"2001DEED01 333 950 4 3 2\n" +
		"2001ANNN01 333fm 25 1 1 1\n" +
		"2001ANNN01 333mbf 970360001 1 1 1\n" +
		"2002BOBB01 333mbf 1970299999 2 2 1",
	"ranks_average": "person_id event_id best world_rank continent_rank country_rank\n" +
		"2001ANNN01 333 1100 1 1 1\n" +
		"2003CATT01 333 1100 1 1 1\n" +
		"2001ANNN01 333fm 2633 1 1 1",
}

func writeExport(t *testing.T, tables map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, text := range tables {
		f, err := os.Create(filepath.Join(dir, name+".tsv.gz"))
		if err != nil {
			t.Fatal(err)
		}
		w := gzip.NewWriter(f)
		strings.NewReplacer(" ", "\t", "~", " ").WriteString(w, text+"\n")
		if err := w.Close(); err != nil {
			t.Fatal(err)
		}
		f.Close()
	}
	return dir
}

func list(t *testing.T, s *snapshot.Snapshot, event string, kind snapshot.Kind, year int) []string {
	t.Helper()
	i := slices.IndexFunc(s.Events, func(e snapshot.Event) bool { return e.ID == event })
	r, err := s.Ranking(i, kind, year)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for j, result := range r.Result {
		person := s.ResultPerson[result]
		entry := fmt.Sprintf("%s %d %s %s", s.PersonName.At(int(person)), s.Values(kind)[result], s.CompetitionID.At(int(s.ResultCompetition[result])), s.Countries[r.Country(j)].ISO2)
		if !r.WorldBest(j) {
			entry += " !world"
		}
		if !r.ContinentBest(j) {
			entry += " !continent"
		}
		out = append(out, entry)
	}
	return out
}

func TestConvert(t *testing.T) {
	date := time.Date(2022, 1, 2, 3, 4, 5, 0, time.UTC)
	converted, err := Convert(writeExport(t, fixture), date)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "test.snap")
	if err := converted.Write(path); err != nil {
		t.Fatal(err)
	}
	s, err := snapshot.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	if !s.ExportDate.Equal(date) || s.FirstYear != 2020 || s.LastYear != 2021 {
		t.Errorf("date %v, years %d-%d", s.ExportDate, s.FirstYear, s.LastYear)
	}
	if s.Events[0].ID != "333" || s.Events[2].Format != "multi" {
		t.Errorf("events = %+v, want them in official order", s.Events)
	}
	if country := s.Countries[s.PersonCountry[1]]; s.PersonName.At(1) != "Dee" || country.ISO2 != "AA" {
		t.Errorf("person 1 is %s from %s, want the current name and country", s.PersonName.At(1), country.ISO2)
	}
	if want := []uint16{2, 1, 0, 0}; !slices.Equal(s.CompetitionCountry, want) {
		t.Errorf("competition countries = %v, want %v", s.CompetitionCountry, want)
	}
	if want := []snapshot.GenderYear{{Women: 3, Known: 4}, {Women: 3, Known: 4}}; !slices.Equal(s.GenderByYear, want) {
		t.Errorf("world gender by year = %v, want %v", s.GenderByYear, want)
	}

	flags := map[string]snapshot.Flags{}
	if want := []uint8{0, 0, 0, 1, 2, 0, 0, 2, 0, 1, 1, 0}; !slices.Equal(s.ResultValidAttempts, want) {
		t.Errorf("valid attempts = %v, want %v", s.ResultValidAttempts, want)
	}
	if want := []uint32{2, 0, 0, 0, 1}; !slices.Equal(s.PersonDNFs, want) {
		t.Errorf("DNFs per person = %v, want %v", s.PersonDNFs, want)
	}
	from, to := s.EventResults(0)
	for i := from; i < to; i++ {
		if f := s.ResultFlags[i]; f != 0 {
			flags[s.PersonName.At(int(s.ResultPerson[i]))+" "+s.CompetitionID.At(int(s.ResultCompetition[i]))] = f
		}
	}
	if want := (map[string]snapshot.Flags{
		"Cat C1": snapshot.FirstRound | snapshot.SingleRecord | snapshot.AverageRecord,
		"Cat C3": snapshot.FinalRound | snapshot.AverageRecord,
		"Ann C1": snapshot.FinalRound,
	}); to-from != 9 || !maps.Equal(flags, want) {
		t.Errorf("%d results with flags %v, want 9 with %v", to-from, flags, want)
	}

	for _, tt := range []struct {
		event string
		kind  snapshot.Kind
		year  int
		want  []string
	}{
		// Bob's 900 came before Ann's.
		{"333", snapshot.Single, 0, []string{"Cat 800 C1 CC", "Bob 900 C1 BB", "Ann 900 C2 AA", "Dee 950 C1 CC", "Dee 970 C2 AA !world"}},
		{"333", snapshot.Average, 0, []string{"Ann 1100 C2 AA", "Cat 1100 C3 CC"}},
		{"333", snapshot.Single, 2020, []string{"Cat 800 C1 CC", "Bob 900 C1 BB", "Dee 950 C1 CC", "Ann 1000 C1 AA"}},
		{"333", snapshot.Single, 2021, []string{"Cat 800 C3 CC", "Ann 900 C2 AA", "Dee 970 C2 AA"}},
		{"333", snapshot.Average, 2020, []string{"Ann 1200 C1 AA", "Cat 1500 C1 CC"}},
		{"333fm", snapshot.Average, 0, []string{"Ann 2633 C2 AA"}},
		{"333fm", snapshot.Single, 2020, nil},
		{"333mbf", snapshot.Single, 0, []string{"Ann 970360001 C2 AA", "Bob 1970299999 C2 BB"}},
		{"333mbf", snapshot.Average, 0, nil},
	} {
		if got := list(t, s, tt.event, tt.kind, tt.year); !slices.Equal(got, tt.want) {
			t.Errorf("%s kind %d year %d:\n got %q\nwant %q", tt.event, tt.kind, tt.year, got, tt.want)
		}
	}
	for _, year := range []int{-1, 1, 2019, 2022} {
		if _, err := s.Ranking(0, snapshot.Single, year); err == nil {
			t.Errorf("year %d has a ranking", year)
		}
	}
}

func TestConvertRejectsUnknownData(t *testing.T) {
	tests := []struct{ name, table, row, wantErr string }{
		{"person", "results", "2009NONE01 C1 333 1 1 Aland 1 NULL NULL", "unknown person"},
		{"competition", "results", "2001ANNN01 C9 333 1 1 Aland 1 NULL NULL", "unknown competition"},
		{"event", "results", "2001ANNN01 C1 999 1 1 Aland 1 NULL NULL", "unknown event"},
		{"represented country", "results", "2001ANNN01 C1 333 1 1 Nowhere 1 NULL NULL", "unknown country"},
		{"result value", "results", "2001ANNN01 C1 333 NULL 1 Aland 1 NULL NULL", "invalid syntax"},
		{"result too large", "results", "2001ANNN01 C1 333 3000000000 1 Aland 1 NULL NULL", "out of range"},
		{"round type", "results", "2001ANNN01 C1 333 1 1 Aland x NULL NULL", "unknown round type"},
		{"orphan attempt", "result_attempts", "1 999 1000", "unknown result ID"},
		{"invalid attempt", "result_attempts", "6 101 NULL", "invalid syntax"},
		{"country", "persons", "Zed m 2009ZEDD01 1 Nowhere", "unknown country"},
		{"WCA ID", "persons", "Zed m 2009ZED 1 Aland", "10 characters"},
		{"repeated person", "persons", "Ann f 2001ANNN01 1 Aland", "repeated"},
		{"date", "competitions", "Aland C5 Fifth 2021 13 1", "date"},
		{"venue country", "competitions", "Nowhere C5 Fifth 2021 12 1", "unknown country"},
		{"gender code", "persons", "Zed x 2009ZEDD01 1 Aland", "unknown gender code"},
		{"continent", "countries", "Dland DD D~Land _N", "unknown continent"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tables := maps.Clone(fixture)
			row := tt.row
			if tt.table == "results" {
				row += " 900"
			}
			tables[tt.table] += "\n" + row
			_, err := Convert(writeExport(t, tables), time.Now())
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("got error %v, want %q", err, tt.wantErr)
			}
		})
	}
}

func TestCheckRanks(t *testing.T) {
	tests := []struct {
		name, old, new string
		want           []string
	}{
		{"equal", "", "", nil},
		{"other rank", "333 950 4 3 2", "333 950 4 3 3", []string{"got {value:950 world:4 continent:3 country:2}"}},
		{"other person", "2001DEED01 333 950", "2003EVEE01 333 950", []string{"2003EVEE01: missing", "2001DEED01: got"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tables := maps.Clone(fixture)
			tables["ranks_single"] = strings.Replace(tables["ranks_single"], tt.old, tt.new, 1)
			dir := writeExport(t, tables)
			s, err := Convert(dir, time.Now())
			if err != nil {
				t.Fatal(err)
			}
			compared, differences, err := CheckRanks(dir, s)
			if err != nil || compared != 10 || len(differences) != len(tt.want) {
				t.Fatalf("compared %d, differences %q, error %v", compared, differences, err)
			}
			for i, want := range tt.want {
				if !strings.Contains(differences[i], want) {
					t.Errorf("got %q, want %q", differences[i], want)
				}
			}
		})
	}
}
