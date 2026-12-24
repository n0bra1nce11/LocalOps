# Security

LocalOps is not release-ready. See `docs/THREAT_MODEL.md`. The listener is localhost-only; startup rejects root and setuid execution. Sensitive reads require authentication, and writes require an exact local Origin and CSRF token. Docker and systemd authority remain with the operating system. Process termination is disabled by default and, when explicitly allowed, uses a pidfd-bound SIGTERM with ownership and identity checks. Do not expose a development build to untrusted networks. Vulnerability reporting instructions will be established before public release.
