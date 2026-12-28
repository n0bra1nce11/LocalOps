# Benchmarks

## Notice-bearing artifact repeatability, 2026-12-27

From committed tree `4950c5a`, two consecutive `make package-candidate GO=/usr/lib/go-1.26/bin/go` runs produced the identical local Linux amd64 candidate archive SHA256 `c5e1c59221c1defa0350ac51594fe0f65db80b4bc233c917e64713aaef9e9e10`. The archive has nine bounded entries, including full third-party notices. Its executable, project license and notice text were byte-identical to the built/source files. This is repeatability on one local toolchain, not a cross-distribution or cross-toolchain guarantee.

Targets: backend idle CPU below 1%, backend idle RSS below 50 MB where practical, initial local dashboard load below 2 seconds, 2-second default refresh and 7-day history. These are engineering targets; one observation is not a sustained guarantee.

## Baseline, 2026-12-24

- **Environment:** Kali Linux, kernel `7.1.5+kali-amd64`, x86_64, Intel Core i7-11800H (8 physical cores / 16 threads). Go 1.26.12, production frontend embedded, 16 MiB executable. Source corresponds to the development tree after `33f645c` plus the sign-out fix. The process ran unprivileged on `127.0.0.1:18885`, used a disposable state directory, the default two-second collector interval and seven-day retention, and had no active browser client.
- **Method:** `python3 scripts/benchmark_idle.py <pid> --seconds 15` sampled `/proc/<pid>/stat` CPU ticks over 15.00 seconds and `/proc/<pid>/status` RSS at one-second intervals after startup. CPU is percentage of one logical core; peak RSS is the largest sampled value. The run occurred on an otherwise normally used workstation; background load was not controlled.
- **Observed idle CPU:** 0.133% of one logical core over 15.00 seconds.
- **Observed peak RSS:** 21.57 MiB sampled over the same interval.
- **Local static transfer:** Warm-cache `curl` requests returned HTTP 200 for HTML (363 bytes, 0.001958 s), JS (580,621 bytes, 0.002000 s) and CSS (13,594 bytes, 0.002398 s). These are HTTP transfer times, not browser rendering or initial dashboard load. The two-second load target remains unmeasured.

Repeat these measurements on a quiet reference machine and under a connected dashboard before release. The current measurements only establish an initial idle baseline.

## Browser load observation, 2026-12-25

On the same Kali workstation, with Node 20.20.2, Go 1.26.12 and system Chromium 156.0.8078.129, Playwright opened a fresh browser context with an existing authenticated session and no shared HTTP cache. It timed from navigation to the embedded dashboard's first visible “Live data” status. Two local runs measured **147 ms and 150 ms**. This includes static asset retrieval, React startup and the first system API response, but excludes passphrase entry and authentication. These are workstation observations, not a repeatable guarantee or CI measurement. The built frontend was 586.62 kB minified JavaScript (158.72 kB gzip). The build still warns about a chunk over 500 kB.

After SSE integration, two further cold authenticated renders measured **132 ms and 230 ms** with the same test method. The updated frontend was 586.98 kB minified JavaScript (158.85 kB gzip).

## Connected SSE observations, 2026-12-25

On the same Kali workstation, `scripts/benchmark_connected.mjs` launched the embedded binary as an unprivileged user with disposable mode-0700 state and system Chromium 156. It authenticated one browser, confirmed the SSE response and waited for live data before invoking `scripts/benchmark_idle.py` on the backend PID for 15 seconds. A second run held four authenticated browser contexts with SSE connections. The script stopped its server and removed its state after each run.

| Connected browsers | Duration | Backend CPU, one logical core | Sampled peak backend RSS |
| --- | ---: | ---: | ---: |
| 1 | 15.00 s | 1.933% | 21.80 MiB |
| 4 | 15.00 s | 7.067% | 24.13 MiB |

These are short, uncontrolled workstation observations. The below-1% CPU target applies to the idle backend without clients; connected streams do additional collection. The four-client server limit bounds this cost. Repeat on controlled reference hardware and assess whether a shared snapshot broadcaster would reduce connected CPU use before release.

