# API contract (planned; implemented routes marked)

All API routes use `/api/v1`. A structured JSON error shape is planned; current errors are plain text. Sensitive endpoints require a session. Current logout requires origin and CSRF; future management writes also require operation-specific confirmation. No cross-origin access is intended.

| Route | Purpose | State |
| --- | --- | --- |
| `GET /api/v1/health` | minimal readiness `{"status":"ok"}`, no sensitive data | implemented |
| `GET /api/v1/overview` | combined snapshot | planned |
| `GET /api/v1/system` | procfs host snapshot; requires session cookie | implemented initial subset |
| `GET /api/v1/ports` | local procfs socket inventory; requires session cookie | implemented initial subset |
| `GET /api/v1/processes` | read-only procfs process inventory; requires session cookie | implemented initial subset |
| `POST /api/v1/processes/terminate` | narrowly controlled SIGTERM; requires configured allowlist, session, Origin, CSRF and exact target confirmation | implemented initial subset |
| `GET /api/v1/docker` | read-only local Docker inventory; requires session cookie | implemented initial subset |
| `POST /api/v1/docker/action` | start, stop or restart one explicitly allowlisted container; requires session, Origin, CSRF and exact confirmation | implemented initial subset |
| `GET /api/v1/services` | read-only system and user systemd service inventory; requires session cookie | implemented initial subset |
| `POST /api/v1/services/action` | guarded start, stop or restart of an explicitly allowlisted unit; requires session, Origin, CSRF and exact confirmation | implemented initial subset |
| `GET /api/v1/storage` | local mounts and statfs usage; requires session cookie | implemented initial subset |
| `GET /api/v1/network` | local interface addresses, counters and rates; requires session cookie | implemented initial subset |
| `GET /api/v1/activity` | filtered local audit events; requires session cookie | implemented initial subset |
| `GET/PUT /api/v1/settings` | effective and saved startup configuration; requires session, PUT also Origin and CSRF | implemented initial subset |
| `GET /api/v1/history` | persisted resource samples; requires session cookie | implemented initial subset |
| `GET /api/v1/events` | SSE snapshots | planned |

Final response shapes and management routes will be documented when implemented and tested.

`GET /` and `/assets/*` serve the compiled local dashboard from the Go executable. The static pages contain no sensitive data until authenticated API calls succeed.

Current auth routes: `POST /api/v1/login` accepts `{"password":"..."}` from the exact local Origin, returns `{"csrf":"..."}` and an HttpOnly SameSite=Strict session cookie. Five failed guesses block login for one minute. `GET /api/v1/session` returns the CSRF value for a valid cookie. `POST /api/v1/logout` requires the cookie, exact local Origin and `X-CSRF-Token`, then revokes the session. The session lasts at most eight hours. The system response includes timestamp, hostname, OS, kernel, uptime, aggregate CPU percentage (null on first sample), per-core `{index,percent}` readings (null on first sample), CPU model, load averages, memory/swap bytes, and optional sysfs `temperatures`, `batteries`, and `gpus`. A missing device returns an empty list. GPU records currently contain card name and PCI vendor/device IDs; GPU utilization is pending.

The current ports response is an array of `{port,protocol,state,address,family,binding,pid,process_name}`. `binding` is `loopback` or `non_loopback`; non-loopback does not establish external reachability. PID/name are null when procfs ownership is inaccessible. Docker mappings and filtering are pending.

The current process response is an array of `{pid,ppid,name,uid,owner,state,start_time,start_ticks,cpu_percent,memory_bytes,memory_percent}`. CPU is null on first sample or after PID identity changes. Processes inaccessible through procfs are omitted. `start_ticks` is the procfs identity token required for a termination request.

Process termination is disabled by default. If `process_termination_allowlist` is explicitly populated in the protected TOML file and the unprivileged process is restarted, `POST /api/v1/processes/terminate` accepts `{pid,expected_name,expected_start_ticks,confirmation}` where confirmation is exactly `TERMINATE <pid>`. It requires the session cookie, exact local Origin and `X-CSRF-Token`. The server checks current UID, allowlisted name, protected names, PID, parent PID and procfs start ticks, then opens a pidfd, rechecks identity and sends only SIGTERM. Responses are 204 on accepted signal, 400 on malformed input, 401/403 on denied access, or 503 if auditing is unavailable. Requests and outcomes are audited by PID. No arbitrary signal, command or raw process API is exposed. Tests use fake signal functions; real host process termination has not been tested.

