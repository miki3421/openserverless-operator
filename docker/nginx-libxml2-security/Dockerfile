ARG BASE_IMAGE=docker.io/nginx/nginx-unprivileged@sha256:e17bfe33eecc8fd86ca9f12c665f21270b0d88b09a0f13bfdede3fcd795f5fda
FROM ${BASE_IMAGE} AS build
USER root
RUN set -eu; sed -i 's/^Types: deb$/Types: deb deb-src/' /etc/apt/sources.list.d/debian.sources; \
    apt-get update; apt-get build-dep -y --no-install-recommends --arch-only -P nopython libxml2=2.12.7+dfsg+really2.9.14-2.1+deb13u3; \
    apt-get install -y --no-install-recommends ca-certificates python3
WORKDIR /build
RUN apt-get source --download-only libxml2=2.12.7+dfsg+really2.9.14-2.1+deb13u3; \
    dpkg-source -x *.dsc source
COPY libxml2-cve-2026-6653.patch changelog.py /security/
RUN set -eu; cd source; mkdir -p /out; \
    sha256sum parser.c > /out/base-source.sha256; \
    patch --batch --fuzz=0 -p1 < /security/libxml2-cve-2026-6653.patch; \
    sha256sum parser.c > /out/patched-source.sha256; \
    python3 /security/changelog.py; \
    DEB_BUILD_OPTIONS=nocheck DEB_BUILD_PROFILES=nopython dpkg-buildpackage -B -d -us -uc -j4 -Pnopython; \
    cp ../*.dsc ../libxml2_*_amd64.deb /out/; \
    cp debian/changelog debian/copyright /security/libxml2-cve-2026-6653.patch /out/; \
    cd /out; sha256sum ./*.deb > SHA256SUMS
FROM ${BASE_IMAGE}
USER root
COPY --from=build /out/ /tmp/libxml2-security/
RUN set -eu; test "$(dpkg-query -W -f='${Version}' libxml2)" = '2.12.7+dfsg+really2.9.14-2.1+deb13u3'; \
    cd /tmp/libxml2-security; sha256sum -c SHA256SUMS; dpkg -i libxml2_*_amd64.deb; test -z "$(dpkg --audit)"; \
    mkdir -p /usr/share/ops-security/libxml2; \
    cp base-source.sha256 patched-source.sha256 SHA256SUMS changelog copyright ./*.dsc ./*.patch /usr/share/ops-security/libxml2/; \
    rm -r /tmp/libxml2-security
USER 101
