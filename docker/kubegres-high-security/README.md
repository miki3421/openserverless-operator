# Kubegres1.18 High remediation candidate (2 December2026)

Rebuild the existing upstream v1.18 controller source (commit98ee74207a6e3ae8fa19eb0dc0cf3636fa81105a) using the previously
verified official Go1.26.11 linux/amd64 toolchain. Apply these exact go.mod/go.sum
files; the controller/API/template source remains unchanged. The minimum selected
fixes are x/net0.62.0, x/oauth2 0.27.0 and x/text0.43.0 (required by x/net; above
the0.41.0 scanner fix). Their module graph also selects x/sys0.49.0,
x/term0.47.0, x/tools0.51.0 and test go-cmp0.6.0. Kubernetes0.28.0 and
controller-runtime0.16.0 remain unchanged. Downloads use proxy.golang.org and
sum.golang.org verification; production build is offline/read-only:

```
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 GOAMD64=v1 GOTOOLCHAIN=local \
GOPROXY=off GOSUMDB=off go build -p4 -buildvcs=false -mod=readonly -o manager ./cmd/main.go
```

Build Dockerfile offline with the tested manager. It inherits the exact deployed
ADV1.0.4 Kubegres image, changing only /manager bytes; config, ownership65532,
mode and original layers must match. Current fixed-DB scans show High36→0,
Critical0→0, Medium32→1, Low2→0. This is a bounded dependency update, not an
upstream Kubegres release or complete ADV High qualification.

Copy qualification/adv_qualification_test.go into internal/controller of separate
disposable baseline/candidate source copies. With the verified dependencies,
`go test -p4 -count=1 -run TestADV -v ./internal/controller` checks actual local
TLS/HTTP2 Kubernetes-client reads and explicit403 refusal (two bounded calls),
missing-resource reconcile, repeated first-primary generation/ownership/image/
PVC-template size, and preservation of an unrelated PVC. The fake-client test
needs github.com/evanphx/json-patch v5.6.0+incompatible in the test graph only;
it is not added to the production lockfiles or executable. Both copies pass.
The image also passes a network-disabled, read-only, nonroot --help smoke check.
These controls do not replace the full upstream real-cluster suite, failover,
load or host qualification. Independent review passed. Agent-only Lab rollout with a
fresh verified Full K3s backup, automatic app tests and data proofs remain due.
Restore Engine and its Agent must not be updated by this activity.
