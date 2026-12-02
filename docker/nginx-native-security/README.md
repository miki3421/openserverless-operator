# ADV Nginx stable native package update

This overlay preserves the qualified Nginx 1.30.6 image, its unprivileged user
101, modules, static assets, configuration, entrypoint and libxml2 source backport.
It updates only eight Debian Trixie packages to the exact versions in Dockerfile.
The four Kerberos libraries move together; APT/libapt, zstd and zlib use stable
security point releases. No full-distribution upgrade or new package is involved.

Acquire in an isolated pinned-parent container with data-backed `/out` and
`/evidence` mounts using `acquire.sh`. APT verifies Debian's signed indices.
Retain the InRelease files, uncompressed Packages indices, original parent
keyring, package URI records and simulation. Verify the complete signed index
and package hash chain. Compare the downloaded files to this directory's
committed SHA256SUMS; never replace the committed hashes from a later download.
The simulation must show exactly eight upgrades, no installs and no removals.

Build offline with this Dockerfile, this SHA256SUMS and a `packages/` directory
containing only those eight `.deb` files. Assert the exact package-name set and
version delta, clean dpkg audit, identical OCI runtime configuration, and complete
file delta confined to package-owned paths and installation metadata/cache.

Qualification on 2026-12-02 used the same Trivy 0.76.2 database before and after:
Critical 1 to 1, High 129 to 69, Medium 189 to 172, Low 189 to 189; no new
finding. The inherited Critical libxml2 qualification applies only after proving
the complete library and retained source-backport receipt are byte-identical.
No additional runtime applicability claim follows from a package match alone.

Both images passed static HTTP, missing-file 404, XSLT, gzip content equality,
HTTPS certificate verification and denial of an untrusted certificate. Native
controls cover Kerberos context/GSS name lifecycle, zlib/zstd roundtrips and
malformed compressed inputs. No live Kerberos KDC/credential integration or
individual Kerberos exploit reproduction is claimed. Preserve that limitation.

Candidate: `docker.io/miki3421/ops-advanced-nginx:adv-106-security-20261202-amd64-r1@sha256:cea783a4e3ebedff522cfc9ae79b6999b5375347ac03dcf0acefd7660b3f7c4e`.
Deployment is a separate, scoped Agent operation. Engine Lab alone is authorised;
its explicit laboratory backup exception does not waive identity, data custody,
rollback cache, readiness, runtime invocation or application functional checks.
