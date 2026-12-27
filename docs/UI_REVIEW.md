# Version 1 interface requirement review

Source and fixture review on 2026-12-27. This is a check of rendered fields and control wiring against `PRD.md`; the browser suite separately checks the embedded application. It is not a manual screen-reader sign-off.

| PRD module | Evidence in the interface | Limit |
| --- | --- | --- |
| Overview | `App.tsx` renders host, OS, kernel, uptime, CPU, memory and swap via `SystemPanel`; `OverviewStats` links to container, service and root-storage details; `OverviewExtras` links to top processes and recent activity. Ports and System widgets navigate to detail pages; `HistoryPanel` graphs saved resources. | A missing integration is shown as unavailable. |
| System | `SystemPanel` displays overall/per-core CPU, model, load, memory including available and cached, swap, uptime, temperature, battery and optional GPU data; `HistoryPanel` plots saved resources. | Unsupported metrics display unavailable; zero-capacity swap displays not configured. |
| Ports | `PortsPanel` displays local protocol, state, address, port, family, PID/name, binding class and exact-match Docker mapping, with search and state filters. Eligible local HTTP endpoints have an explicit browser link. | Non-loopback is labeled as a binding, never proof of external reachability. |
| Processes | `ProcessPanel` shows PID, parent PID, owner, state, CPU, memory amount/percentage and start time with search/sort. Allowlisted actions use a typed confirmation dialog. | Actions are absent for non-allowlisted targets; server policy makes the final decision. |
| Docker | `DockerPanel` shows container ID/name, image, creation/start time, state/health, ports, CPU/memory details, Compose project groups, networks, volumes, logs and storage on demand. Search, state/sort and project filters work; start/stop/restart require confirmation. | Missing/inaccessible daemon is an explicit state. The start time and heavier details load on request. |
| Services | `ServicePanel` shows system/user scopes, name, description, active/substate, unit-file state, failed count and uptime. Search/state/sort, permitted logs and confirmed actions are wired. | A service with no description may still have a valid path and action identity. |
| Storage | `StoragePanel` lists mounts, source, filesystem, total/used/available, utilization bar and read/write bytes; `PartitionPanel` shows unmounted partitions. Search/sort and bounded, opt-in home breakdown work. | Unavailable counters are labeled. |
| Network | `NetworkPanel` lists interface status, IPv4/IPv6 addresses, byte counters, up/down rates and an on-demand history chart. Search/sort works. | No remote network operation is exposed. |
| Activity | `ActivityPanel` lists timestamp, type, module, outcome and bounded target with search/sort. | Retention is configured in Settings. |
| Settings | `SettingsPanel` saves listen address, collection interval, retention, start page, navigation and optional modules; `App.tsx` saves dark/light theme. The About block displays app version and local storage/interface information. | Changes requiring restart are marked; action allowlists remain protected TOML edits. |

Cross-page: `App.tsx` displays loading/error/stale status, the navigation collapses, management outcomes surface as status/alert toasts, and modal actions manage focus. Playwright covers real-data navigation, mobile overflow, keyboard controls and automated WCAG A/AA checks. A human screen-reader review remains open.
