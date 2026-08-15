package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

// stateHeader marks the file format so an unrelated file is not read as leases.
const stateHeader = "# portalloc state v1"

// LoadState reads "port expiry" pairs, one per line, from path.
func LoadState(path string) ([]Reservation, error) {
	file, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	defer file.Close()

	var out []Reservation
	scanner := bufio.NewScanner(file)
	line := 0
	for scanner.Scan() {
		line++
		text := strings.TrimSpace(scanner.Text())
		if text == "" || strings.HasPrefix(text, "#") {
			continue
		}
		res, err := parseStateLine(text)
		if err != nil {
			return nil, fmt.Errorf("%s line %d: %w", path, line, err)
		}
		out = append(out, res)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

func parseStateLine(text string) (Reservation, error) {
	fields := strings.Fields(text)
	if len(fields) != 2 {
		return Reservation{}, fmt.Errorf("want 2 fields, got %d", len(fields))
	}
	port, err := strconv.Atoi(fields[0])
	if err != nil {
		return Reservation{}, fmt.Errorf("port %q: %w", fields[0], err)
	}
	stamp, err := strconv.ParseInt(fields[1], 10, 64)
	if err != nil {
		return Reservation{}, fmt.Errorf("expiry %q: %w", fields[1], err)
	}
	return Reservation{Port: port, Expires: time.Unix(stamp, 0).UTC()}, nil
}

// SaveState rewrites the state file with the given leases, lowest port first.
func SaveState(path string, list []Reservation) error {
	sorted := append([]Reservation(nil), list...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].Port < sorted[j].Port })

	var buf strings.Builder
	buf.WriteString(stateHeader + "\n")
	for _, res := range sorted {
		fmt.Fprintf(&buf, "%d %d\n", res.Port, res.Expires.Unix())
	}

	if dir := filepath.Dir(path); dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, []byte(buf.String()), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
