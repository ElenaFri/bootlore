# BootLore

[![codecov](https://codecov.io/gh/ElenaFri/bootlore/branch/main/graph/badge.svg)](https://codecov.io/gh/ElenaFri/bootlore)

A Linux boot observer that turns system startup logs into a readable, real-time timeline

## Rationale

Tools such as `journalctl`, `dmesg` and `systemd-analyze` expose different parts of startup: logs, kernel messages, service states and timing. BootLore brings boot events into one chronological account, adding classification and context to help explain what happened. It complements these tools; it is read-only and does not change the system's boot configuration.

## Boot replay

A fast boot is hard to follow in real time. BootLore can replay the startup timeline at a readable pace, with controls to pause, change speed, or replay it again:

![BootLore replay at pace 0.2](bootlore-replay.gif)

## Getting started

BootLore is written in Go and has no external dependencies.

```sh
make build
```

### Commands

| Command | What it does |
|---|---|
| `bootlore collect` | Print a boot's events from journald, a captured export or stdin |
| `bootlore live` | Replay the current boot, then follow new events live (Ctrl-C stops) |
| `bootlore timeline` | Chronological timeline with boot-relative offsets (`+1.200s`) |
| `bootlore summary` | One-screen overview: counts, warnings, failures, timing, subsystems |
| `bootlore services` | Failed systemd services and reconstructed startup timings |
| `bootlore timing` | Boot duration: systemd's startup summary, phases and milestones |
| `bootlore compare` | Contrast two boots: duration (broken down per phase), counts and service-failure changes |
| `bootlore report` | Export a boot's full diagnosis (summary + timing + services) as text, markdown or JSON |
| `bootlore doctor` | Check system compatibility and journal permissions (exit 1 if a check fails) |
| `bootlore explain` | Explain events at three levels of detail |
| `bootlore errors` | Only warnings and failures — what went wrong |
| `bootlore tui` | Interactive monitor: views, navigation, filtering, detail, paced boot replay (needs a tty) |

Most commands accept `--input FILE` (a `journalctl -b -o json` export), piped
JSON (`journalctl -b -o json | bootlore collect`), or the system journal (the
default in a terminal; force it with `--journal`). Use `--view human` for
BootLore's interpretation; `log` (the default) preserves original messages.
`--category` filters any command, e.g. `--category network,storage`; available
categories are `kernel`, `hardware`, `storage`, `network`, `systemd`,
`security`, `desktop`, `other` and `unclassified`. Warnings and failures are
highlighted in terminal output; set `NO_COLOR=1` to disable colors.

Reading the system journal requires membership in `systemd-journal`; otherwise
BootLore may see only your user-session journal, not the system boot. Add your
account with `sudo usermod -aG systemd-journal "$USER"` and log in again, or
pipe a boot directly: `sudo journalctl -b -o json | bootlore timing`.

## Installation

`make install` installs `/usr/bin/bootlore`, the man page, an optional systemd
unit and a `sysusers.d` snippet. It supports `DESTDIR`/`PREFIX`, creates the
`bootlore` account via `systemd-sysusers`, and leaves the service disabled.
Build as your normal user, then install as root; installation does not rebuild
and needs no Go toolchain on root's `PATH`:

```sh
make build
sudo make install
```

Remove everything it added with:

```sh
sudo make uninstall
```

### Distribution packages (RPM / DEB)

Packaging definitions live under `packaging/`. RPM and DEB packages use the
same `make install` layout as manual installs, create the `bootlore` account at
install time, and leave the service disabled (opt-in).

```sh
# RPM (openSUSE / Fedora), from a source tarball named bootlore-<version>.tar.gz
rpmbuild -ba packaging/rpm/bootlore.spec

# DEB (Debian / Ubuntu): copy packaging/debian to ./debian at the source root
cp -r packaging/debian debian && dpkg-buildpackage -us -uc -b
```

Both have been built and installed end-to-end (RPM on openSUSE, DEB on
Debian 13): the account is created, the service is present but not enabled.
See [docs/releasing.md](docs/releasing.md) for release and package-signing steps.

> **SELinux note.** On systems with SELinux in enforcing mode (e.g. openSUSE
> or Fedora targeted policy), a system service cannot execute a binary left in
> a home directory (it is labelled `user_home_t`, not `bin_t`). Always run the
> *installed* `/usr/bin/bootlore`, never `./bin/bootlore` from your build tree,
> when starting the service — `make install` labels it correctly.

### Optional systemd service

`bootlore tui --vt N` is intended for service mode: systemd assigns the terminal
(`TTYPath`) and BootLore verifies it. BootLore does not seize an occupied
terminal and exits cleanly if the requested one is unavailable.

The optional unit runs the TUI on `tty9` as an unprivileged user. It is ordered
after `systemd-journald`, does not delay boot, and is opt-in. `make install`
creates the account through `systemd-sysusers`; enable the service as root:

```sh
systemctl enable --now bootlore.service
```

The account gets read-only journal access through `systemd-journal` and needs
no other privilege. The service runs `bootlore tui --vt 9 --view human`. Each
switch to `tty9` (`chvt 9` or Ctrl-Alt-F9) replays the boot at a readable pace,
then follows the journal live (at the default pace, no faster than five events
per second). During replay, `p` pauses, `+`/`-` change speed, `space` skips to
the end and `r` restarts; `1`/`2` toggle LOG/HUMAN. To use another terminal, set `TTYPath=/dev/tty8` and `--vt 8` in a drop-in
created with `systemctl edit bootlore.service`.

The same replay works in any terminal:

```sh
bootlore tui --replay --view human           # retell the boot at a readable pace
bootlore tui --replay --view human --pace 2  # twice as fast
```


## Development

The project is developed test-first (TDD) with three tiers of tests — unit,
integration and system. See [`docs/testing.md`](docs/testing.md) for the full
workflow.

```sh
make test        # fast unit loop
make test-all    # unit + integration + system
make ci          # everything CI runs (lint + all tests)
make help        # list all tasks
```
