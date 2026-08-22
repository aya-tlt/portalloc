package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"time"
)

const defaultStatePath = "portalloc.state"

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "portalloc:", err)
		os.Exit(1)
	}
}

func run(args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("portalloc", flag.ContinueOnError)
	fs.SetOutput(stderr)
	rangeText := fs.String("range", "9000-9100", "inclusive port window, low-high")
	lease := fs.Duration("lease", 60*time.Second, "how long a reservation stays valid")
	statePath := fs.String("state", defaultStatePath, "file that keeps reservations between runs")
	release := fs.Int("release", 0, "drop the lease on this port and exit")
	list := fs.Bool("list", false, "print active reservations and exit")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *lease <= 0 {
		return errors.New("lease must be positive")
	}
	rng, err := ParseRange(*rangeText)
	if err != nil {
		return err
	}
	stored, err := LoadState(*statePath)
	if err != nil {
		return err
	}

	alloc := NewAllocator(rng, *lease)
	alloc.Restore(stored)

	if *list {
		active := alloc.Active()
		if len(active) == 0 {
			fmt.Fprintln(stdout, "no active reservations")
			return nil
		}
		for _, res := range active {
			fmt.Fprintf(stdout, "%d\t%s\n", res.Port, res.Expires.Format(time.RFC3339))
		}
		return nil
	}

	if *release > 0 {
		if err := alloc.Release(*release); err != nil {
			return err
		}
		return SaveState(*statePath, alloc.Active())
	}

	alloc.Prune()
	res, err := alloc.Reserve()
	if err != nil {
		return err
	}
	if err := SaveState(*statePath, alloc.Active()); err != nil {
		return err
	}
	fmt.Fprintf(stdout, "port=%d expires=%s\n", res.Port, res.Expires.Format(time.RFC3339))
	return nil
}
