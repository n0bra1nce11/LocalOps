# Roadmap

Version 1 follows `IMPLEMENTATION_PLAN.md` and `PRD.md`. The following are proposed post-Version 1 increments, not committed release dates.

## Active post-Version 1 increment

The three observability items below are implemented on `feature/observability-11` and undergoing final verification. They are not part of the existing Version 1 release candidate. Alert rules and desktop delivery default off.

## Implementation scope

1. **New listening port detection.** Store an explicitly approved baseline of local listening sockets, keyed by protocol, address family, binding address and port. Compare later local procfs snapshots without scanning the network. Flag a new binding, with special emphasis on wildcard and non-loopback addresses, only after it appears in consecutive samples. Let users review and accept a new baseline. Do not equate a non-loopback binding with confirmed external reachability. Persist bounded transition events for the Activity page. This is the smallest first increment because the local port collector and inventory UI already exist.
2. **Stateful alerts.** Add opt-in rules for disk usage, failed services, unhealthy containers and new listening ports. Evaluate them in the Go process so dashboard tabs do not create duplicate alerts. Persist pending/firing/resolved state and deduplicate by rule and target. Use consecutive samples, threshold hysteresis, cooldown and acknowledgement to prevent repeated notifications. Show alerts in the dashboard first; add opt-in browser desktop notifications only after a user grants browser permission. A separate session D-Bus notification adapter could serve background user-service mode when a desktop notification service is available. A missing Docker or systemd integration must appear as unavailable, not healthy.
3. **“What changed?” timeline.** Add bounded, timestamped observations for service failure/recovery, container start/restart or health transitions, and new/accepted ports. Overlay them on CPU and memory history with filters and links to the relevant module. Label temporal proximity as correlation, not proof that an event caused a resource spike. Avoid storing container log text or other unnecessary sensitive data in event records.

Each increment needs fixture-driven tests for first-run baselines, flapping, duplicate suppression, restarts, unavailable collectors, retention and permission-denied states. Start with read-only detection; alerts and notifications do not trigger management operations.

Other later candidates include additional Linux distributions, richer GPU support and remote access with a separate security design. None is part of the accepted Version 1 candidate.
