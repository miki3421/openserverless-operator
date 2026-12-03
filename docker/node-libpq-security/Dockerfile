ARG BASE_IMAGE=docker.io/miki3421/ops-advanced-nodejs@sha256:d302a8e769fc3febad1a2a0360d63fd39899dcf5aaff3234c5e3c5be55fa86d3
FROM ${BASE_IMAGE}
USER root
COPY packages/*.deb SHA256SUMS /tmp/node-libpq-security/
RUN set -eu; cd /tmp/node-libpq-security; sha256sum -c SHA256SUMS; \
    test "$(find . -maxdepth 1 -name '*.deb' | wc -l)" = 2; \
    test "$(dpkg-query -W -f='${Version}' libpq5)" = '15.19-0+deb12u1'; \
    test "$(dpkg-query -W -f='${Version}' libpq-dev)" = '15.19-0+deb12u1'; \
    dpkg -i ./*.deb; test -z "$(dpkg --audit)"; \
    test "$(dpkg-query -W -f='${Version}' libpq5)" = '15.20-0+deb12u1'; \
    test "$(dpkg-query -W -f='${Version}' libpq-dev)" = '15.20-0+deb12u1'; \
    mkdir -p /usr/share/ops-security/node-libpq; cp SHA256SUMS /usr/share/ops-security/node-libpq/; \
    rm -r /tmp/node-libpq-security
USER nobody