## Shared SSE comparison, 2026-12-25

After the shared sampler change, the same disposable browser script measured **4.133% CPU / 25.86 MiB peak RSS with one dashboard** and **15.066% / 28.00 MiB** then **14.600% / 23.67 MiB** with four dashboards, each over 15 seconds. To compare under similar workstation load, a detached temporary worktree at pre-change commit `87cebd9` was built with the same Go toolchain and measured **14.733% / 27.20 MiB** with four dashboards. A subsequent shared-stream run measured **14.933% / 25.59 MiB**. The benchmark script now accepts `LOCALOPS_BENCH_BINARY` to select a comparison executable. The temporary worktree and benchmark state were removed. The browser E2E cold authenticated render was 357 ms during this gate.

The test fixture verifies that four SSE subscribers trigger one simultaneous system collection rather than four. The full-dashboard CPU measurements do **not** establish an improvement: each browser independently polls network, ports, processes and other modules, and workstation load varied substantially from the earlier 7.067% observation. Repeat on controlled reference hardware before setting a connected-client performance target.

## Current idle observation, 2026-12-25

After the Docker lifecycle and partition increments, `scripts/benchmark_connected.mjs 0` launched the embedded binary unprivileged on a disposable loopback port with a private mode-0700 state directory and no browser client. It sampled `/proc/<pid>` for 15 seconds through `benchmark_idle.py`, then stopped the server and removed its state. On the same Kali/i7-11800H workstation, backend CPU was **0.200% of one logical core** and sampled peak RSS was **20.73 MiB**. This single uncontrolled run meets the initial idle targets but is not a sustained guarantee. The benchmark helper now accepts zero clients for a repeatable idle setup.

## Current build comparison, 2026-12-26

After the frontend lint/format increment (`c2a98a2`), the same disposable embedded-binary script sampled the backend for 15 seconds in each of three sequential runs on the same Kali/i7-11800H workstation. The system load was not controlled. Each run started an unprivileged loopback server with private state and cleaned it afterward. Browser runs used authenticated Chromium contexts with live SSE.

| Connected browsers | Backend CPU, one logical core | Sampled peak backend RSS |
| --- | ---: | ---: |
| 0 | 0.133% | 17.40 MiB |
| 1 | 2.067% | 21.36 MiB |
| 4 | 8.133% | 24.49 MiB |

The idle observation is within the initial CPU/RSS targets. The connected numbers vary materially from earlier samples and do not establish a stable load budget. Controlled, longer runs remain a release gate.

## Sixty-second disposable run, 2026-12-27

The embedded executable built after `457cae5` ran unprivileged on the same Kali Linux/i7-11800H workstation with a private mode-0700 state directory and loopback listener. `scripts/benchmark_connected.mjs <browsers> 60` held zero, one, then four authenticated browser contexts in separate sequential runs and sampled backend `/proc` CPU ticks and RSS. The workstation had normal background load and no reserved CPU; these results are reference observations, not isolation or worst-case bounds. Each run stopped its server and removed its temporary state.

| Connected browsers | Duration | Backend CPU, one logical core | Sampled peak backend RSS |
| --- | ---: | ---: | ---: |
| 0 | 60.00 s | 0.117% | 20.23 MiB |
| 1 | 60.00 s | 2.200% | 23.42 MiB |
| 4 | 60.00 s | 8.400% | 28.58 MiB |

The idle backend met the initial below-1% CPU and below-50-MiB RSS targets in this run. One and four connected dashboards remained within a modest absolute RSS budget but used more CPU because they poll detailed modules as well as receive system events. The dashboard's cold authenticated render was 146 ms in the matching six-test Playwright run; the two-second target excludes sign-in. Sustained performance on a quiet dedicated reference system is still unverified.

## Artifact check before the Settings About increment, 2026-12-27

