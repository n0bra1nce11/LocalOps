# Roadmap

Version 1 includes the core dashboard and the observability work merged on `main` at `1bb2ba4`. The expanded release gates are in `V1_GATE_REVIEW.md`. Public repository visibility and release publication remain separate owner decisions.

## Version 1 local observability

1. **New listening ports.** An authenticated, explicitly confirmed baseline captures local TCP/UDP listening bindings. The procfs collector flags a new binding after two successful observations, with a clear distinction between non-loopback binding and external reachability. Events are retained with application activity. There is no network scan.
2. **Opt-in alerts.** Disk usage, failed-service and unhealthy-container rules evaluate in Go even when no dashboard is open. Active episodes and notification cooldowns persist in SQLite. Consecutive observations, disk hysteresis, acknowledgement and a ten-minute cooldown reduce noise. Session D-Bus desktop delivery is separately opt-in and never starts a missing bus. The Ports page flags new bindings; a separate new-port alert rule is a future option.
3. **What changed?** A filtered event list sits beside CPU and memory history on Overview and System. It includes new ports, service state changes, and observed container restarts/health changes, with links to the affected module. Temporal proximity is labeled as correlation, not proof of cause.

Fixture-driven Go tests, Vitest, Playwright, a private fake D-Bus service and a disposable graphical Kali VM notification-service acceptance check cover the increment. The owner-supplied Actions screenshot shows green PR and merged-main runs. See `POST_V1_OBSERVABILITY.md`, `TESTING.md` and `BENCHMARKS.md` for exact evidence and limits.

## Later candidates

- A new-port alert rule with the same persisted episode and acknowledgement controls.
- Chart markers aligned to exact sample times and wider container restart coverage beyond the bounded inspection limit.
- Additional Linux distributions, richer GPU support, and remote access only after a separate security design.

These are proposals, not release commitments.
