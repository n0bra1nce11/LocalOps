# Runtime dependency license inventory

Initial local inventory on 2026-12-27 for the executable and production frontend. This records license files and package metadata; it is not a completed public-distribution notice or ownership review.

| Runtime graph | Count | Observed license identifiers or texts |
| --- | ---: | --- |
| Go modules imported by `./cmd/localops` | 25 | 19 Apache-2.0, 4 MIT, 2 BSD-style |
| Production npm packages from `npm ls --omit=dev --all` | 44 | 29 MIT, 12 ISC, 2 BSD-3-Clause, 1 `MIT AND ISC` |

The npm counts include `victory-vendor`'s combined expression in addition to the 43 single-license packages; a nested second `react-is` installation was deduplicated by package name. Go classifications were read from each cached module's `LICENSE`, `LICENSE.txt` or `COPYING` file. `github.com/opencontainers/go-digest` has an Apache-2.0 `LICENSE` for code and a separate CC-BY-SA `LICENSE.docs` for its documentation; the application imports code, not its documentation. Dependencies keep their own licenses; LocalOps project code uses GPL-3.0-only.

Before distributing a public binary, preserve applicable third-party copyright/license notices, verify that the exact built dependency versions match this inventory, and make corresponding source for the LocalOps revision available. The owner should identify any third-party code added outside the declared Go/npm dependencies.
