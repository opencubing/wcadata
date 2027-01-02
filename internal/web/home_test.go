package web

import (
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/bryanlundberg/wcadata/internal/chart"
	"github.com/bryanlundberg/wcadata/internal/snapshot"
	"github.com/bryanlundberg/wcadata/internal/snapshot/snapshottest"
)

func TestHomeSummary(t *testing.T) {
	homes, err := buildHomes(snapshottest.Small(), nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	h := homes["/"]
	if want := "151 official results of 151 people in 2 competitions"; !strings.Contains(h.Summary, want) {
		t.Errorf("no %q in %q", want, h.Summary)
	}
}

func TestHomeSectionChartsKeepOriginalData(t *testing.T) {
	var results []snapshottest.Result
	for p := range 120 {
		for e := range 2 {
			for c := range 3 {
				time := 1000 + 500*e + 5*p - 100*c
				flags := snapshot.Flags(0)
				if p == 0 && c == 2 {
					flags = snapshot.SingleRecord
				}
				results = append(results, snapshottest.Result{Event: e, Competition: c, Person: p, Single: time, Average: time + 50, Flags: flags})
			}
		}
	}
	s := snapshottest.Build(120, []uint32{20150101, 20250101, 20260101}, results)
	s.ExportDate = time.Date(2026, time.June, 1, 0, 0, 0, 0, time.UTC)
	h, err := New(s, "v1", "https://example.com")
	if err != nil {
		t.Fatal(err)
	}
	get := func(path string) string {
		t.Helper()
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != 200 {
			t.Fatalf("%s: status %d", path, w.Code)
		}
		return w.Body.String()
	}
	all, annual := get("/"), get("/years/2025")
	for section, charts := range map[string][]string{
		"countries": {"top-history", "fastest"},
		"people":    {"competitions", "records"},
		"trends":    {"staying", "reach"},
		"events":    {"popular", "distance", "failed"},
	} {
		for _, chart := range charts {
			id := section + "-" + chart
			anchor := `id="` + id + `"`
			if strings.Count(all, anchor) != 1 || strings.Contains(annual, anchor) {
				t.Errorf("%s should appear once on All years and not on the annual page", id)
			}
			csv := "/chart-data/" + id + ".csv"
			if !strings.Contains(all, `href="`+csv+`"`) || !strings.Contains(all, `href="/`+section+`#`+chart+`"`) {
				t.Errorf("%s is missing the download or source link", id)
			}
			if get(csv) != get("/chart-data/"+section+"/"+chart+".csv") {
				t.Errorf("%s does not match the source CSV", id)
			}
		}
	}
}

func TestLandingPeriods(t *testing.T) {
	dates := []uint32{20240101, 20240201, 20250101, 20250201, 20260101, 20260201}
	times := []int{800, 900, 1000, 1100, 700, 800}
	var results []snapshottest.Result
	for e := range 3 {
		for i, base := range times {
			for p := range 120 {
				v := base + p*4
				final := snapshottest.Result{Event: e, Competition: i, Person: p, Single: v + 10, Average: v + 110, Flags: snapshot.FinalRound}
				if e == 0 && i == 2 && p < 2 {
					final.Single, final.Average = -1-p, -1-p
				}
				results = append(results, snapshottest.Result{Event: e, Competition: i, Person: p, Single: v, Average: v + 100, Flags: snapshot.FirstRound}, final)
			}
		}
	}
	s := snapshottest.Build(120, dates, results)
	s.CompetitionCountry = []uint16{0, 1, 0, 1, 0, 1}
	s.ExportDate = time.Date(2026, time.March, 1, 0, 0, 0, 0, time.UTC)
	h, err := New(s, "v1", "https://example.com")
	if err != nil {
		t.Fatal(err)
	}
	get := func(path string, status int) string {
		t.Helper()
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != status {
			t.Fatalf("%s: got status %d, want %d", path, w.Code, status)
		}
		return w.Body.String()
	}
	for _, path := range []string{"/", "/years/2026", "/years/2025", "/years/2024"} {
		body := get(path, 200)
		for _, title := range []string{"How rare is a sub-10 average?", "Where is the gap to the fastest 1% widest?", "Where does one great solve tell the least?"} {
			want := path != "/" || title == "How rare is a sub-10 average?"
			if strings.Contains(body, "<h3>"+title+"</h3>") != want {
				t.Errorf("%s: text-only chart heading %q present: want %v", path, title, want)
			}
		}
		if path == "/" {
			for _, c := range strings.Split(body, "<h3>")[1:] {
				if title, _, _ := strings.Cut(c, "</h3>"); !strings.Contains(c, `class="more"`) {
					t.Errorf("%q should link to its section", title)
				}
			}
		}
		if !strings.Contains(body, `href="`+path+`" aria-current="page"`) {
			t.Errorf("%s: period not selected", path)
		}
	}
	get("/years/2023", 404)
	get("/chart-data/years/2025/record-improvement.csv", 404)
	if got := get("/chart-data/years/2026/record-improvement.csv", 200); !strings.Contains(got, "3x3,12.5%,8.00,7.00\n") {
		t.Errorf("2026 should compare its new record with the standing mark: %q", got)
	}
	if got := get("/chart-data/years/2024/practice-return.csv", 200); !strings.Contains(got, "Q1,100.0%,120,120\n") {
		t.Errorf("each debutant should count once and return within 90 days: %q", got)
	}
	get("/chart-data/years/2025/practice-return.csv", 404)
	if got := get("/chart-data/years/2025/countries-visitors.csv", 200); !strings.Contains(got, "Aland,50.0%,60,120\n") {
		t.Errorf("visitors should be deduplicated across rounds and events: %q", got)
	}
	if got := get("/chart-data/years/2025/finals-dnf.csv", 200); !strings.Contains(got, "3x3,+0.4 pp,0,1,239\n") {
		t.Errorf("finals should match the same competitor and exclude DNS but count DNF: %q", got)
	}
	if got := get("/chart-data/years/2025/competitors.csv", 200); !strings.Contains(got, "January,120\nFebruary,120\n") {
		t.Errorf("monthly competitors should count each person once: %q", got)
	}
	for _, tt := range []struct{ year, prefix, last string }{
		{"2025", "Under 12 s,20.8%,25,120\nUnder 13 s,41.7%,50,120\nUnder 14 s,62.5%,75,120\n", "Under 16 s,100.0%,120,120\n"},
		{"2026", "Under 9 s,20.8%,25,120\nUnder 10 s,41.7%,50,120\nUnder 11 s,62.5%,75,120\n", "Under 13 s,100.0%,120,120\n"},
	} {
		got := get("/chart-data/years/"+tt.year+"/speed-thresholds.csv", 200)
		if !strings.HasPrefix(got, "Threshold,Share,Under threshold,Competitors\n"+tt.prefix) || !strings.HasSuffix(got, tt.last) {
			t.Errorf("%s thresholds should follow that year's distribution and cover all valid results: %q", tt.year, got)
		}
	}
}

func TestCards(t *testing.T) {
	s := snapshottest.Small()
	speed, err := speedChart(s, 0)
	if err != nil {
		t.Fatal(err)
	}
	level, err := levelChart(s, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		c    *chart.Chart
		want string
	}{
		{speed, "[[2020 9.00 10.09 10.75] [2021 none none none] [2022 none none none]]"},
		{level, "[[9 to 10 seconds 1] [10 to 11 seconds 149]]"},
		{growthChart(s, 0), "[[2020 150] [2021 0] [2022 0]]"},
		{growthChart(s, 1), "[[2022 1]]"},
	} {
		if got := fmt.Sprint(tt.c.Rows); got != tt.want {
			t.Errorf("%s: got %s, want %s", tt.c.Title, got, tt.want)
		}
	}
}
