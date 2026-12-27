# Security

LocalOps is not release-ready. See `docs/THREAT_MODEL.md` and `docs/SECURITY_REVIEW.md`. The listener is localhost-only; startup rejects root and setuid execution. Sensitive reads require authentication, and writes require an exact local Origin and CSRF token. Docker and systemd authority remain with the operating system. Process termination is disabled by default and, when explicitly allowed, uses a pidfd-bound SIGTERM with ownership and identity checks. Docker and systemd start, stop and restart are also disabled by default and require exact allowlists, identity checks and typed confirmation. Do not expose a development build to untrusted networks. Vulnerability reporting instructions will be established before public release.

Container logs may contain secrets from the container itself. The log API is authenticated, on demand, bounded, marked `no-store`, and never records log text in the activity database. The UI shows a sensitivity notice and allows the user to hide the loaded text.

Systemd journal text has the same sensitivity. The service log API accepts only validated unit names and scopes, calls a fixed `journalctl` binary without a shell, caps output, and relies on existing journal permissions. It never records journal text in the activity database.
