# ADV 1.0.9 Node core-library security candidate

This AMD64 recipe builds on the immutable ADV 1.0.8 Node image at
`sha256:1e00aa145320941d42064c97ba113fb7c33bcd9c5a43d3b2eb8bc5dd685c1e7f`.
It changes exactly twelve Debian Bookworm packages and no application files:

| Source | Binary packages | Parent | Candidate |
| --- | --- | --- | --- |
| PAM | libpam0g, libpam-runtime, libpam-modules, libpam-modules-bin | 1.5.2-6+deb12u2 | 1.5.2-6+deb12u3 |
| librsvg | librsvg2-2, librsvg2-common, librsvg2-dev, gir1.2-rsvg-2.0 | 2.54.7+dfsg-1~deb12u1 | 2.54.7+dfsg-1~deb12u2 |
| zstd | libzstd1, libzstd-dev | 1.5.4+dfsg2-5 | 1.5.4+dfsg2-5+deb12u1 |
| zlib | zlib1g, zlib1g-dev | 1:1.2.13.dfsg-1 | 1:1.2.13.dfsg-1+deb12u1 |

Run `acquire.sh` only in the pinned parent with output on the lab data disk.
It records Debian's signed InRelease files, the complete package indices,
the parent's archive keyring, exact package records and hashes, and the APT
installation simulation. Check that signature-to-index-to-package chain
before building. Copy only the twelve verified `.deb` files to `packages/`
beside this Dockerfile and SHA256SUMS. Build with no network or parent pull.
PAM's `libpam0g` and `libpam-modules-bin` are installed before modules to
satisfy the latter's pre-dependency. The image retains its package hash
receipt under `/usr/share/ops-security/node-core/`.

The frozen Trivy 0.76.2 database comparison on the exact image root filesystems
is 569 to 557 raw High, 2077 to 2071 raw Medium, 20 to 20 raw Critical and
no added finding. This resolves twelve High package occurrences, not twelve
distinct attack paths. The qualified controls also compare OCI configuration,
the full package and filesystem delta, Node 22 action-proxy init and three
crypto/gzip invocations, PAM API and module loading, librsvg rendering,
zlib/zstd compression, and failure handling. Public exported symbols of those
four libraries remain available. The new zlib runtime and static archive
match the signature-verified packages and have no MiniZip entry points; this
rechecks the package-specific CVE-2023-45853 exclusion for this candidate.
These are bounded image tests, not hosted application acceptance or CVE
exploit reproductions. Evidence is retained outside Git under
`/var/lib/libvirt/adv-security/adv-high-core-node-20261203` and in the
standalone Codex Security qualification artifacts.

The candidate tag is
`docker.io/miki3421/ops-advanced-nodejs:adv-109-security-20261203-amd64-r1`.
Activation requires an independent Management catalog/evidence update and
separate operator installation step. This recipe does not update Management,
Agent, Engine Lab or Restore Eng. The exact registry digest, rather than the
tag alone, is required for a later installation.
