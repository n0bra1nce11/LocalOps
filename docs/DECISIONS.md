# Architectural decisions

## ADR-022 — Version 1 scope includes observability

On 2026-12-28 the owner confirmed that the merged local port baseline, opt-in alerts/desktop delivery and “What changed?” timeline belong to Version 1. Earlier candidate `39d4948` covered the original ten-module scope and must not be presented as the final Version 1 binary. The release tag and any binary/source bundle must come from a revision containing these features, with matching build inputs and notices. Public repository visibility and publishing a GitHub Release remain separate owner-authorized actions.

## ADR-021 — Local observations (originally planned post-Version 1)

Use one in-process sampler for opt-in disk/service/container alert rules and service/container change detection, plus an independent local procfs port-baseline sampler. Persist only normalized transitions in the protected SQLite event store. Require two successful samples for alert firing/clearing and new-port detection; retain active episodes separately from prunable event history. Desktop notifications use the current unprivileged user session D-Bus `org.freedesktop.Notifications.Notify` interface after explicit opt-in, using a no-autostart bus connection, with generic text and a ten-minute SQLite-persisted cooldown. This keeps detection active without a browser tab and avoids multiple-tab notification duplication. Absent integrations preserve prior state. Docker restart checks inspect at most 64 containers per sample to bound work.

## ADR-020 — Console dashboard presentation

Adopt the owner's Console-theme UI from the separate `LocalOps-console` clone while retaining the existing REST contracts, local collectors, authentication and controlled action policies. The interface uses bordered panes, segmented meters, a responsive top navigation and dark/light terminal-inspired palettes. Bundle pinned `@fontsource/jetbrains-mono` 5.2.8 (OFL-1.1) in the embedded frontend so fonts work offline; remove the unused Lucide dependency. A keyboard skip link bypasses the ten-item navigation, and narrow screens place storage values below their meters to prevent clipping. The top navigation replaces the earlier collapsible sidebar at the owner's request. Manual assistive-technology testing of this revision is a release gate.

## ADR-019 — committed full-text third-party notices

Include full license texts for the executable's imported Go modules and the production frontend's installed npm dependency tree in a single committed `THIRD_PARTY_NOTICES.txt`. Generate it from the local pinned dependency trees and fail CI/candidate packaging when `make check-notices` detects drift. Include upstream MIT text for `victory-vendor` 36.9.2 because its npm package omits a root license file; include its vendored D3 license files and quickselect attribution, since its package-level `MIT AND ISC` label omits a BSD-3-Clause vendored component. This keeps candidate bundles offline and reviewable. It does not settle project-source ownership or GPL corresponding-source delivery for a public binary.

## ADR-018 — sandboxed Chromium on a supported CI runner

Keep Playwright's `chromiumSandbox: true` for browser tests. The private Ubuntu 24.04 run downloaded Chromium but all six tests failed at launch because the runner's AppArmor user-namespace policy denied the browser sandbox. Select GitHub's Ubuntu 22.04 runner, for which Playwright 1.55.1 provides a Chromium build and Ubuntu's newer unprivileged user-namespace restriction is absent by default. Do not use `--no-sandbox`, disable AppArmor, or weaken runner kernel policy. Recheck this choice when changing Playwright or the runner image; a successful hosted run is still required.

## ADR-017 — GPL-3.0-only project license

The project owner selected GPL-3.0-only on 2026-12-27. Add the unmodified GPL version 3 text at repository root, identify the project code with the SPDX expression `GPL-3.0-only`, and include the license in local candidate bundles. Third-party dependencies remain under their own licenses. Before public binary distribution, make the matching corresponding source available and complete a dependency-license and ownership review. This decision does not authorize publication.

## ADR-001 — Modular monolith and REST/SSE

Use one Go process with module boundaries and a React client. REST supports explicit validation; SSE suits one-way live metrics. No broker or microservice deployment is needed.

## ADR-002 — Localhost-only Version 1

Reject non-loopback listeners even when configured. Remote access requires a separate TLS, identity and threat-model scope. Port is configurable.

## ADR-003 — OS authorization is authoritative

No automatic Docker group or socket permission changes, privilege escalation, or shell passthrough. Operations fail if the existing user lacks permission.

## ADR-004 — Explicit unavailability

Collectors return status/timestamp with nullable optional values. Missing temperature, battery, GPU, Docker or permissions are never rendered as numeric zero.

## ADR-005 — Development baseline

Workspace provides Go 1.26.12, Go 1.27.5, and Node 20.20.2. The installed Go 1.27.5 fails to resolve standard-library packages here, so development uses Go 1.26.12. Dependencies will be pinned and documented when added.

## ADR-006 — SQLite driver

Use `github.com/mattn/go-sqlite3` v1.14.34 through `database/sql`. This adds a C compiler requirement for builds (`CGO_ENABLED=1`) but keeps SQLite in the executable and avoids the larger pure-Go runtime footprint. The driver and its checksum are pinned in `go.mod`/`go.sum`. Revisit if release portability or measured idle memory misses target.

## ADR-007 — systemd D-Bus visibility

Use `github.com/coreos/go-systemd/v22` v22.8.0 for system and user service inventory. The adapter opens each existing D-Bus connection on demand, lists loaded units and installed unit files, then closes it. The API exposes only normalized `.service` fields and scope status; raw D-Bus access and mutating methods are absent. Collection errors are isolated per scope. No host service operation is performed during collection or tests.

