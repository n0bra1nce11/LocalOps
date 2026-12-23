# Security

LocalOps is not release-ready. See `docs/THREAT_MODEL.md`. Intended production listener is localhost-only, unprivileged, authenticated and protected against hostile local browser origins. Docker and systemd authority remain with the operating system. Do not expose a development build to untrusted networks. Vulnerability reporting instructions will be established before public release.