The production frontend was rebuilt and embedded in the Go executable after the dependency fix, at commit `0931ef9`. On the Kali x86-64 workstation with Go 1.26.12, two independent `go build -trimpath -o <temporary output> ./cmd/localops` builds using separate fresh Go caches produced the same 17,694,080-byte ELF and SHA256 `547b73d6cb3d7c7c0e17786f900134a25f5c05c23afd540c7ee7d67cfd102d77`. The working `bin/localops` built from the same tree matched. `ldd` showed only glibc and the ELF loader as dynamic runtime dependencies. A precheck binary in the workspace had a different hash before it was rebuilt; its exact source inputs were not retained, so that earlier difference is not attributed. This establishes repeatability for the tested source and toolchain, not cross-distribution binary portability. Later frontend changes require a new artifact hash for release.

## Interface-review candidate, 2026-12-27

After the Compose filter and service-adapter changes, the embedded Playwright suite passed 6/6 and measured a 153 ms cold authenticated dashboard render on the same Kali/i7-11800H workstation. This is one uncontrolled local observation; it does not replace a quiet reference benchmark. The development candidate at `e21028a` built a 17,695,840-byte Linux amd64 ELF with SHA256 `3d08ac82344cb9b93049b869891e460b68bd3ba9b17e53a1cd11c0f3d1971303`.

From the committed `fb65a4b` tree, two consecutive `make package-candidate` runs rebuilt the frontend and Linux amd64 executable, producing the same archive SHA256 `e62b10a4c098c103486bdb239df4a9dc7198631ca9b109452926990ff2612024`. `sha256sum -c` from `dist/` succeeded. Archive inspection found seven expected entries with bounded package paths, and the bundled executable's SHA256 matched `bin/localops`. This checks repeatability for one local toolchain and source tree; it does not establish cross-distribution compatibility or quiet hardware performance.

## Quiet disposable Kali VM idle run, 2026-12-27

The owner provided an expendable Kali GNU/Linux 2026.4 VM (kernel `7.2.15+kali-amd64`, x86-64, glibc 2.43) with two virtual CPUs presented as an Intel Core i7-11800H and 1,969 MiB RAM. `systemd-detect-virt --vm` reported `oracle`. The GPL candidate binary was run as unprivileged UID 1000 with a temporary state directory and an ephemeral loopback listener. No browser was connected. The one-minute load average was 0.12 before and 0.04 after the run. `scripts/benchmark_vm_idle.py` invoked `benchmark_idle.py` against the test-owned process for 60.00 seconds, then stopped it and removed the temporary state.

Observed backend CPU was **0.067% of one logical core** and sampled peak RSS was **18.24 MiB**. This meets the initial idle targets on this quiet reference VM. It is a single run rather than a worst-case bound. The previous 60-second one/four-browser workstation observations assess connected polling cost; no connected-client CPU target is specified for Version 1. A separate cold authenticated browser render measured 153 ms on the Kali workstation, below the two-second local target. The VM uses the same glibc generation as the build host; older Debian compatibility remains unverified.

## Version 1 observer idle check, 2026-12-28 (originally planned post-Version 1)

A disposable unprivileged LocalOps instance from the observability feature tree was initialized in a temporary mode-0700 state directory on the Kali workstation, bound to a randomly selected loopback port, and left without a dashboard client for 60 seconds. `scripts/benchmark_idle.py` sampled `/proc/<test PID>/stat` and RSS once per second. The instance was terminated and its state directory removed. Port baselines and alert rules were at their default off state; the 30-second service/container change sampler remained active. This was a normally used workstation, not a quiet reference machine.

Environment: Kali Linux kernel 7.1.5, glibc 2.43, 11th Gen Intel Core i7-11800H, 16 logical CPUs, approximately 23.3 GiB RAM. One-minute load average was 1.16 before and 1.12 after the run. Observed backend CPU was **0.300% of one logical core** and sampled peak RSS was **21.16 MiB**. The final rebuilt disposable browser suite measured a cold authenticated render of **117 ms** (an earlier run measured 127 ms). These observations meet the initial idle CPU/RSS and local-load targets in this environment, but do not establish worst-case behavior with enabled rules, many containers, or a graphical notification service. The previously documented quiet Kali VM run remains the Version 1 reference measurement.
