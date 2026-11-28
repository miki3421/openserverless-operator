# Licensed under the Apache License, Version 2.0. See LICENSE and NOTICE.
# Rebuild from the exact ADV Node image while preserving the proxy executable.
ARG BASE_IMAGE=localhost/adv-node-parent:20261128-6681bdf2d99e
FROM ${BASE_IMAGE}

# The .deb is verified against Debian's signed bookworm-security index before
# it is put in the local build context. Build with --network none.
COPY linux-libc-dev_6.1.192-3_amd64.deb /tmp/adv-security/
USER root
RUN set -eu; \
    test "$(dpkg --print-architecture)" = amd64; \
    test "$(dpkg-query -W -f='${Version}' linux-libc-dev)" = '6.1.190-1'; \
    echo '1b699a9cf27fd36f295b8f7615b73cea8d2d11d43c275c2aca1f4a7a7d14c4ea  /tmp/adv-security/linux-libc-dev_6.1.192-3_amd64.deb' | sha256sum -c -; \
    test "$(sha256sum /bin/proxy | cut -d' ' -f1)" = '30e6b9f6cb62c730a971ff96dae49c7f93db5ab8b87c8ab52c5611cb28a721ed'; \
    dpkg -i /tmp/adv-security/linux-libc-dev_6.1.192-3_amd64.deb; \
    test "$(dpkg-query -W -f='${Version}' linux-libc-dev)" = '6.1.192-3'; \
    test -z "$(dpkg --audit)"; \
    test "$(sha256sum /bin/proxy | cut -d' ' -f1)" = '30e6b9f6cb62c730a971ff96dae49c7f93db5ab8b87c8ab52c5611cb28a721ed'; \
    rm -r /tmp/adv-security
USER nobody
