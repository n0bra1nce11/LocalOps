# Runtime dependency license inventory

Initial local inventory on 2026-12-27 for the executable and production frontend. This records license files and package metadata; it is not a completed public-distribution notice or ownership review.

| Runtime graph | Count | Observed license identifiers or texts |
| --- | ---: | --- |
| Go modules imported by `./cmd/localops` | 25 | 19 Apache-2.0, 4 MIT, 2 BSD-style |
| Production npm packages from the pinned lockfile | 44 names / 45 name-version pairs | Two `react-is` versions are present; the Console UI adds OFL-1.1 `@fontsource/jetbrains-mono` 5.2.8 and removes `lucide-react`; other metadata is primarily MIT/ISC with two BSD-3-Clause packages and `victory-vendor` labeled `MIT AND ISC` |

The npm graph includes `react-is` 16.13.1 and 18.3.1. Go classifications were read from each cached module's `LICENSE`, `LICENSE.txt` or `COPYING` file. `github.com/opencontainers/go-digest` has an Apache-2.0 `LICENSE` for code and a separate CC-BY-SA `LICENSE.docs` for its documentation; the application imports code, not its documentation. `victory-vendor` 36.9.2 has no package-root license file and labels itself `MIT AND ISC`, but its vendored D3 source includes BSD-3-Clause and an additional ISC quickselect attribution. The project's MIT text was obtained from its [exact `v36.9.2` source tag](https://github.com/FormidableLabs/victory/blob/v36.9.2/LICENSE.txt). Dependencies keep their own licenses; LocalOps project code uses GPL-3.0-only.

`THIRD_PARTY_NOTICES.txt` now contains full local license texts for the 25 imported Go modules, all 45 npm name-version pairs, the 13 vendored D3 directories, the quickselect attribution, and the go-systemd NOTICE. `make check-notices` regenerates this text from the installed, pinned dependency trees and fails if the committed file differs. The candidate bundle includes the notices. This records the shipped texts; it does not establish project-source ownership or replace the GPL corresponding-source obligation.

Before distributing a public binary, verify that the exact built dependency versions match this inventory and make corresponding source for the LocalOps revision available. The owner confirmed on 2026-12-28 that they did not manually add third-party code or assets outside the declared dependencies. This is owner-provided provenance; public distribution still requires the matching corresponding source to be made available.
