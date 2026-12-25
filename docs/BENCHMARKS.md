# Benchmarks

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

After SSE integration, two further cold authenticated renders measured **132 ms and 230 ms** with the same test method. The updated frontend was 586.98 kB minified JavaScript (158.85 kB gzip). Connected-client backend CPU/RSS and four-client load remain unmeasured.