Storage returns `{source,filesystem,mount_point,status,usage}` per mount. `usage` is null and status `unavailable` when statfs fails. Network returns `{name,status,addresses,counters_available,received_bytes,transmitted_bytes,download_bytes_per_second,upload_bytes_per_second}`. Speeds are null before a second sample or if counters reset. Directory scans, disk I/O, network history and management are pending.

Services returns `{timestamp,system,user}`. Each scope has `status` (`available`, `unavailable`, or `permission_denied`), `services`, `running`, and `failed`. Each service has `name`, `description`, `active_state`, `sub_state`, `unit_file_state`, and `fragment_path` when listed by systemd. Loaded and installed `.service` units are merged through systemd D-Bus. Uptime and logs are pending.

Service lifecycle actions are disabled by default. With an exact `scope:name` entry in `service_lifecycle_allowlist` and a restart, `POST /api/v1/services/action` accepts `{scope,operation,name,expected_description,expected_fragment_path,confirmation}`. Scope is `user` or `system`; operation is `start`, `stop`, or `restart`. Confirmation is the uppercase operation followed by the scope and name, such as `STOP user:demo.service`. The server checks the allowlist, protected names, current D-Bus identity and state, then waits for the narrow systemd job result. A description omitted by the service inventory may be left empty; the unit path remains required. Existing OS authorization applies. The route requires session, exact Origin, CSRF and audit. The Services page presents actions only for allowlisted units with a known path. Tests use fake D-Bus clients; live services have not been changed.

Docker returns `{timestamp,status,containers,running,networks_status,networks,volumes_status,volumes}`. The adapter uses the existing local Unix socket only and returns normalized container name, ID, image, creation time, state, health, Compose project and published ports. Networks expose ID/name/driver; volumes expose name/driver. Labels, mount paths and raw Docker responses are not exposed. Each inventory segment reports `available`, `unavailable`, or `permission_denied`. Container stats, logs and storage usage are pending.

Docker lifecycle actions are disabled by default. With a full 64-character ID in `docker_lifecycle_allowlist` and a restart, `POST /api/v1/docker/action` accepts `{operation,id,expected_name,expected_image,expected_created,confirmation}`. Operation is only `start`, `stop`, or `restart`; confirmation is exactly the uppercase operation, a space, and the full ID. The server checks the allowlist, current inspected identity, and permitted state before calling a narrow Docker SDK method through `unix:///var/run/docker.sock`. Only `created`/`exited` containers may start; only `running` containers may stop or restart. The route requires a session, exact local Origin, CSRF token, and available audit store. No deletion, pruning, arbitrary options, raw Docker API, or socket permission changes are exposed. Tests use fake Docker clients; live containers have not been modified.

History accepts optional `since` (RFC3339, default last seven days) and `limit` (1–10000, default 1000). It returns the latest matching metric samples in time order, with `at`, nullable `cpu_percent`, `memory_used_bytes`, and `swap_used_bytes`. Activity accepts optional `module` and `limit` (1–1000, default 100) and returns newest first with `at`, `type`, `module`, `outcome`, and optional `target`. Startup, shutdown, first occurrence of a system collection failure, and rejected authentication/authorization responses are recorded. Denial events do not include passphrases, cookies, request bodies, or paths. Management action audit coverage remains pending.

Settings GET returns `{active,saved,restart_required,active_process_termination_allowlist,active_docker_lifecycle_allowlist,active_service_lifecycle_allowlist}`. Each values object contains `listen`, `collection_interval`, and `history_retention`. PUT accepts one complete values object with those three fields, requires the session cookie, exact local `Origin`, and `X-CSRF-Token`, and returns the updated view. The listener must be numeric loopback; interval is 1s–1m and retention is 1h–720h. Saving atomically writes an owner-only TOML file, preserves the manually configured process, Docker and service allowlists, audits request/outcome, and requires a restart to take effect. Startup flags override corresponding saved values. Theme is currently stored in the browser; dashboard and module preferences are pending.
