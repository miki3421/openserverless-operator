ARG BASE_IMAGE=docker.io/miki3421/ops-advanced-nodejs@sha256:ca840936fbcdb0ff2adb17895de494a9c19e84776423d40c85920aaff5381cc7
FROM ${BASE_IMAGE}
USER root
COPY packages/*.deb SHA256SUMS /tmp/node-document-security/
RUN set -eu; cd /tmp/node-document-security; sha256sum -c SHA256SUMS; \
    test "$(find . -maxdepth 1 -name '*.deb' | wc -l)" = 6; \
    for package in ghostscript libgs-common libgs10 libgs10-common; do \
      test "$(dpkg-query -W -f='${Version}' "$package")" = '10.0.0~dfsg-11+deb12u8'; \
    done; \
    test "$(dpkg-query -W -f='${Version}' libheif1)" = '1.15.1-1+deb12u1'; \
    test "$(dpkg-query -W -f='${Version}' libcups2)" = '2.4.2-3+deb12u9'; \
    dpkg -i ./*.deb; test -z "$(dpkg --audit)"; \
    for package in ghostscript libgs-common libgs10 libgs10-common; do \
      test "$(dpkg-query -W -f='${Version}' "$package")" = '10.0.0~dfsg-11+deb12u9'; \
    done; \
    test "$(dpkg-query -W -f='${Version}' libheif1)" = '1.15.1-1+deb12u2'; \
    test "$(dpkg-query -W -f='${Version}' libcups2)" = '2.4.2-3+deb12u11'; \
    mkdir -p /usr/share/ops-security/node-document; \
    cp SHA256SUMS /usr/share/ops-security/node-document/; \
    rm -r /tmp/node-document-security
USER nobody
