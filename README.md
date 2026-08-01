# portalloc

Reserve local ports from a fixed window so two dev servers do not fight over 9000.

    go run . --range 9000-9100 --lease 60s
