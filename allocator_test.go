package main

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestParseRangeRejectsBadInput(t *testing.T) {
	for _, text := range []string{"9000", "9100-9000", "0-10", "9000-70000"} {
		if _, err := ParseRange(text); err == nil {
			t.Fatalf("ParseRange(%q) accepted bad input", text)
		}
	}
	rng, err := ParseRange("9000-9100")
	if err != nil {
		t.Fatalf("ParseRange: %v", err)
	}
	if rng.Low != 9000 || rng.High != 9100 {
		t.Fatalf("unexpected range %+v", rng)
	}
}

func TestReserveWalksRangeAndRefusesWhenFull(t *testing.T) {
	clock := time.Date(2024, 3, 1, 12, 0, 0, 0, time.UTC)
	a := NewAllocator(Range{Low: 9000, High: 9001}, time.Minute)
	a.now = func() time.Time { return clock }

	first, err := a.Reserve()
	if err != nil {
		t.Fatalf("first reserve: %v", err)
	}
	if first.Port != 9000 {
		t.Fatalf("first port = %d, want 9000", first.Port)
	}
	if _, err := a.Reserve(); err != nil {
		t.Fatalf("second reserve: %v", err)
	}
	if _, err := a.Reserve(); !errors.Is(err, ErrNoFreePort) {
		t.Fatalf("full range err = %v, want ErrNoFreePort", err)
	}
}

func TestLapsedLeaseIsReused(t *testing.T) {
	now := time.Date(2024, 3, 1, 12, 0, 0, 0, time.UTC)
	a := NewAllocator(Range{Low: 9000, High: 9000}, time.Minute)
	a.now = func() time.Time { return now }

	if _, err := a.Reserve(); err != nil {
		t.Fatalf("reserve: %v", err)
	}
	now = now.Add(2 * time.Minute)
	res, err := a.Reserve()
	if err != nil {
		t.Fatalf("reserve after expiry: %v", err)
	}
	if res.Port != 9000 {
		t.Fatalf("port = %d, want 9000", res.Port)
	}
	if dropped := a.Prune(); dropped != 0 {
		t.Fatalf("prune dropped %d live leases", dropped)
	}
}

func TestReleaseOutsideRangeFails(t *testing.T) {
	a := NewAllocator(Range{Low: 9000, High: 9010}, time.Minute)
	if err := a.Release(7000); !errors.Is(err, ErrOutsideRange) {
		t.Fatalf("err = %v, want ErrOutsideRange", err)
	}
}

func TestStateRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "portalloc.state")
	stamp := time.Date(2024, 3, 1, 12, 5, 0, 0, time.UTC)
	want := []Reservation{{Port: 9001, Expires: stamp}, {Port: 9000, Expires: stamp}}
	if err := SaveState(path, want); err != nil {
		t.Fatalf("SaveState: %v", err)
	}
	got, err := LoadState(path)
	if err != nil {
		t.Fatalf("LoadState: %v", err)
	}
	if len(got) != 2 || got[0].Port != 9000 || got[1].Port != 9001 {
		t.Fatalf("unexpected reservations %+v", got)
	}
	if !got[0].Expires.Equal(stamp) {
		t.Fatalf("expiry = %s, want %s", got[0].Expires, stamp)
	}
}

func TestLoadStateMissingFileAndBadLine(t *testing.T) {
	dir := t.TempDir()
	if list, err := LoadState(filepath.Join(dir, "absent.state")); err != nil || list != nil {
		t.Fatalf("missing file = %v, %v", list, err)
	}
	broken := filepath.Join(dir, "broken.state")
	if err := os.WriteFile(broken, []byte("# header\n9000 nope\n"), 0o644); err != nil {
		t.Fatalf("write fixture: %v", err)
	}
	if _, err := LoadState(broken); err == nil {
		t.Fatal("LoadState accepted a malformed expiry")
	}
}
