# Licensed under the Apache License, Version 2.0. See LICENSE and NOTICE.
# Narrow SQLite overlay on the installed ADV 1.0.1 PostgreSQL image.
ARG BASE_IMAGE=docker.io/miki3421/ops-advanced-postgres@sha256:7005f754d719088d33eb9867d04716fe1570c2d98d480db3378ef098f16adbc9
FROM ${BASE_IMAGE}
COPY sqlite/ /tmp/ops-sqlite/
RUN set -eu; \
    test "$(dpkg-query -W -f='${Version}' libsqlite3-0)" = '3.40.1-2+deb12u2'; \
    test "$(sha256sum /usr/lib/postgresql/18/bin/postgres | cut -d' ' -f1)" = '3072560a8e4bd70947decc6e4f31cd4712931f639c20812096ae8c77e122ae42'; \
    cd /tmp/ops-sqlite; sha256sum -c SHA256SUMS; \
    echo 'cc139bc3551b34a12506fee7a35d3bfd9c55db26b60e77ca0c9e3745521f86fe  libsqlite3-0_3.40.1-2+deb12u2+0ops1_amd64.deb' | sha256sum -c -; \
    dpkg -i libsqlite3-0_3.40.1-2+deb12u2+0ops1_amd64.deb; \
    test "$(dpkg-query -W -f='${Version}' libsqlite3-0)" = '3.40.1-2+deb12u2+0ops1'; \
    test -z "$(dpkg --audit)"; \
    mkdir -p /usr/share/ops-security/sqlite; \
    cp SOURCE SHA256SUMS patched-source.sha256 sqlite-distinct-order.patch copyright changelog distinct-test.log ./*.dsc /usr/share/ops-security/sqlite/; \
    rm -r /tmp/ops-sqlite
