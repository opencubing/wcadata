package web

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

func TestEventSolveDownloads(t *testing.T) {
	data := sectionsSnapshot(4, []uint32{20210101, 20220101}, []testResult{
		{0, 0, 0, 900, 1000, snapshot.FirstRound},
		{0, 0, 0, 800, 0, snapshot.FinalRound},
		{0, 1, 0, 900, -1, 0},
		{0, 1, 1, 1200, 0, 0},
		{0, 1, 2, -1, -1, 0},
		{1, 1, 1, 500, 0, 0},
		{2, 0, 1, 1800, 0, 0},
	})
	data.Countries = append(data.Countries, snapshot.Country{ISO2: "FR", Name: "Cland", Continent: 0})
	data.CompetitionCountry = []uint16{1, 0}
	data.ResultCountry[0], data.ResultCountry[1], data.ResultCountry[6] = 1, 1, 2
	data.ResultValidAttempts = []uint8{5, 2, 3, 4, 0, 1, 7}
	h, err := New(data, "v1", "https://example.com")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		path string
		want string
	}{
		{"/events", `href="#solves-by-continent"`},
		{"/chart-data/events/solves-by-country.csv", "Country,Valid attempts,World share\nBland,12,54.5%\nCland,7,31.8%\nAland,3,13.6%\n"},
		{"/chart-data/events/solves-by-continent.csv", "Continent,Valid attempts,World share\nNorth America,12,54.5%\nAsia,10,45.5%\n"},
		{"/chart-data/events/solves-by-person.csv", "Competitor,Valid attempts,WCA ID\nP1,12,2020TE0001\nP0,10,2020TE0000\n"},
		{"/events/333", `href="#solves-by-country"`},
		{"/events/333", `href="#solves-by-person"`},
		{"/chart-data/events/333/solves-by-country.csv", "Country,Valid solves,World share\nBland,11,78.6%\nAland,3,21.4%\n"},
		{"/chart-data/events/333/solves-by-person.csv", "Competitor,Valid solves,WCA ID\nP0,10,2020TE0000\nP1,4,2020TE0001\n"},
		{"/chart-data/events/222/solves-by-person.csv", "Competitor,Valid solves,WCA ID\nP1,1,2020TE0001\n"},
	} {
		t.Run(tc.path+"/"+tc.want[:3], func(t *testing.T) {
			w := httptest.NewRecorder()
			h.ServeHTTP(w, httptest.NewRequest("GET", tc.path, nil))
			got := w.Body.String()
			if w.Code != 200 || strings.HasSuffix(tc.path, ".csv") && got != tc.want ||
				!strings.HasSuffix(tc.path, ".csv") && !strings.Contains(got, tc.want) {
				t.Fatalf("unexpected response %d to %s; want %q", w.Code, tc.path, tc.want)
			}
		})
	}
}
