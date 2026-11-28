# Licensed under the Apache License, Version 2.0. See LICENSE and NOTICE.
ARG BASE_IMAGE=localhost/adv-postgres:20261128-perl-u4
FROM ${BASE_IMAGE}

# Build from tianon/gosu tag 1.19 with Go 1.24.13, original modules,
# CGO_ENABLED=0, GOARCH=amd64, GOAMD64=v1 and upstream build flags.
COPY gosu /usr/local/bin/gosu
RUN set -eu; \
    chmod 0755 /usr/local/bin/gosu; \
    test "$(sha256sum /usr/local/bin/gosu | cut -d' ' -f1)" = '274f0077c1d6d08ef9d47f04794f245d879792b998eb68308b69d252a94eb011'; \
    test "$(gosu --version | head -n 1)" = '1.19 (go1.24.13 on linux/amd64; gc)'; \
    test "$(gosu postgres id -u)" = '999'
