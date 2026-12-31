package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"
)

type desktopProfile struct {
	Version int
	Effects []bool
}

func parseProfile(data []byte) (desktopProfile, error) {
	var p desktopProfile
	var raw struct {
		Version int
		Effects []*bool
	}
	if json.Unmarshal(data, &raw) != nil || raw.Version != 1 || len(raw.Effects) != power {
		return p, errors.New("Invalid desktop profile")
	}
	p.Version = 1
	for _, flag := range raw.Effects {
		if flag == nil {
			return desktopProfile{}, errors.New("Missing desktop effect")
		}
		p.Effects = append(p.Effects, *flag)
	}
	return p, nil
}

type tempSummary struct {
	count, old, skipped int
	bytes, oldBytes     int64
	limited             bool
}

func scanTemp(path string, now time.Time, limit int) (tempSummary, error) {
	var s tempSummary
	dir, e := os.Open(path)
	if e != nil {
		return s, e
	}
	defer dir.Close()
	for i := 0; i <= limit; i++ {
		entries, err := dir.ReadDir(1)
		if err == io.EOF {
			break
		}
		if err != nil {
			return s, err
		}
		if i == limit {
			s.limited = true
			break
		}
		info, e := entries[0].Info()
		if e != nil || !info.Mode().IsRegular() {
			s.skipped++
			continue
		}
		s.count++
		s.bytes += info.Size()
		if info.ModTime().Before(now.Add(-7 * 24 * time.Hour)) {
			s.old++
			s.oldBytes += info.Size()
		}
	}
	return s, nil
}
func (s tempSummary) String() string {
	lines := []string{"TEMPORARY FILES   /   Current user", "", fmt.Sprintf("%d files     %.1f MiB", s.count, float64(s.bytes)/(1<<20)), fmt.Sprintf("Modified over 7 days ago     %d files     %.1f MiB", s.old, float64(s.oldBytes)/(1<<20)), fmt.Sprintf("Skipped folders, links and unreadable entries     %d", s.skipped)}
	if s.limited {
		lines = append(lines, "Partial scan. Reached the entry limit.")
	}
	return strings.Join(lines, "\r\n") + "\r\n\r\nOnly top-level files in the temporary folder are counted. Sizes are logical, not guaranteed savings. Review cleanup options in Windows Storage."
}
