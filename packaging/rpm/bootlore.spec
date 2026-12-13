#
# spec file for package bootlore
#
# A readable, real-time view of Linux boot logs.
# Builds and installs through the project Makefile (DESTDIR/PREFIX aware), so
# the package layout never diverges from `make install`.
#
# Tested on openSUSE Tumbleweed. On Fedora, replace the openSUSE %service_*
# scriptlet macros with their %systemd_* equivalents (noted below).
#

# Release builds are stripped; avoid generating empty debug subpackages.
%global debug_package %{nil}

Name:           bootlore
Version:        0.1.1
Release:        0
Summary:        A readable, real-time view of Linux boot logs
License:        MIT
URL:            https://github.com/ElenaFri/bootlore
Source0:        %{name}-%{version}.tar.gz

BuildRequires:  golang(API) >= 1.27
BuildRequires:  systemd-rpm-macros
# The optional service and its account need systemd (sysusers, unit handling).
Requires:       systemd
%{?systemd_ordering}

%description
BootLore turns systemd journal data into a readable, chronological account of
system startup: what happened, when, and why it matters. It complements
journalctl, dmesg and systemd-analyze with classification, human-readable
descriptions and educational explanations, and ships an optional, opt-in
systemd service that narrates the boot on a spare virtual terminal.

%prep
%autosetup -n %{name}-%{version}

%build
# Stamp the package version into the binary (bootlore version).
make build VERSION=%{version} GO_BUILD_FLAGS=-trimpath GO_LDFLAGS="-s -w"

%install
make install DESTDIR=%{buildroot} PREFIX=%{_prefix}

%pre
# Register the service with systemd before the files land (openSUSE macro;
# on Fedora use: %%systemd_pre bootlore.service).
%service_add_pre bootlore.service

%post
# Create the dedicated unprivileged account from the shipped sysusers.d file,
# then wire up the service (still disabled: it is opt-in).
systemd-sysusers %{_sysusersdir}/%{name}.conf || :
%service_add_post bootlore.service

%preun
%service_del_preun bootlore.service

%postun
%service_del_postun bootlore.service

%files
%license LICENSE
%doc README.md
%{_bindir}/bootlore
%{_mandir}/man1/bootlore.1%{?ext_man}
%{_unitdir}/bootlore.service
%{_sysusersdir}/bootlore.conf

%changelog
* Sun Dec 13 2026 Elena FRISON <e_gavrilova_frison@zohomail.eu> - 0.1.1-0
- Add a paced TUI replay with pause, speed controls, restart and skip.
- Replay the boot when the service VT becomes active, then follow live events.
- Add a replay demo and document replay controls.
- Highlight warnings and failures in terminal output; honor NO_COLOR.
- Redact local network and device identifiers from the replay demo.
- Build release packages with pathless, stripped Go binaries.
