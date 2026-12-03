# ADV Node.js libpq stable security update

Overlay the exact qualified Node.js image d302a8e7 with only Debian Bookworm
libpq5 and libpq-dev 15.19-0+deb12u1 to 15.20-0+deb12u1. Node 22.23.4, npm,
the action proxy/compiler/launcher, unprivileged nobody user, runtime environment,
native libraries/backports and kernel header packages remain unchanged.

Run acquire.sh in an isolated pinned-parent container with /out and /evidence
on the data disk. Retain the original .gpg keyring, signed InRelease files,
uncompressed Packages indices, exact package fields/hashes and installation
simulation. Independently validate the signed index chain and compare the
downloads to the committed SHA256SUMS. No new package, removal, autoremove,
distribution upgrade, server PostgreSQL upgrade or image-source change is needed.
Build offline with this Dockerfile, this SHA256SUMS and the two .deb files in
packages/. The image returns to the original nobody runtime identity.

Same-database Trivy 0.76.2 on 3 December 2026: High 650 to 586, Critical 20 to 20,
Medium 2115 to 2099 and Low 1714 to 1710. No added finding tuple. Counts are for
this image and this database, separate from earlier inventory snapshots.
Inherited Critical No qualifications require current exact-digest proof that
the qualified packages, complete filesystem outside libpq and source receipts
are unchanged. Historical backport suites are not newly executed here.

Qualification preserves OCI configuration, all package names and the full file
contract except the two package payloads/install metadata and new receipt.
SONAME and 186 exports remain unchanged. Old-built and newly built client
consumers pass URI/options/encoding/escape/SCRAM/failed-connection controls.
Both images pass action-proxy init and three crypto/gzip Node invocations.
An isolated tmpfs-only PostgreSQL 18.6 fixture also verifies authenticated SCRAM,
parameterized quotation and rollback, including the old consumer on the new
library. No live Engine database or complete upstream suite is claimed.

Candidate:
`docker.io/miki3421/ops-advanced-nodejs:adv-107-security-20261203-amd64-r1@sha256:ca840936fbcdb0ff2adb17895de494a9c19e84776423d40c85920aaff5381cc7`.
Managed proof: artifacts/adv-high-libpq-20261203 in the standalone operator
Codex Security collection. Hosted installation and app/data verification remain
separate gates. Only Engine Lab via its paired Agent is authorised; Restore
Engine and Agent must remain unchanged. The explicit per-update laboratory
backup exception waives no identity, custody, readiness or rollback guard.
