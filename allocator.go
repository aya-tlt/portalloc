package main

import (
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"
)

// ErrNoFreePort is returned when every port in the window is leased.
var ErrNoFreePort = errors.New("no free port in range")

// ErrOutsideRange marks a port the allocator does not manage.
var ErrOutsideRange = errors.New("port outside configured range")

// Range is the inclusive window of local ports the allocator hands out.
type Range struct {
	Low  int
	High int
}

// ParseRange turns "9000-9100" into a Range and rejects partial or inverted input.
func ParseRange(text string) (Range, error) {
	parts := strings.Split(strings.TrimSpace(text), "-")
	if len(parts) != 2 {
		return Range{}, fmt.Errorf("range %q must look like 9000-9100", text)
	}
	low, err := strconv.Atoi(strings.TrimSpace(parts[0]))
	if err != nil {
		return Range{}, fmt.Errorf("low bound %q: %w", parts[0], err)
	}
	high, err := strconv.Atoi(strings.TrimSpace(parts[1]))
	if err != nil {
		return Range{}, fmt.Errorf("high bound %q: %w", parts[1], err)
	}
	if low < 1 || high > 65535 {
		return Range{}, fmt.Errorf("range %d-%d falls outside 1-65535", low, high)
	}
	if low > high {
		return Range{}, fmt.Errorf("range %d-%d is inverted", low, high)
	}
	return Range{Low: low, High: high}, nil
}

// Contains reports whether port sits inside the window.
func (r Range) Contains(port int) bool {
	return port >= r.Low && port <= r.High
}

// Reservation is one leased port and the moment its lease lapses.
type Reservation struct {
	Port    int
	Expires time.Time
}

// Expired reports whether the lease is over at the given moment.
func (r Reservation) Expired(at time.Time) bool {
	return !r.Expires.After(at)
}

// Allocator tracks leases over a fixed window. It is not safe for concurrent use.
type Allocator struct {
	rng   Range
	lease time.Duration
	now   func() time.Time
	taken map[int]time.Time
}

// NewAllocator builds an empty allocator; persisted leases arrive through Restore.
func NewAllocator(rng Range, lease time.Duration) *Allocator {
	return &Allocator{
		rng:   rng,
		lease: lease,
		now:   time.Now,
		taken: make(map[int]time.Time),
	}
}

// Restore loads saved leases, skipping ports outside the window and stale entries.
func (a *Allocator) Restore(list []Reservation) {
	now := a.now()
	for _, res := range list {
		if !a.rng.Contains(res.Port) || res.Expired(now) {
			continue
		}
		a.taken[res.Port] = res.Expires
	}
}

// Reserve hands out the lowest free port and records its expiry.
func (a *Allocator) Reserve() (Reservation, error) {
	now := a.now()
	for port := a.rng.Low; port <= a.rng.High; port++ {
		if expiry, ok := a.taken[port]; ok && expiry.After(now) {
			continue
		}
		expiry := now.Add(a.lease)
		a.taken[port] = expiry
		return Reservation{Port: port, Expires: expiry}, nil
	}
	return Reservation{}, ErrNoFreePort
}

// Release drops a lease early; releasing an already free port is not an error.
func (a *Allocator) Release(port int) error {
	if !a.rng.Contains(port) {
		return fmt.Errorf("%w: %d", ErrOutsideRange, port)
	}
	delete(a.taken, port)
	return nil
}

// Prune drops lapsed leases and reports how many it removed.
func (a *Allocator) Prune() int {
	now := a.now()
	dropped := 0
	for port, expiry := range a.taken {
		if !expiry.After(now) {
			delete(a.taken, port)
			dropped++
		}
	}
	return dropped
}

// Active returns live leases ordered by port.
func (a *Allocator) Active() []Reservation {
	now := a.now()
	out := make([]Reservation, 0, len(a.taken))
	for port, expiry := range a.taken {
		if expiry.After(now) {
			out = append(out, Reservation{Port: port, Expires: expiry})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Port < out[j].Port })
	return out
}
