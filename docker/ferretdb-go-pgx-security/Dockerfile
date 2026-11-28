# Licensed under the Apache License, Version 2.0. See LICENSE and NOTICE.
ARG BASE_IMAGE=localhost/adv-ferretdb-parent:20261128-f26cdb07433c
FROM ${BASE_IMAGE}

# Build from the exact FerretDB v1.6.0 commit with the pinned go.mod/go.sum,
# Go 1.25.7 and the upstream production build flags. Keep the runtime base.
COPY --chown=65534:65534 ferretdb /ferretdb