Service lifecycle policy uses an exact scope/name allowlist in protected TOML, empty by default. The API requires session, Origin, CSRF, a typed operation/target phrase, and current unit path; it also compares description when the inventory provides one. Critical unit names are denied even if allowlisted. The D-Bus adapter issues only start, stop or restart with `replace` and waits for the job result. Existing user/system bus authorization is authoritative. Tests use fake buses; no host service was changed. The frontend shows actions only for allowlisted units with a known path.

## ADR-008 — local Docker SDK inventory

Use the official split Moby Docker SDK (`github.com/moby/moby/client` v0.6.4 and `github.com/moby/moby/api` v1.57.1). Pin the client to `unix:///var/run/docker.sock` rather than accepting `DOCKER_HOST`, which could redirect an ostensibly local dashboard to a remote daemon. The adapter only calls list methods and exposes an allowlisted response model. Docker access inherits the process user's existing permissions; no socket permissions or groups are changed. The SDK increases dependency and binary size, to be measured during benchmarking.

## ADR-009 — optional hardware data through sysfs

Read thermal zones, battery capacity/status, and DRM card PCI IDs through local sysfs with bounded directory iteration. Missing or malformed optional devices yield empty lists and do not fail the required procfs snapshot. Per-core CPU percentages use consecutive procfs samples with null on the first sample or counter reset. No subprocess or privileged hardware probe is required.

## ADR-010 — protected TOML settings with restart semantics

Use `github.com/BurntSushi/toml` v1.6.0 for the optional user configuration file. Unknown keys, unsafe values, symlinks and group/other-readable files are rejected. The Settings API persists a complete owner-only file by atomic rename and audits the change. The current process keeps its established listener and collector timers; saved startup values apply after restart. CLI flags take precedence, so users should remove a corresponding override when adopting a saved value. Landing page, navigation visibility and optional module disablement now use the same restart semantics.

## ADR-013 — browser test and development dependency refresh

Use Playwright 1.55.1 with the installed system Chromium for local end-to-end tests. A Playwright setup function starts a disposable unprivileged LocalOps instance, then stops it and removes test state. CI installs its own Playwright Chromium on an ephemeral runner. Vite 8.4.6, Vitest 4.1.12, the matching React plugin and PostCSS 8.5.35 replace older development dependencies after `npm audit` identified high and critical advisories. These versions support Node 20.19+; the refreshed lockfile is pinned. The development proxy sets the fixed local Origin header through Vite's proxy headers option. Production requests do not use that proxy.

## ADR-011 — process termination via explicit allowlist and pidfd

Keep process termination disabled by default. A user must add exact development process names to `process_termination_allowlist` in the protected TOML file and restart. A request binds PID, name, procfs start ticks and a typed confirmation to a current session and CSRF token. The server rejects privileged execution, foreign UID, itself, PID 1/2 and protected process names. A pidfd is opened before a final identity check and only SIGTERM is sent through that handle. Unsupported pidfd or insufficient OS permissions fail closed. Tests inject fake lookup and signal functions; no real host process has been signaled.

## ADR-012 — Docker lifecycle allowlist

Keep Docker lifecycle actions disabled by default and allow only full 64-character IDs explicitly placed in `docker_lifecycle_allowlist`. This avoids name reuse as a target selector. A request binds operation, ID, name, image, creation time and typed confirmation. The server re-inspects the target and checks state before calling only the SDK's start, stop or restart method through the local Unix socket. Existing Docker permissions remain authoritative. Deletion, pruning, arbitrary SDK options and raw API forwarding are absent. Tests use fake clients; no live container has been modified.

## ADR-014 — shared system SSE sampling

Four simultaneous streams previously called the system collector four times per interval. Use one worker that starts on the first subscriber, stops on the last, and distributes the newest immutable SSE frame through bounded one-item channels. Authentication remains per HTTP stream, checked before every frame; the existing four-client cap remains. This bounds system collection independently of connected-client count without storing a persistent background snapshot. Full-dashboard CPU did not show a measurable reduction in short same-workstation comparisons because other module requests still scale with browser count; do not claim a performance improvement from the shared stream alone.

## ADR-015 — frontend lint and formatting gates

Use project-local ESLint 9 with `typescript-eslint` recommended rules and Prettier 3 for the React/TypeScript source and browser tests. The current Node 20.20.2 development and CI runtime is supported by this dependency set. ESLint 10's current transitive cache dependencies declare Node 22 or newer, so upgrading ESLint requires a coordinated Node upgrade. Pin versions in `package-lock.json`, run lint and formatting checks through `make test`, and keep generated `web/dist` assets outside these checks. The one-time Prettier change is mechanical; behavior is verified by the existing TypeScript, unit and browser suites.

## ADR-016 — patched Go dependencies and CI toolchain

The Docker SDK transitively imports OpenTelemetry tracing. Official `govulncheck` identified reachable GO-2026-6974 symbols at 1.35.0, so pin the fixed OpenTelemetry core, trace and metric modules at 1.47.0. The repeated source scan found zero affected vulnerabilities on Go 1.26.12. `go mod tidy` records a minimum `go 1.26.0`. A private CI run showed that `setup-go` resolved the `1.26` selector to vulnerable Go 1.26.11 even though 1.26.12 was available; pin CI to 1.26.12 so source scans and release builds use the verified fixed patch. CI also runs pinned `govulncheck@v1.11.0` against source. A Windows-only x/sys module advisory remains outside the Linux import graph. Recheck dependencies during release validation.
