# ADV PostgreSQL gosu candidate

Build `gosu` from upstream tag `1.19`, commit
`6456aaa0f3c854d199d0f037f068eb97515b7513`, with verified Go `1.24.13`.
The two Go module identities and hashes match the deployed `gosu` binary.
The resulting executable SHA-256 is
`274f0077c1d6d08ef9d47f04794f245d879792b998eb68308b69d252a94eb011`.

Layer the binary over the already qualified local PostgreSQL Perl candidate.
The original and candidate both switch to `uid=999(postgres)` with the same
groups. No PostgreSQL executable, pgvector extension or data directory is
changed. Verify the full startup and tenant-data regression again before
rolling out this combined candidate. This recipe does not deploy or push it.
