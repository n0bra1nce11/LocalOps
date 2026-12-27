# Remaining Version 1 release validation

The automated local tests and ten-module source checklist are recorded in `TESTING.md` and `UI_REVIEW.md`. The following evidence is still needed before Version 1 is labeled complete. Do not run management tests against pre-existing host processes, containers or services.

| Gate | What the project team can do | Help needed from the owner |
| --- | --- | --- |
| Real management integration | Run the existing allowlisted Docker restart and systemd start/stop/restart paths against test-owned targets in disposable VMs, then record logs and cleanup. | Provide an expendable Kali or Debian VM with rootless/nested Docker and a private systemd manager, or access to an equivalent isolated CI runner. Do not provide production or personal host access. The current nested Docker fixture cannot read AppArmor profiles on restart. |
| Manual accessibility | Check sign-in, navigation, tables, charts, theme switch, action confirmation focus, error and result announcements with keyboard and a screen reader; fix findings. | Run or arrange one manual pass and report OS, browser, screen reader, steps and problems. Automated axe and keyboard journeys already pass but cannot replace this review. |
| Controlled performance | Run the documented 60-second idle, one-browser and four-browser measurements plus cold load on a quiet reference system; record CPU, memory, hardware and background load. | Provide a quiet disposable reference VM or reserve a test window on a machine you authorize. The existing workstation measurements are uncontrolled. |
| Kali/Debian distribution | Test the candidate binary, login, embedded dashboard, optional unit template and removal in disposable target installations. | Provide disposable Kali and Debian VMs or CI images. Actual user-service installation on your host is not required. |
| Private CI | Inspect the GitHub Actions run for the pushed commit and resolve failures. | Share the run URL/logs or enable read access to the private repository's Actions view. Do not send credentials in chat. |
| Security and licensing | Complete an independent source/runtime review and dependency-license inventory; fix findings; rebuild and verify the final artifact. | Confirm that project-owned source may be released under the chosen GPL-3.0-only license and identify any third-party code you added outside the declared dependencies. Public publication remains a separate owner decision. |

The owner has selected GPL-3.0-only. `LICENSE` and candidate bundles carry the license text. None of the remaining validation requires weakening the actual host's security controls.
