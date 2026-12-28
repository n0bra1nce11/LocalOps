# Version 1 release validation

The owner included the merged alerts, local port baseline, and change timeline in Version 1 on 2026-12-28. The previous Console binary/source candidate at `39d4948` predates that scope and is superseded. See `V1_GATE_REVIEW.md` for the current gate matrix and `TESTING.md` for exact test and artifact evidence.

## Completed evidence

- Ten core modules and controlled management were tested with fixtures and disposable Kali/Debian environments. No pre-existing host process, service or container was changed.
- The owner reported a successful keyboard and Orca pass on the Console UI. Automated feature-branch browser tests include alert settings, baseline creation, WCAG A/AA scans and keyboard navigation. The merged feature PR and main CI were shown green in owner-provided screenshots.
- The optional session notification adapter was accepted by the active notification service on a disposable graphical Kali VM. The visual banner itself was not independently observed.
- GPL-3.0-only is selected. License and dependency notices are part of the packaging workflow.

## Remaining before claiming the expanded Version 1 release is ready

1. Complete the final-diff review; focused Go race tests passed for observability, store, HTTP API and startup. The current tree already passed Go, Vitest 90/90, Playwright 7/7, vet, notices and disposable install.
2. Build a reproducible Linux candidate and matching source archive from that revision, inspect their contents and record SHA256 hashes. Repeat a disposable install/login/embedded-serving smoke for the new binary.
3. Complete or explicitly qualify the manual keyboard/Orca pass for the newly added alert, baseline and timeline controls.
4. Review the final diff for critical/high security findings and record the result.
5. Before public visibility, resolve the historical `HANDOVER.md` copies in Git history. Public repository visibility and GitHub Release publication each require an explicit owner decision.

No validation requires weakening the actual host's security controls or changing pre-existing system targets.
