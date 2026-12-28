# Installation and removal

Version 1 supports manual and optional systemd user-service execution. Download the Linux archive and its checksum from the [v1.0.0 GitHub Release](https://github.com/n0bra1nce11/LocalOps/releases/tag/v1.0.0), or build from the tagged source. It runs as the current user and defaults to `127.0.0.1:9876`.

A committed development tree can produce a local candidate bundle with `make package-candidate`. This writes `dist/localops-<commit>-linux-<arch>.tar.gz` and a neighboring `.sha256` file. To verify a bundle, run `sha256sum -c <archive-name>.tar.gz.sha256` **from the directory containing both files**, then inspect/extract it with `tar -tzf` / `tar -xzf`. The bundle contains the executable, GPL-3.0-only license, third-party notices, this installation guide, the service template and the example config. The packaged executable uses the build host's glibc and should be validated on the destination distribution. A source archive for the same committed revision can be created with `git archive --format=tar --prefix=localops-<commit>-source/ <commit> | gzip -n > dist/localops-<commit>-source.tar.gz`; replace `<commit>` with the candidate revision before running the command. If distributing the binary, make that matching source revision available with it.

The manual layout and embedded serving can be checked with `make integration-install`. It builds the binary, installs it and a copy of the unit in a temporary home, verifies permissions and a temporary unit whose `ExecStart` points to the temporary executable, initializes and logs into a disposable loopback instance, then shuts it down. It never enables a real user service or modifies the normal home directory.

## Build and first run

Install Go 1.26+, Node 20.19+, and npm. From the repository root:

```sh
cd web && npm ci && cd ..
make build
read -rs LOCALOPS_PASS
printf '%s\n' "$LOCALOPS_PASS" | bin/localops init
unset LOCALOPS_PASS
bin/localops
```

The passphrase is read from a pipe and is never a command-line argument. Use at least 12 bytes. The credential is created at `${XDG_STATE_HOME:-$HOME/.local/state}/localops/credential.json` with mode 0600; the created `localops` directory has mode 0700. Visit `http://127.0.0.1:9876`. Use Ctrl-C to stop manual mode. `-listen 127.0.0.1:PORT` changes the port; non-loopback binds are rejected. `-state-dir /absolute/path` changes the state directory.

Settings can be saved from the authenticated dashboard. They create `${XDG_CONFIG_HOME:-$HOME/.config}/localops/config.toml` with mode 0600 in a mode-0700 directory. Alternatively, copy `packaging/config.example.toml` manually and set those permissions. `-config /absolute/path` selects another TOML file. Saved port, collection interval and retention changes apply on restart; explicit CLI flags override the file. A changed port also changes the dashboard URL.

Process termination is off by default. To enable it for a development process, add its exact procfs name to `process_termination_allowlist` in the protected TOML file, then restart LocalOps. The Processes page will offer a typed confirmation for matching names. Only a process owned by the current unprivileged user can be signaled, and the server rechecks its identity through a pidfd. Protected infrastructure names are rejected when the config loads and again by the action policy. Do not add system process names.

Docker lifecycle actions are also off by default. To enable start, stop and restart for a specific container, add its full 64-character ID to `docker_lifecycle_allowlist` in the protected TOML file and restart LocalOps. The Docker page requires typed confirmation. The current user must already have Docker socket access; LocalOps never changes socket permissions or groups.

Systemd lifecycle actions are off by default. Add exact `user:name.service` or `system:name.service` entries to `service_lifecycle_allowlist` and restart. The Services page requires typed confirmation and checks unit identity and state before requesting a D-Bus job. Existing OS authorization remains in force, and protected units are denied. Actions appear only when systemd reports the unit file path.

## Optional background mode

Only after manually verifying the executable and initializing the credential, copy it and the provided user unit:

```sh
install -Dm700 bin/localops "$HOME/.local/bin/localops"
install -Dm600 packaging/localops.service "$HOME/.config/systemd/user/localops.service"
systemctl --user daemon-reload
systemctl --user enable --now localops.service
```

The unit does not grant elevated privileges. View status with `systemctl --user status localops.service`. It uses the default address and state directory; edit the unit's `ExecStart` locally if either is customized. The application never installs or enables this unit automatically.

## Removal

Stop and disable the optional service if installed, then remove its unit and executable. These commands do not delete the credential or other future application state:

```sh
systemctl --user disable --now localops.service
rm "$HOME/.config/systemd/user/localops.service" "$HOME/.local/bin/localops"
systemctl --user daemon-reload
```

To remove state, inspect `${XDG_STATE_HOME:-$HOME/.local/state}/localops` and delete it yourself only when its contents are no longer needed. No automatic cleanup is performed.
