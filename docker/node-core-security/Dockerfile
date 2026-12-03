ARG BASE_IMAGE=docker.io/miki3421/ops-advanced-nodejs@sha256:1e00aa145320941d42064c97ba113fb7c33bcd9c5a43d3b2eb8bc5dd685c1e7f
FROM ${BASE_IMAGE}
USER root
COPY packages/*.deb SHA256SUMS /tmp/node-core-security/
RUN set -eu; cd /tmp/node-core-security; sha256sum -c SHA256SUMS; \
    test "$(find . -maxdepth 1 -name '*.deb' | wc -l)" = 12; \
    for package in libpam0g libpam-runtime libpam-modules libpam-modules-bin; do \
      test "$(dpkg-query -W -f='${Version}' "$package")" = '1.5.2-6+deb12u2'; \
    done; \
    for package in librsvg2-2 librsvg2-common librsvg2-dev gir1.2-rsvg-2.0; do \
      test "$(dpkg-query -W -f='${Version}' "$package")" = '2.54.7+dfsg-1~deb12u1'; \
    done; \
    for package in libzstd1 libzstd-dev; do \
      test "$(dpkg-query -W -f='${Version}' "$package")" = '1.5.4+dfsg2-5'; \
    done; \
    for package in zlib1g zlib1g-dev; do \
      test "$(dpkg-query -W -f='${Version}' "$package")" = '1:1.2.13.dfsg-1'; \
    done; \
    DEBIAN_FRONTEND=noninteractive dpkg -i ./libpam0g_*.deb; \
    DEBIAN_FRONTEND=noninteractive dpkg -i ./libpam-modules-bin_*.deb; \
    DEBIAN_FRONTEND=noninteractive dpkg -i ./libpam-modules_*.deb; \
    DEBIAN_FRONTEND=noninteractive dpkg -i ./libpam-runtime_*.deb \
      ./gir1.2-rsvg-2.0_*.deb ./librsvg2-*.deb ./libzstd*.deb ./zlib*.deb; \
    test -z "$(dpkg --audit)"; \
    for package in libpam0g libpam-runtime libpam-modules libpam-modules-bin; do \
      test "$(dpkg-query -W -f='${Version}' "$package")" = '1.5.2-6+deb12u3'; \
    done; \
    for package in librsvg2-2 librsvg2-common librsvg2-dev gir1.2-rsvg-2.0; do \
      test "$(dpkg-query -W -f='${Version}' "$package")" = '2.54.7+dfsg-1~deb12u2'; \
    done; \
    for package in libzstd1 libzstd-dev; do \
      test "$(dpkg-query -W -f='${Version}' "$package")" = '1.5.4+dfsg2-5+deb12u1'; \
    done; \
    for package in zlib1g zlib1g-dev; do \
      test "$(dpkg-query -W -f='${Version}' "$package")" = '1:1.2.13.dfsg-1+deb12u1'; \
    done; \
    mkdir -p /usr/share/ops-security/node-core; \
    cp SHA256SUMS /usr/share/ops-security/node-core/; \
    rm -r /tmp/node-core-security
USER nobody
