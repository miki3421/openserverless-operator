# Licensed under the Apache License, Version 2.0. See LICENSE and NOTICE.
ARG BASE_IMAGE=localhost/adv-kubegres-parent:20261128-409413ceab46
FROM ${BASE_IMAGE}

# Build `manager` from the upstream v1.18 tag with Go 1.24.13, the original
# module set, CGO_ENABLED=0, GOOS=linux, GOARCH=amd64 and `go build -a`.
COPY --chown=65532:65532 manager /manager
