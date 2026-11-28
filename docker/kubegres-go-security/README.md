# Kubegres Go security candidate

Use upstream Kubegres tag `v1.18` (`reactive-tech.io/kubegres`) and compile
`cmd/main.go` with Go `1.24.13`, `CGO_ENABLED=0`, `GOOS=linux`, `GOARCH=amd64`,
and `go build -a`. The original binary was built with Go `1.21.8`.
The candidate and parent have the same 59 Go module identities and hashes.

Go toolchain archive `go1.24.13.linux-amd64.tar.gz` is downloaded from
`go.dev/dl` and checked against SHA-256
`1fc94b57134d51669c72173ad5d49fd62afb0f1db9bf3f798fd98ee423f8d730`.
Go modules are fetched through `proxy.golang.org` and verified through
`sum.golang.org`; the final binary is compiled with `GOPROXY=off`.

Import the exact deployed amd64 image manifest
`sha256:6f11b2ad3a2bdd19064058e082a3333bc172e4a371e0615c6c133a6ac0df4b5c`
from the retained OCI archive, tagged locally as
`localhost/adv-kubegres-parent:20261128-409413ceab46`. Build the small
image context offline from the tested binary. Validate Go build metadata,
image config, Trivy differential and controller behavior before rollout.
The candidate is local only.
