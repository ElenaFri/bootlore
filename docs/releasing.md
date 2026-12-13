# Releasing BootLore

Releases are prepared and published manually; CI does not build, sign or publish release artifacts. Never put a private signing key in the repository or a release asset.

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

After confirming the fingerprint through a trusted channel, import the key into the RPM keyring with `sudo rpm --import RPM-GPG-KEY-BootLore`. Publish the public key and its full fingerprint alongside the RPMs (for example, as GitHub release assets and in the release notes). Users should verify the fingerprint before importing it. The public key is safe to distribute; the private key is not. Rebuilding or modifying an RPM after signing invalidates its signature.

## DEB signature

A standalone `.deb` does not carry a signature that APT verifies. For a `.deb` attached to a release, sign it with a detached GPG signature using the same release key:

```sh
KEY_ID=YOUR_GPG_KEY_ID
gpg --local-user "$KEY_ID" --armor --detach-sign \
  --output bootlore_0.1.1_amd64.deb.asc \
  bootlore_0.1.1_amd64.deb
gpg --verify bootlore_0.1.1_amd64.deb.asc bootlore_0.1.1_amd64.deb
```

Publish the `.asc` file with the `.deb`, and publish the public key and its fingerprint as described above. For an APT repository, sign the repository metadata (`InRelease` or `Release.gpg`) instead; this project does not currently provide an APT repository.
