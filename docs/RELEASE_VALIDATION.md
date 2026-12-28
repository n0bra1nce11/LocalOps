# Version 1 release validation

The owner included the merged alerts, local port baseline, and change timeline in Version 1 on 2026-12-28. The previous Console binary/source candidate at `39d4948` predates that scope and is superseded by the published source-paired `v1.0.0` release at `d258309b7b2e`. See `V1_GATE_REVIEW.md` for the current gate matrix and `TESTING.md` for exact test and artifact evidence.

## Completed evidence

- Ten core modules and controlled management were tested with fixtures and disposable Kali/Debian environments. No pre-existing host process, service or container was changed.
- The owner reported successful keyboard and Orca passes on the Console UI and the newly added Version 1 controls. Automated feature-branch browser tests include alert settings, baseline creation, WCAG A/AA scans and keyboard navigation. The merged feature PR and main CI were shown green in owner-provided screenshots.
- The optional session notification adapter was accepted by the active notification service on a disposable graphical Kali VM. The visual banner itself was not independently observed.
- GPL-3.0-only is selected. License and dependency notices are part of the packaging workflow.

## Final validation

The final release delta review is recorded in `SECURITY_REVIEW.md`; no new critical/high finding was identified within its stated scope. Focused Go race tests passed for observability, store, HTTP API and startup. Go tests, Vitest 90/90, Playwright 7/7, vet, notices, two deterministic binary/source builds, checksum and archive inspection, executable comparison and disposable install/login/embedded-serving smoke all passed. Exact revision and hashes are in `TESTING.md`.

The owner reported that manual keyboard/Orca checks of the new controls passed; no independent certification is claimed. The owner accepted historical `HANDOVER.md` exposure and authorized publication. GitHub confirms public repository visibility and a published `v1.0.0` Release. The tag points to `d258309b7b2e`; its main-branch `verify` job passed, and the public API reports the expected digests for the binary, source and checksum assets. Tag-triggered [Actions run #52337406564](https://github.com/n0bra1nce11/LocalOps/actions/runs/52337406564) passed its full `verify` job. No Version 1 release gate remains open.

No validation requires weakening the actual host's security controls or changing pre-existing system targets.
