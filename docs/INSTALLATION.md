# Installation and removal

No release artifact or installer exists yet. Development will use `go run ./cmd/localops` once implemented. Manual mode exits on shutdown and releases its port. Optional background mode will use a documented systemd **user** unit installed only by explicit user action. No repository command auto-enables that unit. Full configuration, file locations and removal steps will follow packaging verification.
