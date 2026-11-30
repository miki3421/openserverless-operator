# ADV High: Go 1.26.11 executable-only overlay

Build the same pinned upstream source/module set used by the ADV1.0.3
predecessor, with Go1.26.11 from its official linux-amd64 archive (SHA256
9849f4e04ee35303714e34fbc3ac8ab44ea3e448a95aa182f91e3b9b79c710ec).
Compile offline with CGO_ENABLED=0, GOOS=linux, GOARCH=amd64, GOAMD64=v1,
GOTOOLCHAIN=local, GOPROXY=off and go build -p 4 -buildvcs=false -mod=readonly
-race=false. Use the existing signed/sum-verified cache and go mod verify.

gosu source1.19, commit6456aaa0f3c854d199d0f037f068eb97515b7513,
with its two unchanged modules from the prior gosu qualification. Compile .
and place the binary as gosu beside Dockerfile. PostgreSQL, pgvector and
previous native-library corrections remain byte-identical.

Expected executable SHA256: 664e5970600baf4a2d3336357734f36675df1466ca8276af3baf57cbab4c91fd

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
