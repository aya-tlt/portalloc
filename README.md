# portalloc

Local port allocator for anyone who keeps stepping on 9000. It leases a free port from a
fixed window, writes the reservation to a state file, and reuses ports once the lease
lapses.

## Quick start

    git clone https://github.com/aya-tlt/portalloc
    cd portalloc
    go run . --range 9000-9100 --lease 60s

Sample output:

    port=9000 expires=2024-03-01T12:01:00Z

Ask again inside the lease window and the next free port comes back:

    port=9001 expires=2024-03-01T12:01:00Z

## How it works

1. `ParseRange` validates the window and rejects inverted or out-of-bounds bounds.
2. Saved reservations are scanned from the state file with `bufio.Scanner`.
3. Lapsed leases are pruned, then the lowest free port is reserved until now + lease.
4. The refreshed list is written to a temporary file and renamed into place.

## Options

| Flag | Default | Meaning |
| --- | --- | --- |
| `--range` | `9000-9100` | inclusive window of local ports |
| `--lease` | `60s` | how long a reservation stays valid |
| `--state` | `portalloc.state` | file that survives between runs |
| `--release` | `0` | drop the lease on this port and exit |
| `--list` | `false` | print active reservations and exit |

Exit status is `0` on success and `1` when the range is exhausted, malformed, or the
state file cannot be read.

## State file

One reservation per line, `port unix-expiry`, behind a version header:

    # portalloc state v1
    9000 1709294460

Hand edits survive as long as both fields stay intact.

## Project layout

    main.go             flag parsing and the run loop
    allocator.go        range parsing, leasing, pruning
    store.go            load and save of the state file
    allocator_test.go   unit tests for both layers

## Development and tests

    go vet ./...
    go test ./...

## Limitations

Leases live in one file on one machine; there is no locking, so two processes writing the
same state path at once can lose a reservation. Ports are not probed at the socket level.
Released under the license in LICENSE.
