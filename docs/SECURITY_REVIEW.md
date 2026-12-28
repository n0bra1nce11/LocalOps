# Version 1 security review

Reviewed 2026-12-28 against the committed backend source at `c897e03`, with a frontend addendum for Console UI commit `39d4948`. This is a source and test-evidence review of the local web application and its supported management paths. It does not claim a penetration test or manual screen-reader review of the new UI.

Console addendum: The redesign retains the same-origin authenticated fetch wrapper, CSRF headers on settings/actions, the explicit `localhost` HTTP link with `noopener noreferrer`, and theme-only localStorage use. A source search found no raw HTML insertion or dynamic code evaluation in the revised React tree. The bundled font adds no network fetch; `make check-notices` and a production npm audit passed. All six embedded Playwright checks, including automated accessibility scans and the keyboard journey, passed. No new critical/high issue was identified in this frontend review. The owner's Orca report covered the preceding UI; repeat it on this revision.

## Scope and results

| Boundary | Review and evidence | Result |
| --- | --- | --- |
| Browser to HTTP API | Checked the React fetch and link paths, session handling, all registered API routes, exact Host and Origin checks, strict same-site HttpOnly cookie, CSRF checks, bounded JSON writes, no-store/CSP headers, and auth/route tests. The browser keeps the CSRF value in component state; only theme is stored in localStorage. No raw HTML insertion or dynamic code evaluation was found. | No critical or high finding identified. |
| Main process and local state | Checked root/setuid refusal, numeric loopback listener validation, server timeouts/header cap, credential and TOML mode checks, SQLite directory/database modes, parameterized queries, and retention. | No critical or high finding identified. |
| Process action | Checked default-off name allowlist, protected names, same-UID and identity checks, typed confirmation, pre/outcome audit, and pidfd-bound SIGTERM. Test evidence includes a disposable child process; no pre-existing process was signaled. | No critical or high finding identified. |
| Docker action and reads | Checked fixed local Unix socket, exact full-ID targets, default-off ID allowlist, inspect/expected identity and state checks, bounded stats/logs, and no raw API passthrough. A separate private daemon in a disposable Kali VM exercised start/restart/stop on a test-owned container. | No critical or high finding identified. Docker access remains a high-trust OS privilege. |
| systemd action and logs | Checked default-off scoped allowlist, protected units, D-Bus manager calls through existing OS authorization, inspected unit identity/state, typed confirmation, and fixed journalctl executable with validated unit argument and bounded output. A disposable Kali user unit exercised start/restart/stop. | No critical or high finding identified. System-scope actions have private bus/policy evidence, without a real privileged action. |
| Storage and database | Checked bounded, cancellable home scan with opened root, symlink and device checks; database migration, bounded retention, and audit records that omit request secrets and log text. | No critical or high finding identified. |
| Dependencies and release bundle | `npm audit --audit-level=moderate` reported zero vulnerabilities. `govulncheck@v1.11.0 ./...` on Go 1.26.12 reported zero affected vulnerabilities. `make check-notices` passed and the candidate contains GPL and pinned runtime notices. | No known affected dependency vulnerability in the scanned source. Scanner results are time-specific. |

## Residual risks and limits

- A user with access to the same browser profile or the application's Unix account can access local session/state material. Keep the state directory and account private.
- Docker socket membership grants broad host-equivalent authority outside LocalOps. The app never changes socket permissions or group membership.
- Container and journal logs can contain secrets written by their producers. They are on-demand, authenticated, bounded and excluded from activity records.
- A local HTTP service opened from Ports can redirect to another address. The dashboard link uses `localhost` and `noopener noreferrer`; the browser's behavior after a redirect is outside LocalOps control.
- Config and credential reads check file type/mode before opening. A same-UID actor able to replace files in the private state directory can race those checks; this is within that actor's existing state ownership. The application is not a privilege boundary against its own Unix account.
- A systemd unit can change between D-Bus inspect and action by name. The allowlist and OS authorization still apply; the identity check does not make that transaction atomic.
- A storage failure after a management operation can prevent the outcome audit record, even though the server logs the audit failure. Pre-action audit must succeed before action execution.
- The owner reported a successful Orca pass on the new Console UI after earlier keyboard and screen-reader checks. Native Debian user-systemd validation and hosted CI also passed. Manual accessibility evidence is owner-reported and does not constitute independent certification.

## Verification record

The focused security route and management tests, full Go/Vitest/lint/format suite, Go race/vet, embedded Playwright, VM fixture results, and benchmark methods are recorded in `TESTING.md` and `BENCHMARKS.md`. The latest exact command outcomes should be added there whenever rerun. The preceding `THREAT_MODEL.md` remains the threat inventory; this review records the cross-boundary source assessment and its limits.

## Post-Version 1 observability addendum (feature branch, 2026-12-28)

The optional observer adds no management actions, remote scans, Docker writes, shell invocation or elevated privileges. Baseline and alert-rule writes require an authenticated session, exact local Origin and CSRF token, bounded strict JSON and an audit write before state changes. The baseline requires the exact `SAVE PORT BASELINE` phrase. Alert acknowledgement addresses only an active exact rule/target. Timeline and alert reads require a session and expose only bounded normalized metadata. Successful inventories are required before alert firing/clearing; absent integrations preserve prior state. SQLite transactions protect baseline replacement, alert transitions, rule disablement and change batches. Notification text is generic and does not include target names or logs; `org.freedesktop.Notifications.Notify` is called only through a no-autostart connection to the unprivileged user's existing session bus after opt-in. Delivery failure does not trigger management behavior. Fixture tests, race tests, vet, lint, the embedded browser journey and automated accessibility checks cover these paths. The ten-minute notification cooldown is persisted in SQLite and pruned with retention, preventing repeated delivery after restarts. A real graphical session D-Bus notification delivery check on the owner's disposable VM remains to be performed; this addendum does not claim it passed.

Merged observability validation: The owner-supplied Actions screenshot shows green PR and merged-main workflows for `1bb2ba4`. A disposable graphical Kali VM accepted one generic notification through the unprivileged LocalOps session-bus adapter. A separate private fake D-Bus test remains in CI. No host permission, service, container or Docker setting was changed during this check. Visual display was not independently observed.
