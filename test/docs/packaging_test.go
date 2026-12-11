// Guarding the distribution packaging (RPM and DEB): both must build and
// install through the same DESTDIR-aware Makefile, ship the same four
// artifacts, create the bootlore account and register the opt-in service.
// File reads only, like the other drift checks.
package docs

import (
	"regexp"
	"strings"
	"testing"
)

const (
	rpmSpec      = "../../packaging/rpm/bootlore.spec"
	debControl   = "../../packaging/debian/control"
	debRules     = "../../packaging/debian/rules"
	debChangelog = "../../packaging/debian/changelog"
)

// A released binary must report its real version, not "dev": the Makefile must
// stamp main.version at build time, and each package must pass its own version
// through to `make build`.
func TestVersionIsStamped(t *testing.T) {
	mk := readFile(t, makefile)
	if !strings.Contains(mk, "main.version") {
		t.Error("Makefile build should inject main.version via -ldflags")
	}
	if !regexp.MustCompile(`VERSION\s*[?:]?=`).MatchString(mk) {
		t.Error("Makefile should define an overridable VERSION")
	}
	spec := readFile(t, rpmSpec)
	if !regexp.MustCompile(`make\s+build.*VERSION=`).MatchString(spec) {
		t.Error("RPM build step should pass VERSION= to make build so the binary is not 'dev'")
	}
	rules := readFile(t, debRules)
	if !regexp.MustCompile(`build.*VERSION=`).MatchString(rules) {
		t.Error("debian/rules should pass VERSION= to make build so the binary is not 'dev'")
	}
}

// Both packagings must build and install via the project Makefile, so the
// install layout never diverges between `make install` and the packages.
func TestPackagesInstallViaMakefile(t *testing.T) {
	spec := readFile(t, rpmSpec)
	if !regexp.MustCompile(`make\s+install.*DESTDIR=`).MatchString(spec) {
		t.Error("RPM spec should install via `make install DESTDIR=...`")
	}
	if !regexp.MustCompile(`make\s+build`).MatchString(spec) {
		t.Error("RPM spec should build via `make build`")
	}
	rules := readFile(t, debRules)
	if !strings.Contains(rules, "make install DESTDIR=") && !strings.Contains(rules, "install DESTDIR=") {
		t.Error("debian/rules should install via `make install DESTDIR=...`")
	}
}

// The RPM must declare the four shipped artifacts and the systemd/sysusers
// lifecycle.
func TestRpmSpecShipsArtifactsAndService(t *testing.T) {
	spec := readFile(t, rpmSpec)
	if m := regexp.MustCompile(`(?m)^Name:\s*bootlore`); !m.MatchString(spec) {
		t.Error("RPM Name must be bootlore")
	}
	if !regexp.MustCompile(`(?m)^License:\s*MIT`).MatchString(spec) {
		t.Error("RPM License must be MIT")
	}
	for _, art := range []string{"_bindir", "_mandir", "_unitdir", "_sysusersdir"} {
		if !strings.Contains(spec, art) {
			t.Errorf("RPM %%files should list the %s artifact", art)
		}
	}
	if !strings.Contains(spec, "bootlore.service") {
		t.Error("RPM should manage bootlore.service in its scriptlets")
	}
	if !strings.Contains(spec, "systemd-sysusers") && !strings.Contains(spec, "sysusers") {
		t.Error("RPM should create the account via sysusers")
	}
}

// The DEB control/rules must name the package, depend on systemd and handle the
// service without enabling it by default (opt-in).
func TestDebPackagingIsOptInService(t *testing.T) {
	control := readFile(t, debControl)
	if !regexp.MustCompile(`(?m)^Package:\s*bootlore`).MatchString(control) {
		t.Error("debian/control must declare Package: bootlore")
	}
	if !regexp.MustCompile(`(?m)^Depends:`).MatchString(control) {
		t.Error("debian/control must declare a Depends field")
	}
	if !regexp.MustCompile(`(?mi)^\s*systemd,?\s*$`).MatchString(control) {
		t.Error("debian/control should list systemd as a dependency")
	}
	rules := readFile(t, debRules)
	if !strings.Contains(rules, "--no-enable") {
		t.Error("debian/rules should install the service without enabling it (opt-in)")
	}
}

// The two packagings must agree on the version, and match a single 0.x.y
// scheme for the initial distribution.
func TestPackageVersionsAgree(t *testing.T) {
	spec := readFile(t, rpmSpec)
	changelog := readFile(t, debChangelog)

	rpmVer := regexp.MustCompile(`(?m)^Version:\s*([0-9]+\.[0-9]+\.[0-9]+)`).FindStringSubmatch(spec)
	debVer := regexp.MustCompile(`^bootlore \(([0-9]+\.[0-9]+\.[0-9]+)`).FindStringSubmatch(changelog)
	if rpmVer == nil {
		t.Fatal("RPM spec has no X.Y.Z Version")
	}
	if debVer == nil {
		t.Fatal("debian/changelog has no X.Y.Z version")
	}
	if rpmVer[1] != debVer[1] {
		t.Errorf("version mismatch: RPM %s vs DEB %s", rpmVer[1], debVer[1])
	}
}
