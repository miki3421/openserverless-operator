# ADV High: Go 1.26.11 executable-only overlay

Build the same pinned upstream source/module set used by the ADV1.0.3
predecessor, with Go1.26.11 from its official linux-amd64 archive (SHA256
9849f4e04ee35303714e34fbc3ac8ab44ea3e448a95aa182f91e3b9b79c710ec).
Compile offline with CGO_ENABLED=0, GOOS=linux, GOARCH=amd64, GOAMD64=v1,
GOTOOLCHAIN=local, GOPROXY=off and go build -p 4 -buildvcs=false -mod=readonly
-race=false. Use the existing signed/sum-verified cache and go mod verify.

FerretDB source v1.6.0, commit2b469b46591bb8cf754fa13914e317dcba1b7795,
with the unchanged pgx5.13 manifests in ../ferretdb-go-pgx-security. Only its
build/version/version.txt marker changes to v1.6.0+adv.security.20261130.
Compile ./cmd/ferretdb and place the binary as ferretdb beside Dockerfile.

Expected executable SHA256: 81f2bd7857ba9ef2a37abf2547e3a5de2fe84e9a6489f475b150f87852de3be3

The Dockerfile changes only that executable over the exact qualified base.
Keep binaries, toolchain, private runtime receipts and caches outside Git.
Final build uses docker build --network=none --pull=false. Verify identical
image configuration, original layer prefix, all other regular-file hashes,
module sets and user/group behavior. Raw Trivy comparisons must use the same
verified database and distinguish package matches from applicability.

Use isolated PostgreSQL physical-data and FerretDB retained-document tests,
then the normal Agent-only component update with the verified Full K3s
backup and automatic frontend/action checks for existing apps. No database
major upgrade, schema/data rewrite or Restore Eng update is part of this lot.
