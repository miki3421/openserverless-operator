# ADV FerretDB Go and pgx security candidate

Base: deployed FerretDB multiarch index
`sha256:f26cdb07433c057d428e5605136248b08587d7188adafcecd2c8b075e63d6863`;
its exact amd64 manifest is
`sha256:9b5efabddb6195af8c40f8253a3416f8ffd9ef73cc2bdbd70926405692252242`.
The application source is upstream tag `v1.6.0`, commit
`2b469b46591bb8cf754fa13914e317dcba1b7795`, matching the deployed
binary's VCS revision. Replace its `go.mod` and `go.sum` with the pinned
manifests beside this README in a clean checkout.

The patch upgrades `github.com/jackc/pgx/v5` from `v5.4.2` to `v5.13.0`
and its required Go modules. `v5.13.0` includes fixes published after
Trivy's minimum `v5.9.0`. Compile with verified Go `1.25.7` (official
archive SHA-256
`12e6d6a191091ae27dc31f6efc630e3a3b8ba409baf3573d955b196fdf086005`),
`CGO_ENABLED=0`, `GOOS=linux`, `GOARCH=amd64`, `GOAMD64=v1`, and
`go build -race=false ./cmd/ferretdb`. Generate version metadata and set
`version.txt` to `v1.6.0+adv.security.20261128` before compiling. Fetch
Go modules through `proxy.golang.org` with `sum.golang.org` verification,
then build with `GOPROXY=off`.

Expected candidate executable SHA-256:
`d7912ddf5304fa2b0bbf2e4322ef5a7a6e7f6bc4c48c71cc44cbed9edf14a76b`.
Keep binary, module cache and signed/downloaded inputs outside Git. The
Dockerfile replaces only `/ferretdb` over the original runtime image.
Validate application behavior and Trivy differential before rollout.
Docker reserializes the original image config's null `OnBuild` field on local
import; the effective runtime config and every rootfs diff ID are preserved,
but the local imported config digest is distinct from the registry manifest.

The opt-in `tests/native_ferretdb_fixedversion_smoke.py OUTPUT_JSON CLIENT_BINARY`
starts a fresh PostgreSQL volume and an isolated Docker network. Build
`CLIENT_BINARY` from `tests/ferretdb_fixedversion_client/` using its pinned
`go.mod`/`go.sum`. The test seeds a document through the parent FerretDB,
switches only the FerretDB process image, and verifies the retained document
through the candidate. It cleans up only its labeled containers, network and
volume.
