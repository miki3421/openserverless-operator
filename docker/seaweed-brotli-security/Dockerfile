# Licensed under the Apache License, Version 2.0. See LICENSE and NOTICE.
ARG BASE_IMAGE=localhost/adv-seaweed-parent:20261128-aba492e2a4e4
FROM ${BASE_IMAGE}

# Verify the APK against Alpine's image-bundled signing keys before build.
COPY brotli-libs-1.2.1-r0.apk /tmp/adv-security/
RUN set -eu; \
    test "$(apk --no-network --no-cache info -v -e brotli-libs)" = 'brotli-libs-1.2.0-r1'; \
    echo '62a7e37e43bbfc1f8525a00ad2125fd5897135dc93b849733884cb78ffd8e26c  /tmp/adv-security/brotli-libs-1.2.1-r0.apk' | sha256sum -c -; \
    apk verify /tmp/adv-security/brotli-libs-1.2.1-r0.apk; \
    test "$(sha256sum /usr/bin/weed | cut -d' ' -f1)" = 'f58c2205ab58e6c0efc2dadc1a92d48e0752789820b86143912da5b8b95fc408'; \
    apk --no-network --no-cache add /tmp/adv-security/brotli-libs-1.2.1-r0.apk; \
    test "$(apk --no-network --no-cache info -v -e brotli-libs)" = 'brotli-libs-1.2.1-r0'; \
    test "$(sha256sum /usr/bin/weed | cut -d' ' -f1)" = 'f58c2205ab58e6c0efc2dadc1a92d48e0752789820b86143912da5b8b95fc408'; \
    test "$(sha256sum /entrypoint.sh | cut -d' ' -f1)" = '426b7be2ef4bbab486ee4964678f5d69cb0ffe92bbfce09af0935886254b9729'; \
    rm -r /tmp/adv-security
