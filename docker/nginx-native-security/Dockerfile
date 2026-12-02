ARG BASE_IMAGE=docker.io/miki3421/ops-advanced-nginx@sha256:f02ae3892e010a107c96ccfc37268cf1e5b19637a361fef967446e61ed278485
FROM ${BASE_IMAGE}
USER root
COPY packages/*.deb SHA256SUMS /tmp/nginx-native-security/
RUN set -eu; cd /tmp/nginx-native-security; \
    sha256sum -c SHA256SUMS; \
    test "$(find . -maxdepth 1 -name '*.deb' | wc -l)" = 8; \
    dpkg -i ./*.deb; test -z "$(dpkg --audit)"; \
    test "$(dpkg-query -W -f='${Version}' apt)" = '3.0.4'; \
    test "$(dpkg-query -W -f='${Version}' libapt-pkg7.0)" = '3.0.4'; \
    for p in libgssapi-krb5-2 libk5crypto3 libkrb5-3 libkrb5support0; do \
      test "$(dpkg-query -W -f='${Version}' "$p")" = '1.21.3-5+deb13u2'; done; \
    test "$(dpkg-query -W -f='${Version}' libzstd1)" = '1.5.7+dfsg-1+deb13u1'; \
    test "$(dpkg-query -W -f='${Version}' zlib1g)" = '1:1.3.dfsg+really1.3.1-1+deb13u1'; \
    test "$(dpkg-query -W -f='${Version}' libxml2)" = '2.12.7+dfsg+really2.9.14-2.1+deb13u3+0ops1'; \
    mkdir -p /usr/share/ops-security/nginx-native; \
    cp SHA256SUMS /usr/share/ops-security/nginx-native/; \
    rm -r /tmp/nginx-native-security
USER 101
