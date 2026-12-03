# Node document-library stable security overlay

This recipe builds the AMD64 ADV 1.0.8 candidate from the immutable, qualified
ADV 1.0.7 Node image. It changes exactly six Debian Bookworm packages:

| Package | Parent | Candidate |
| --- | --- | --- |
| ghostscript, libgs-common, libgs10, libgs10-common | 10.0.0~dfsg-11+deb12u8 | 10.0.0~dfsg-11+deb12u9 |
| libheif1 | 1.15.1-1+deb12u1 | 1.15.1-1+deb12u2 |
| libcups2 | 2.4.2-3+deb12u9 | 2.4.2-3+deb12u11 |

Node 22.23.4, the action proxy, OCI configuration, nobody identity, compiler,
libpq and previous native backports remain unchanged. No package is added or
removed. In particular, do not run autoremove or a distribution upgrade.

Run `acquire.sh` only in the pinned parent, with `/out` and `/evidence` on the
lab data disk. It preserves InRelease files, complete uncompressed package
indices, the parent's Debian archive keyring, exact package records, download
URIs and the installation simulation. Verify the InRelease signatures, index
hashes/sizes and every package hash against that chain. The version-controlled
SHA256SUMS supplies an additional exact build-input check. The isolated APT
container needs ordinary UID/GID and ownership capabilities to drop to `_apt`;
do not disable signature verification or substitute an unverified key.

Copy only the six verified packages to `packages/` beside this Dockerfile and
SHA256SUMS in a data-backed build context. Build with network disabled and no
automatic parent pull; an existing local alias may be passed as BASE_IMAGE only
after matching it to the pinned digest. The generated package installation
receipt is retained inside `/usr/share/ops-security/node-document`.

The frozen-database comparison is 586 to 569 raw High and 20 to 20 raw Critical,
with no added finding. These are package occurrences, not confirmed attacks.
Managed qualification is retained outside Git under
`artifacts/adv-high-native-node-20261203/` in the standalone operator collection.
It covers signed provenance, complete filesystem/package/configuration delta,
PDF/PostScript raster equality, real HEIC/AVIF consumers, malformed-input and
generic SAFER controls, CUPS IPP/option behavior and Node action-proxy controls.

Ghostscript and CUPS exports are unchanged. libheif preserves its public C API
and the unchanged installed ImageMagick consumer's relocations and decoded
pixels. Seventeen weak internal C++ RTTI/vtable exports change with the patched
async implementation; arbitrary consumers of those private symbols are not
qualified. These bounded controls are not full upstream suites, a live print
scheduler qualification or individual CVE exploit reproductions.

Debian fixed-version references:
[Ghostscript](https://security-tracker.debian.org/tracker/source-package/ghostscript),
[libheif](https://security-tracker.debian.org/tracker/source-package/libheif),
[CUPS](https://security-tracker.debian.org/tracker/source-package/cups).
Candidate image qualification, Lab Agent installation, application/data checks
and operator functional acceptance are separate gates. Restore Engine and its
Agent are excluded from this activity.
