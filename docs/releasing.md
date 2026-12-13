# Releasing BootLore

Releases are prepared and published manually; CI does not build, sign or publish release artifacts. Attach only the installable `.rpm` and `.deb` to a GitHub release: do not attach a checksum manifest, public key or detached signature. Never put a private signing key in the repository or a release asset.

## Build and sign the RPM

Create the source tarball from the final release tag, then build the RPM:

```sh
VERSION=0.1.1
git archive --format=tar --prefix=bootlore-${VERSION}/ v${VERSION} | gzip -n > bootlore-${VERSION}.tar.gz
mkdir -p ~/rpmbuild/SOURCES
cp bootlore-${VERSION}.tar.gz ~/rpmbuild/SOURCES/
rpmbuild --define '_buildhost bootlore-release' -ba packaging/rpm/bootlore.spec
```

RPM signatures are added after the package is built. Keep the signing key in your local GPG keyring and back it up securely. Find its ID with `gpg --list-secret-keys --keyid-format=long`, then configure RPM to use it in `~/.rpmmacros`:

```text
%_signature gpg
%_gpg_name YOUR_GPG_KEY_ID
```

Do not commit `~/.rpmmacros` if it contains personal configuration. Sign the final RPM (adjust the path for the target architecture):

```sh
rpmsign --addsign ~/rpmbuild/RPMS/x86_64/bootlore-0.1.1-0.x86_64.rpm
```

Verify before publishing:

```sh
rpmkeys --checksig --verbose ~/rpmbuild/RPMS/x86_64/bootlore-0.1.1-0.x86_64.rpm
```

If verification reports `NOKEY`, export the public key and inspect its fingerprint:

```sh
gpg --armor --export YOUR_GPG_KEY_ID > RPM-GPG-KEY-BootLore
gpg --show-keys --with-fingerprint RPM-GPG-KEY-BootLore
```

The RPM's signature is embedded in the package. Users need the matching public key in their RPM keyring to verify it; otherwise verification reports `NOKEY`. Since the release contains no key asset, distribute the public key separately if users are expected to verify the RPM, and publish its full fingerprint through a trusted channel. Users should verify the fingerprint before importing the key with `sudo rpm --import /path/to/public-key`. A fingerprint alone does not let RPM verify the package. The public key is safe to distribute; the private key is not. Rebuilding or modifying an RPM after signing invalidates its signature. Use a BootLore-specific release key rather than reusing a key whose user ID names another project.

## DEB package

A standalone `.deb` has no signature that APT verifies. The GitHub release publishes the `.deb` without a detached `.asc` signature, so users cannot independently verify its origin with GPG. Do not describe the DEB as signed. For an APT repository, sign the repository metadata (`InRelease` or `Release.gpg`) instead; this project does not currently provide an APT repository.
