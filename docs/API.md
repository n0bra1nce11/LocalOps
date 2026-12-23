# API contract (planned; implemented routes marked)

All routes use `/api/v1`. JSON errors have `error.code` and `error.message`. Sensitive endpoints require a session. Writes require origin, CSRF and operation-specific confirmation. No cross-origin access is intended.

| Route | Purpose | State |
| --- | --- | --- |
| `GET /api/v1/health` | minimal readiness `{"status":"ok"}`, no sensitive data | implemented |
| `GET /api/v1/overview` | combined snapshot | planned |
| `GET /api/v1/system` | host metrics | planned second increment |
| `GET /api/v1/ports` | local socket inventory | planned |
| `GET /api/v1/processes` | process inventory | planned |
| `GET /api/v1/docker/*` | Docker visibility | planned |
| `GET /api/v1/services` | systemd visibility | planned |
| `GET /api/v1/storage` | filesystem stats | planned |
| `GET /api/v1/network` | interface stats | planned |
| `GET /api/v1/activity` | filtered audit events | planned |
| `GET/PUT /api/v1/settings` | application preferences | planned |
| `GET /api/v1/events` | SSE snapshots | planned |

Final response shapes and management routes will be documented when implemented and tested.
