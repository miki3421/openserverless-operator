# PostgreSQL SQLite security overlay

Rebuild from the exact installed ADV 1.0.1 PostgreSQL AMD64 image. Only
`libsqlite3-0` changes: Debian Bookworm 3.40.1-2+deb12u2 to the source-qualified
`+0ops1` backport of CVE-2025-7458. PostgreSQL 18, pgvector, libxml2, gosu,
Perl fixes and entrypoints remain unchanged.

Populate the local `sqlite/` build-context directory from `/out/sqlite/` in
`miki3421/ops-advanced-bookworm-security@sha256:65c238b1d8e0463e350c1bb815fcbd830f175f0991247a6b59b9ca226e39c582`.
The recipe checks both package-carrier checksums and the independently pinned
runtime package SHA256. No packages or private data belong in this repository.
Build offline with `docker build --network none`; never mount live data.

Run the bounded SQLite DISTINCT/ORDER BY regression and legitimate SQL controls
against both immutable images. Run `tests/native_postgres_perl_data.py` with
`ADV_POSTGRES_PARENT` set to the exact installed image and
`ADV_POSTGRES_CANDIDATE` set to the new image. It opens the same disposable
physical data directory, verifies server identity, two tenant roles/data,
pgvector, XML, subsequent writes and access denial, then removes only its own
labelled fixtures. This does not replace Agent rollout and application checks.
