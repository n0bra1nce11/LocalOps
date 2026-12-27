# Version 1 acceptance review

Status on 2026-12-26: **incomplete**. This table follows `PRD.md` and the original mission. A passing automated suite does not substitute for the remaining integration, accessibility, performance and security review.

| Gate | Evidence so far | Remaining work |
| --- | --- | --- |
| Ten core modules show real local data | Read-only collectors, authenticated APIs and ten React pages are implemented; embedded Playwright visits the real local dashboard | Finish a line-by-line UI check for each PRD detail and address any gaps |
| Narrow management actions | Process pidfd action was exercised against a test-owned child; Docker SDK and systemd D-Bus transports were exercised with private fixtures; policy, confirmation, CSRF and audit tests pass. A real daemon in private user/mount/PID/network/cgroup namespaces exercised allowlisted Docker start and stop without using the host socket | Test Docker restart and systemd actions against disposable real manager instances in a safely isolated runtime; do not use host services or containers. The nested Docker daemon could not restart because AppArmor profile reads were denied |
| Accessible interface and operation feedback | Axe WCAG A/AA and automated keyboard journeys pass; confirmation dialogs manage focus; process, Docker and service action results have short-lived status/alert toasts | Complete manual keyboard and screen-reader review |
| Secure local operation | Localhost-only unprivileged startup, session, Host/Origin/CSRF, bounded inputs, protected files, audit and threat-model tests exist | Complete a broad source and runtime security review; resolve any critical or high findings |
| Offline single executable and installation | Frontend is embedded in the Go binary; manual startup and optional user-service instructions exist; a temporary unit passed `systemd-analyze verify` | Final installation/removal walkthrough in a disposable user environment and release artifact check |
| Quality and release | Go/Vitest suites, race checks, vet, embedded build and Playwright pass for recent increments; ESLint/Prettier checks run through `make test` and the existing CI workflow. Latest embedded Playwright run passed 6/6 with a 146 ms cold authenticated render | Run the complete final gate on the release candidate and verify GitHub CI remotely; `gh` is absent and the unauthenticated Actions API returns 404 for this repository |
| Measured performance | A 60-second disposable idle observation measured 0.117% of one core and 20.23 MiB sampled peak RSS; one/four connected browsers measured 2.200%/8.400% CPU and 23.42/28.58 MiB | Repeat on quiet controlled reference hardware and assess connected-dashboard polling costs |

Current priority: manual accessibility and broader security review, then isolated systemd/restart integration and controlled performance validation. Version 1 must not be labeled complete while these gates are open.
