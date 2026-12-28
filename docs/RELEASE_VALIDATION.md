# Version 1 release validation

The owner included the merged alerts, local port baseline, and change timeline in Version 1 on 2026-12-28. The previous Console binary/source candidate at `39d4948` predates that scope and is superseded by the locally verified source-paired candidate `e5a0a62713ed`. See `V1_GATE_REVIEW.md` for the current gate matrix and `TESTING.md` for exact test and artifact evidence.

## Completed evidence

- Ten core modules and controlled management were tested with fixtures and disposable Kali/Debian environments. No pre-existing host process, service or container was changed.
- The owner reported successful keyboard and Orca passes on the Console UI and the newly added Version 1 controls. Automated feature-branch browser tests include alert settings, baseline creation, WCAG A/AA scans and keyboard navigation. The merged feature PR and main CI were shown green in owner-provided screenshots.
- The optional session notification adapter was accepted by the active notification service on a disposable graphical Kali VM. The visual banner itself was not independently observed.
- GPL-3.0-only is selected. License and dependency notices are part of the packaging workflow.

## Current validation and remaining gates

The final release delta review is recorded in `SECURITY_REVIEW.md`; no new critical/high finding was identified within its stated scope. Focused Go race tests passed for observability, store, HTTP API and startup. Go tests, Vitest 90/90, Playwright 7/7, vet, notices, two deterministic binary/source builds, checksum and archive inspection, executable comparison and disposable install/login/embedded-serving smoke all passed. Exact revision and hashes are in `TESTING.md`.

1. Owner-reported manual keyboard/Orca checks of the newly added alert, baseline and timeline controls are complete; no independent certification is claimed.
2. The owner accepted historical `HANDOVER.md` exposure and authorized making the repository public and publishing a Version 1 GitHub Release. Confirm the final tagged revision and hosted CI, then verify the published repository, tag and assets.

No validation requires weakening the actual host's security controls or changing pre-existing system targets.
