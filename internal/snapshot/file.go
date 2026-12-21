package snapshot

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"unsafe"
)

// Magic, format version and JSON size (uint32), JSON header, columns. Each part starts at a multiple of 8 bytes, little-endian.
const (
	magic         = "wcadata\n"
	formatVersion = 5 // raise it with any change to the columns or their meaning
	prefixSize    = len(magic) + 8
)

// The name has the format version, so an older release never picks a file it cannot read.
func Path(dir, export string) string {
	return filepath.Join(dir, "snapshots", fmt.Sprintf("%s.v%d.snap", export, formatVersion))
}

// Prune removes all but the newest keep snapshots of this format. A running
// server keeps reading a removed file it has already mapped.
func Prune(dir string, keep int) error {
	// Names are UTC dates, and Glob sorts them.
	paths, err := filepath.Glob(Path(dir, "*"))
	if err != nil {
		return err
	}
	for _, path := range paths[:max(len(paths)-keep, 0)] {
		if err := os.Remove(path); err != nil {
			return fmt.Errorf("remove old snapshot: %w", err)
		}
	}
	return nil
}

type header struct {
	meta
	Columns []columnInfo
}

// Offset counts from the end of the header.
type columnInfo struct {
	Name         string
	Offset, Size int
}

type column struct {
	name string
	get  func() []byte
	set  func([]byte) error
}

func columnOf[T any](name string, p *[]T) column {
	size := int(unsafe.Sizeof(*new(T)))
	return column{
		name: name,
		get: func() []byte {
			return unsafe.Slice((*byte)(unsafe.Pointer(unsafe.SliceData(*p))), len(*p)*size)
		},
		set: func(b []byte) error {
			if len(b)%size != 0 {
				return fmt.Errorf("column %s has %d bytes, not a multiple of %d", name, len(b), size)
			}
			*p = unsafe.Slice((*T)(unsafe.Pointer(unsafe.SliceData(b))), len(b)/size)
			return nil
		},
	}
}

func (s *Snapshot) columns() []column {
	return []column{
		columnOf("person id", &s.PersonID),
		columnOf("person name start", &s.PersonName.start),
		columnOf("person name", &s.PersonName.text),
		columnOf("person country", &s.PersonCountry),
		columnOf("person dnfs", &s.PersonDNFs),
		columnOf("competition id start", &s.CompetitionID.start),
		columnOf("competition id", &s.CompetitionID.text),
		columnOf("competition name start", &s.CompetitionName.start),
		columnOf("competition name", &s.CompetitionName.text),
		columnOf("competition date", &s.CompetitionDate),
		columnOf("competition country", &s.CompetitionCountry),
		columnOf("world gender by year", &s.GenderByYear),
		columnOf("result person", &s.ResultPerson),
		columnOf("result country", &s.ResultCountry),
		columnOf("result competition", &s.ResultCompetition),
		columnOf("result single", &s.ResultSingle),
		columnOf("result average", &s.ResultAverage),
		columnOf("result flags", &s.ResultFlags),
		columnOf("result valid attempts", &s.ResultValidAttempts),
		columnOf("event start", &s.EventStart),
		columnOf("ranking start", &s.RankingStart),
		columnOf("ranking result", &s.RankingResult),
		columnOf("ranking scope", &s.RankingScope),
	}
}

func align(n int) int { return (n + 7) &^ 7 }

func (s *Snapshot) Write(path string) (err error) {
	if err := s.check(); err != nil {
		return err
	}
	h := header{meta: s.meta}
	offset := 0
	for _, c := range s.columns() {
		size := len(c.get())
		h.Columns = append(h.Columns, columnInfo{c.name, offset, size})
		offset = align(offset + size)
	}
	text, err := json.Marshal(h)
	if err != nil {
		return err
	}

	f, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".*.part")
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			f.Close()
			os.Remove(f.Name())
		}
	}()
	prefix := binary.LittleEndian.AppendUint32([]byte(magic), formatVersion)
	prefix = binary.LittleEndian.AppendUint32(prefix, uint32(len(text)))
	parts := [][]byte{append(prefix, text...)}
	for _, c := range s.columns() {
		parts = append(parts, c.get())
	}
	for _, part := range parts {
		if _, err := f.Write(part); err != nil {
			return err
		}
		if _, err := f.Write(make([]byte, align(len(part))-len(part))); err != nil {
			return err
		}
	}
	if err := f.Sync(); err != nil {
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}

