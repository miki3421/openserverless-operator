# Licensed under the Apache License, Version 2.0. See LICENSE and NOTICE.
ARG BASE_IMAGE=docker.io/miki3421/ops-advanced-python@sha256:c70050c3fca2254b895014d59ee8777a781e88d0bc3e5265a7ca2dc16ca35485
FROM ${BASE_IMAGE}
COPY libxml2/ /tmp/ops-libxml2/
USER root
RUN set -eu; \
    test "$(dpkg-query -W -f='${Version}' libxml2)" = '2.9.14+dfsg-1.3~deb12u6'; \
    cd /tmp/ops-libxml2; sha256sum -c SHA256SUMS; \
    echo '06cb2780944dc5b236aeed459c541fe7e1a106cdffe65243a2134ad8d569ee69  libxml2_2.9.14+dfsg-1.3~deb12u6+0ops1_amd64.deb' | sha256sum -c -; \
    dpkg -i libxml2_2.9.14+dfsg-1.3~deb12u6+0ops1_amd64.deb; \
    test -z "$(dpkg --audit)"; mkdir -p /usr/share/ops-security/libxml2; \
    cp SOURCE SHA256SUMS patched-source.sha256 libxml2-cve-2026-6653.patch copyright changelog test-build.log runtest.log remaining-tests.log test-summary.txt ./*.dsc /usr/share/ops-security/libxml2/; \
    rm -r /tmp/ops-libxml2
USER nobody
