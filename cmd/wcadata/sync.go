package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/bryanlundberg/wcadata/internal/convert"
	"github.com/bryanlundberg/wcadata/internal/export"
	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

// The official rankings can lag behind the results of the same export.
const maxRankDifferences = 0.01

// The newest one is served; the others are there to compare or go back to.
const keptSnapshots = 3

func syncData(ctx context.Context, args []string) error {
	flags := flag.NewFlagSet("sync", flag.ExitOnError)
	dir := flags.String("data", "data", "directory for exports and snapshots")
	check := flags.Bool("check", false, "convert again and compare with the official rankings, which needs two more tables")
	flags.Parse(args)

	info, err := export.Latest(ctx, http.DefaultClient, export.LatestURL)
	if err != nil {
		return err
	}
	name := info.Date.UTC().Format("20060102T150405Z")
	path := snapshot.Path(*dir, name)
	tables := slices.Clone(convert.Tables)
	if *check {
		tables = append(tables, convert.RankTables...)
	} else if _, err := os.Stat(path); err == nil {
		log.Printf("%s is up to date", path)
		return nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}

	tablesDir := filepath.Join(*dir, "exports", name)
	start := time.Now()
	if err := export.Download(ctx, http.DefaultClient, info.TSVURL, tablesDir, tables); err != nil {
		return err
	}
	log.Printf("export %s downloaded in %s", name, time.Since(start).Round(time.Millisecond))

	start = time.Now()
	s, err := convert.Convert(tablesDir, info.Date)
	if err != nil {
		return err
	}
	log.Printf("converted in %s: %d persons, %d competitions, %d results, %d ranking entries", time.Since(start).Round(time.Millisecond),
		len(s.PersonID), len(s.CompetitionDate), len(s.ResultPerson), len(s.RankingResult))
	if *check {
		compared, differences, err := convert.CheckRanks(tablesDir, s)
		if err != nil {
			return err
		}
		for _, d := range differences[:min(len(differences), 5)] {
			log.Print(d)
		}
		log.Printf("%d official ranks compared, %d differences", compared, len(differences))
		if float64(len(differences)) > maxRankDifferences*float64(compared) {
			return fmt.Errorf("the rankings differ too much from the official ones")
		}
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	if err := s.Write(path); err != nil {
		return err
	}
	log.Printf("%s written", path)
	if err := os.RemoveAll(filepath.Join(*dir, "exports")); err != nil {
		return fmt.Errorf("remove converted exports: %w", err)
	}
	return snapshot.Prune(*dir, keptSnapshots)
}
