package web

import (
	"bytes"
	"fmt"
	"html/template"
	"maps"
	"net/http"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/bryanlundberg/wcadata/internal/locale"
	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

const timeDistributionID = "time-distribution"

type yearSpan struct{ First, Last int }

func (s yearSpan) key() string {
	return fmt.Sprintf("%d-%d", s.First, s.Last)
}

type rangeControl struct {
	yearSpan
	Event   string
	Presets []int
}

type timeDistributions struct {
	event      snapshot.Event
	kind       snapshot.Kind
	bounds     yearSpan
	lastYear   int
	unfinished bool
	samples    map[yearSpan]barrierSample
}

type annualBestTime struct {
	person uint32
	time   int32
}

func buildTimeDistributions(data *snapshot.Snapshot, event int, kind snapshot.Kind) (*timeDistributions, error) {
	values := data.Values(kind)
	unique := make(map[int32]int)
	annual := make([][]annualBestTime, max(0, data.LastYear-data.FirstYear+1))
	for i := range annual {
		rank, err := data.Ranking(event, kind, data.FirstYear+i)
		if err != nil {
			return nil, err
		}
		for j, r := range rank.Result {
			if rank.WorldBest(j) {
				value := values[r]
				unique[value] = 0
				annual[i] = append(annual[i], annualBestTime{data.ResultPerson[r], value})
			}
		}
	}
	first := slices.IndexFunc(annual, func(year []annualBestTime) bool { return len(year) != 0 })
	if first < 0 {
		return nil, nil
	}
	last := len(annual) - 1
	for len(annual[last]) == 0 {
		last--
	}
	bounds := yearSpan{data.FirstYear + first, data.FirstYear + last}
	annual = annual[first : last+1]
	// Compress times to bucket indexes so even exceptionally slow results fit a small histogram.
	times := slices.Sorted(maps.Keys(unique))
	for i, value := range times {
		unique[value] = i + 1
	}
	for _, year := range annual {
		for i := range year {
			year[i].time = int32(unique[year[i].time])
		}
	}
	d := &timeDistributions{
		event: data.Events[event], kind: kind, bounds: bounds, lastYear: data.LastYear,
		unfinished: unfinishedYear(data) != "", samples: make(map[yearSpan]barrierSample),
	}
	best := make([]int32, len(data.PersonID))
	frequency, cumulative := make([]int, len(times)+1), make([]int, len(times)+1)
	for from := range annual {
		clear(best)
		clear(frequency)
		total := 0
		for to := from; to < len(annual); to++ {
			for _, entry := range annual[to] {
				old := best[entry.person]
				if old == 0 || entry.time < old {
					if old == 0 {
						total++
					} else {
						frequency[old]--
					}
					frequency[entry.time]++
					best[entry.person] = entry.time
				}
			}
			if total < minBarrierPeople {
				continue
			}
			for j := 1; j < len(cumulative); j++ {
				cumulative[j] = cumulative[j-1] + frequency[j]
			}
			span := yearSpan{bounds.First + from, bounds.First + to}
			countUnder := func(limit int) int {
				return cumulative[sort.Search(len(times), func(b int) bool { return int(times[b]) >= limit })]
			}
			sample := sampleBarriers(total, func(i int) int {
				bucket := sort.Search(len(times), func(b int) bool { return cumulative[b+1] > i })
				return int(times[bucket])
			}, countUnder)
			if d.event.ID == "333" && d.kind == snapshot.Average {
				sample.subTen = countUnder(tenSeconds)
			}
			d.samples[span] = sample
		}
	}
	if len(d.samples) == 0 {
		return nil, nil
	}
	return d, nil
}

func (d *timeDistributions) chart(span yearSpan, l locale.Locale) *chart {
	sample, ok := d.samples[span]
	if !ok {
		return nil
	}
	c := distributionChart(l, d.event, d.kind, sample)
	c.ID, c.Name, c.Title = timeDistributionID, "Time distribution", "How fast are competitors?"
	c.Subject = subject{Icon: d.event.ID, Name: d.event.Name}
	if d.event.ID == "333" && d.kind == snapshot.Average {
		c.Observation = subTenObservation(l, sample.subTen, sample.total)
	}
	c.CSVPath = chartDataPrefix + "events/" + d.event.ID + "/" + c.ID
	switch {
	case span == d.bounds:
		c.Note += " " + l.Text("All time (%d to %d).", span.First, span.Last)
	case span.First == span.Last:
		c.Note += " " + l.Text("Period: %d.", span.First)
		c.CSVPath += "-" + span.key()
	default:
		c.Note += " " + l.Text("Period: %d to %d.", span.First, span.Last)
		c.CSVPath += "-" + span.key()
	}
	c.Note += " " + l.Text("Each competitor counts once, with their best result in this period.")
	if span.Last == d.lastYear && d.unfinished {
		c.Note += " " + l.Text("%d data are year to date.", d.lastYear)
	}
	c.CSVPath = csvPath(l, c.CSVPath+".csv")
	return c
}

func (d *timeDistributions) addCSV(files map[string][]byte, l locale.Locale) error {
	for span := range d.samples {
		c := d.chart(span, l)
		body, err := chartCSV(c)
		if err != nil {
			return err
		}
		files[c.CSVPath] = body
		if span.First == span.Last && slices.Contains(landingYears, span.First) {
			legacy := fmt.Sprintf("%sevents/%s/barriers-%d.csv", chartDataPrefix, d.event.ID, span.First)
			files[csvPath(l, legacy)] = body
		}
	}
	return nil
}

func (d *timeDistributions) parsePeriod(key string) (yearSpan, bool) {
	if key == "all" {
		return d.bounds, true
	}
	first, last, ok := strings.Cut(key, "-")
	if !ok || len(first) != 4 || len(last) != 4 {
		return yearSpan{}, false
	}
	start, err1 := strconv.Atoi(first)
	end, err2 := strconv.Atoi(last)
	span := yearSpan{start, end}
	return span, err1 == nil && err2 == nil && span.key() == key &&
		start >= d.bounds.First && start <= end && end <= d.bounds.Last
}

func serveTimeDistributions(t *template.Template, distributions map[string]*timeDistributions, etag string, l locale.Locale) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		event := r.PathValue("event")
		d := distributions[event]
		w.Header().Set("Content-Language", l.Tag)
		notFound := func() {
			if l.Tag == "en" {
				http.NotFound(w, r)
			} else {
				http.Error(w, l.Text("Page not found"), http.StatusNotFound)
			}
		}
		if d == nil || l.Tag != "en" && !l.Translated["/events/"+event] {
			notFound()
			return
		}
		span, valid := d.parsePeriod(r.PathValue("period"))
		if !valid {
			notFound()
			return
		}
		w.Header().Set("ETag", etag)
		w.Header().Set("X-Robots-Tag", "noindex")
		if r.Header.Get("If-None-Match") == etag {
			setCache(w.Header())
			w.WriteHeader(http.StatusNotModified)
			return
		}
		var buf bytes.Buffer
		if err := t.ExecuteTemplate(&buf, "distribution-content", d.chart(span, l)); err != nil {
			http.Error(w, l.Text("Could not render the time distribution"), http.StatusInternalServerError)
			return
		}
		send(w, http.StatusOK, buf.Bytes())
	}
}
