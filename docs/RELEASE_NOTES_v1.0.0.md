# LocalOps 1.0.0

LocalOps is a local-first Linux operations dashboard for Kali and Debian-based systems. It runs as an unprivileged user, listens on `127.0.0.1:9876` by default, and serves its React interface from one Go executable. Project code is GPL-3.0-only.

## Highlights

- Ten integrated views: Overview, System, Ports, Processes, Docker, Services, Storage, Network, Activity and Settings.
- Live local metrics, saved resource history and searchable process, socket, container and service inventories. Unsupported integrations report unavailable data.
- Controlled, default-off process, Docker and systemd actions with exact allowlists, typed confirmation, OS authorization checks and audit records.
- Confirmed local listening-port baselines, opt-in disk/service/container alerts with deduplication, optional session desktop notifications, and a “What changed?” timeline.
- Dark and light themes, responsive Console layout, keyboard navigation and owner-reported Orca checks.

## Install

Download the `linux-amd64.tar.gz` archive, its `.sha256` file, and the matching `source.tar.gz` archive for this tagged revision. Verify the checksum from the download directory with `sha256sum -c <archive>.sha256`, extract the archive, then follow `INSTALLATION.md` inside it. The binary needs a compatible Linux/glibc environment. It does not install a persistent service automatically.

## Limits

Docker, systemd, temperature, battery and GPU details depend on local permissions, hardware and available services. A non-loopback listener does not prove external reachability. Alert desktop delivery requires an existing graphical session notification service. The local browser interface is not intended for remote exposure. See `README.md`, `SECURITY.md`, `docs/BENCHMARKS.md` and `docs/ROADMAP.md` for further details.
