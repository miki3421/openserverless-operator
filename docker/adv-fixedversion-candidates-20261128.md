# ADV Critical findings with a Trivy FixedVersion

At the 28 November 2026 ATLAS checkpoint, 31 Critical occurrences were marked
as requiring action. The exact current scan reports provide a `FixedVersion`
for 22 of them. Five local AMD64 image candidates cover all 22 occurrences.
The other nine have no `FixedVersion` in the current Trivy evidence and need
their separate exact-image applicability decisions. On 29 November the five
AMD64 candidates were pushed under new, digest-verified Docker Hub tags. They
have not been installed on an Engine.

| Image | Candidate change | Critical raw before → candidate |
| --- | --- | ---: |
| PostgreSQL | Perl `5.36.0-7+deb12u4`; gosu 1.19 rebuilt with Go 1.24.13 | 16 → 3 |
| Node.js | `linux-libc-dev 6.1.192-3` | 20 → 18 |
| SeaweedFS | Alpine `brotli-libs 1.2.1-r0` | 1 → 0 |
| Kubegres | v1.18 rebuilt with Go 1.24.13 | 2 → 0 |
| FerretDB | v1.6.0 rebuilt with Go 1.25.7 and pgx v5.13.0 | 4 → 0 |

These five-image totals use one offline Trivy 0.76.2 database and compare the
same image families. They are **not** the historical six-image comparison or
the current ATLAS dashboard totals. The controlled total is 43 → 21 raw
Critical occurrences, with no newly introduced Critical occurrences. A
`FixedVersion` only tells us what version contains a scanner-recognized fix;
Go standard-library and pgx code embedded in an executable require rebuilding
that executable. `linux-libc-dev` is header-only, so its package update does
not change the running kernel.

The PostgreSQL candidate passed a same-volume restart test with synthetic
tenant data, pgvector, XML and cross-tenant isolation. FerretDB passed a
synthetic MongoDB ping/insert/read/count test across the parent-to-candidate
switch on the same PostgreSQL volume. Kubegres starts and retains all 59 Go
module identities; its upstream cluster suite needs `kind`, which is absent
here. Its cluster behavior remains to be qualified before rollout.

Recipes and pinned hashes are in the five component directories beside this
file, plus `docker/postgres-perl-security/`. The exact 31-item matrix and
candidate scan differentials are retained outside Git in the Codex Security
standalone artifact collection under
`artifacts/adv-critical-fork-20261128/`. Package archives, toolchains, runtime
state, synthetic-test logs and credentials stay outside Git.

The published digest-pinned references and repository visibility
are in [adv-security-registry-candidates-20261129.json](adv-security-registry-candidates-20261129.json).
SeaweedFS is in a private Docker Hub repository; its future Agent pull needs
authorized registry credentials. PostgreSQL and Node.js use existing public
repositories; Kubegres and FerretDB use newly created public repositories.

Rolling out requires an ATLAS Agent capability for these component images,
followed by exact-digest rescan and automatic reassessment. The currently
deployed ADV images, data and ATLAS decisions remain unchanged by publication.