// Checking every value would read the whole file.
func Open(path string) (*Snapshot, error) {
	data, err := mapFile(path)
	if err != nil {
		return nil, fmt.Errorf("open snapshot: %w", err)
	}
	s := &Snapshot{mapped: data}
	if err := s.load(data); err != nil {
		s.Close()
		return nil, fmt.Errorf("open snapshot %s: %w", path, err)
	}
	return s, nil
}

// Nothing taken from the snapshot may be used later, except strings.
func (s *Snapshot) Close() error {
	if s.mapped == nil {
		return nil
	}
	data := s.mapped
	*s = Snapshot{}
	return unmap(data)
}

func (s *Snapshot) load(data []byte) error {
	if len(data) < prefixSize || string(data[:len(magic)]) != magic {
		return fmt.Errorf("not a snapshot")
	}
	if v := binary.LittleEndian.Uint32(data[len(magic):]); v != formatVersion {
		return fmt.Errorf("format version %d, want %d", v, formatVersion)
	}
	end := prefixSize + int(binary.LittleEndian.Uint32(data[len(magic)+4:]))
	if end > len(data) {
		return fmt.Errorf("truncated header")
	}
	var h header
	if err := json.Unmarshal(data[prefixSize:end], &h); err != nil {
		return fmt.Errorf("header: %w", err)
	}
	s.meta = h.meta

	body := data[min(align(end), len(data)):]
	columns := s.columns()
	if len(h.Columns) != len(columns) {
		return fmt.Errorf("%d columns, want %d", len(h.Columns), len(columns))
	}
	for i, c := range columns {
		info := h.Columns[i]
		if info.Name != c.name || info.Offset < 0 || info.Size < 0 || info.Offset%8 != 0 || info.Offset > len(body) || info.Size > len(body)-info.Offset {
			return fmt.Errorf("column %q is misplaced or truncated", c.name)
		}
		if err := c.set(body[info.Offset:][:info.Size:info.Size]); err != nil {
			return err
		}
	}
	return s.check()
}

func (s *Snapshot) check() error {
	persons, competitions, results := len(s.PersonID), len(s.CompetitionDate), len(s.ResultPerson)
	for _, c := range []struct {
		name      string
		got, want int
	}{
		{"person names", s.PersonName.Len(), persons},
		{"person countries", len(s.PersonCountry), persons},
		{"person dnfs", len(s.PersonDNFs), persons},
		{"competition ids", s.CompetitionID.Len(), competitions},
		{"competition names", s.CompetitionName.Len(), competitions},
		{"competition countries", len(s.CompetitionCountry), competitions},
		{"gender years", len(s.GenderByYear), s.periods() - 1},
		{"result countries", len(s.ResultCountry), results},
		{"result competitions", len(s.ResultCompetition), results},
		{"result singles", len(s.ResultSingle), results},
		{"result averages", len(s.ResultAverage), results},
		{"result flags", len(s.ResultFlags), results},
		{"result valid attempts", len(s.ResultValidAttempts), results},
		{"event starts", len(s.EventStart), len(s.Events) + 1},
		{"ranking starts", len(s.RankingStart), len(s.Events)*int(kinds)*s.periods() + 1},
		{"ranking scopes", len(s.RankingScope), len(s.RankingResult)},
	} {
		if c.got != c.want {
			return fmt.Errorf("%d %s, want %d", c.got, c.name, c.want)
		}
	}
	for i, c := range s.CompetitionCountry {
		if int(c) >= len(s.Countries) {
			return fmt.Errorf("unknown country index %d in competition %d", c, i)
		}
	}
	for i, counts := range s.GenderByYear {
		if counts.Women > counts.Known || int(counts.Known) > persons {
			return fmt.Errorf("invalid gender counts for %d", s.FirstYear+i)
		}
	}
	if last := s.EventStart[len(s.EventStart)-1]; int(last) != results {
		return fmt.Errorf("events end at result %d, want %d", last, results)
	}
	if last := s.RankingStart[len(s.RankingStart)-1]; int(last) != len(s.RankingResult) {
		return fmt.Errorf("rankings end at %d, want %d", last, len(s.RankingResult))
	}
	return nil
}
