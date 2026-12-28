# Version 1 observability increment (original plan title: post-Version 1)

Status: merged on `main` at `1bb2ba4`. Locally verified; the Kali VM session notification service accepted one generic test message through the LocalOps adapter. Visual display was not independently observed. The owner added this increment to Version 1 on 2026-12-28. The previous Console candidate is superseded. Management permissions and localhost-only network scope remain the same.

## Behavior

- A port baseline is created only by an authenticated, CSRF-protected, explicitly confirmed dashboard action. It contains local TCP `LISTEN` and UDP `UNCONN` bindings keyed by protocol, family, address and port; PID and process name are display-only because they change across restarts. An absent baseline never creates a new-port alert.
- The Go process compares later local procfs snapshots to the baseline on a bounded interval, including when no browser tab is open. A new binding must appear in two successful observations before it is recorded. A failed read does not erase state or resolve an alert. A wildcard/non-loopback binding is labeled as a local binding, never as proven external reachability. Users can deliberately replace the baseline after reviewing changes.
- Disk, service and container alert rules are opt-in. A disk alert fires at 90% used and clears below 85%; service and container alerts fire only on confirmed failed/unhealthy states. Two consecutive observations are required for both firing and resolution. State transitions, not every poll, are stored. Each rule/target has one active episode with acknowledgement and notification cooldown.
- Alerts appear in the dashboard. Linux desktop notifications are separately opt-in and sent through the existing user's session D-Bus notification service without autostarting a bus. Absence of a graphical session or notification server is a nonfatal unavailable delivery, not a collection failure. Notification text contains only bounded type/target/status, never log contents, credentials or process command lines.
- A bounded event timeline marks new ports, service failures/recoveries, and container restarts/health changes alongside CPU and memory history. The interface describes these as nearby observations, not causal proof. The configured retention prunes resolved transition events. Active alert episodes remain until resolved, acknowledged or their rule is disabled.

## Security and performance

The new APIs require the existing session and Host checks; baseline/rule/acknowledgement writes also require Origin, CSRF and strict bodies. No arbitrary commands, host scans, Docker writes or service writes are added. Port and optional integration samplers use bounded timeouts, skip disabled modules, and never delay the two-second system metric loop. Collection and notification errors are isolated. The default alert/notification state is off; creating a baseline is explicit. On-disk state remains in the existing mode-0600 SQLite database.

## Verification

Use fixture-driven Go tests for baseline creation/replacement, two-sample detection, duplicate suppression, unavailable collectors, disk hysteresis, service/container transitions, acknowledgement and notification cooldown, store migration/retention, and HTTP authorization/CSRF/input validation. Use Vitest and Playwright for rule settings, alert rendering, desktop-notification opt-in state, and timeline/chart navigation. Record build, race, lint, browser and idle-resource results without touching actual host services or containers.

## Current implementation notes

The Go sampler checks alerts and service/container changes every 30 seconds independently of dashboard tabs; port baselines are sampled every 15 seconds. Docker restart detection reads start timestamps for at most 64 containers per sample and skips unavailable inspections. A local `org.freedesktop.Notifications.Notify` call is attempted only for opted-in firing transitions; no browser permission or tab is required. The frontend shows notification delivery as off, awaiting event, cooldown, available or unavailable. Detector state is held in memory while active alert episodes, rule settings and notification cooldown timestamps persist in SQLite. Port baseline and change events share the configured activity retention.
