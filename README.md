# BootLore

[![CI](https://github.com/ElenaFri/bootlore/actions/workflows/ci.yml/badge.svg)](https://github.com/ElenaFri/bootlore/actions/workflows/ci.yml)
[![codecov](https://codecov.io/gh/ElenaFri/bootlore/branch/main/graph/badge.svg)](https://codecov.io/gh/ElenaFri/bootlore)

A Linux boot observer that turns system startup logs into a readable, real-time timeline

## Rationale

Linux already provides powerful tools to inspect the boot process. `journalctl`, `dmesg` and `systemd-analyze` expose a wealth of information, but each presents a different piece of the puzzle: raw logs, kernel messages, service states or timing data.

BootLore aims to bring these pieces together. It turns boot-related events into a readable, chronological account of system startup, making it easier to understand not only *what* happened, but also *when* it happened and *why it matters*. Rather than replacing existing diagnostic tools, BootLore adds a layer of context, classification and explanation to make boot analysis more accessible without sacrificing technical detail, for both practical and learning purposes.

BootLore is designed to be lightweight, read-only and non-intrusive. It observes the system without changing its boot configuration or interfering with the startup process.

## Boot replay

A fast boot is hard to follow in real time. BootLore can replay the startup timeline at a readable pace, with controls to pause, change speed, or replay it again:

![BootLore replay at pace 0.2](bootlore-replay.gif)

## Getting started

BootLore is written in [Go](https://go.dev) (see `go.mod` for the required version) and has no external dependencies.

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
| `bootlore explain` | Events with educational explanations at three depths |
| `bootlore errors` | Only warnings and failures — what went wrong |
| `bootlore tui` | Interactive monitor: views, navigation, filtering, detail, paced boot replay (needs a tty) |

Most commands accept the same sources — `--input FILE` (a `journalctl -o json`
export), piped stdin (`journalctl -b -o json | bootlore collect`), or the system
journal directly (the default in a terminal; `--journal` forces it) — and the
same views: `--view log` (faithful original messages, by default) or
`--view human` (BootLore's interpretation). `--category network,storage` keeps
only the events of the given subsystems (`kernel`, `hardware`, `storage`,
`network`, `systemd`, `security`, `desktop`, `other`, or `unclassified` to see
what BootLore could not classify); it composes with every command, e.g. with
`errors`.

Reading the system journal requires permission: if your account is not in the
`systemd-journal` group, `journalctl` shows only your own user-session journal.
BootLore then sees no system boot, so `bootlore timing` cannot measure it and
says so. Join the group with `sudo usermod -aG systemd-journal $USER` (then log
back in), or pipe the system journal once with
`sudo journalctl -b -o json | bootlore timing`.

## Installation

`make install` places the binary in `/usr/bin`, the man page under
`share/man/man1`, the optional systemd unit under `/usr/lib/systemd/system` and
a `sysusers.d` snippet under `/usr/lib/sysusers.d`. It is `DESTDIR`/`PREFIX`
aware for packaging, creates the dedicated `bootlore` account automatically
(via `systemd-sysusers`), and installs — but never enables — the service. Build
as your normal user, then install as root (installing does not rebuild, so it
needs no Go toolchain on root's `PATH`):

```sh
make build
sudo make install
```

Remove everything it added with:

```sh
sudo make uninstall
```

### Distribution packages (RPM / DEB)

Packaging definitions live under `packaging/`. Both build through the same
`make install`, so a package's layout matches a manual install exactly, create
the `bootlore` account at install time and ship the service disabled (opt-in).

```sh
# RPM (openSUSE / Fedora), from a source tarball named bootlore-<version>.tar.gz
rpmbuild -ba packaging/rpm/bootlore.spec

# DEB (Debian / Ubuntu): copy packaging/debian to ./debian at the source root
cp -r packaging/debian debian && dpkg-buildpackage -us -uc -b
```

Both have been built and installed end-to-end (RPM on openSUSE, DEB on
Debian 13): the account is created, the service is present but not enabled.

> **SELinux note.** On systems with SELinux in enforcing mode (e.g. openSUSE
> or Fedora targeted policy), a system service cannot execute a binary left in
> a home directory (it is labelled `user_home_t`, not `bin_t`). Always run the
> *installed* `/usr/bin/bootlore`, never `./bin/bootlore` from your build tree,
> when starting the service — `make install` labels it correctly.

### Optional systemd service

`bootlore tui --vt N` implements the *service mode*: the terminal is assigned
by systemd (`TTYPath`) and verified by BootLore — it never seizes a terminal,
never touches the console you are looking at, and exits gracefully when the
requested terminal is occupied or unavailable.

The optional unit starts the TUI on `tty9` at boot, under a dedicated
unprivileged account, without ever delaying the boot (it is ordered after
`systemd-journald`, requires nothing, opt-in only). The `bootlore` account is
created for you by `make install` (declared in `systemd/bootlore.sysusers.conf`
and materialised by `systemd-sysusers`; it is also re-ensured at every boot), so
you only have to enable the service, as root:

```sh
systemctl enable --now bootlore.service
```

The account gets read-only journal access through the standard `systemd-journal`
group (the unit adds it as a supplementary group); it needs no other privilege.
The service runs `bootlore tui --vt 9 --view human`, so the boot is narrated in
plain language. A fast boot is over in seconds, long before anyone looks, so
**every switch to `tty9`** (`chvt 9` or Ctrl-Alt-F9) **retells the boot as a
paced replay**: each event reappears after the real gap that separated it from
the previous one, but never faster than five events a second (a real boot logs
hundreds), then the monitor follows the journal live. During a replay, `p`
pauses, `+`/`-` double or halve the speed and `space` skips to the end; `r`
watches it again and `1`/`2` toggle LOG/HUMAN. To use another terminal,
override both values with a drop-in (`systemctl edit bootlore.service`:
`TTYPath=/dev/tty8` and `--vt 8`).

The same replay works in any terminal:

```sh
bootlore tui --replay --view human           # retell the boot at a readable pace
bootlore tui --replay --view human --pace 2  # twice as fast
```

```sh
# Read the current boot straight from the system journal (LOG view)
./bin/bootlore collect

# Same boot, as readable descriptions (HUMAN view)
./bin/bootlore collect --view human

# Follow the boot live
./bin/bootlore live

# Timeline with offsets since boot
./bin/bootlore timeline

# Educational explanations, at three depths
./bin/bootlore explain --level in-depth

# Focus on what went wrong: warnings and failures only
./bin/bootlore errors

# ...narrowed to a subsystem
./bin/bootlore errors --category storage,hardware

# Previous boot, raw messages
./bin/bootlore collect --boot -1

# Compare the current boot against the previous one
# (duration broken down per phase, so a firmware/loader slowdown
#  is never mistaken for a Linux regression)
./bin/bootlore compare

# Export the current boot's full diagnosis for a bug report or tooling
./bin/bootlore report --format markdown
./bin/bootlore report --format json --output boot-report.json

# Check whether bootlore can read the journal on this machine
./bin/bootlore doctor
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
