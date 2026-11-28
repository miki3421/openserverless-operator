# ADV Node header package candidate

This recipe uses the exact ADV Node amd64 image manifest
`sha256:6681bdf2d99e482f6a699e657c41936c9f835c9ea29db7ca7eb5ba6e9dc0fb1f`.
Import the verified manifest and layers from the retained OCI archive before
building. The parent is tagged locally as
`localhost/adv-node-parent:20261128-6681bdf2d99e`.

The only package change is `linux-libc-dev` from `6.1.190-1` to `6.1.192-3`.
This contains userspace kernel headers; it does **not** update the running
kernel. The package input is obtained from the signed Debian
`bookworm-security` amd64 index dated 28 November 2026. Its expected SHA-256 is
`1b699a9cf27fd36f295b8f7615b73cea8d2d11d43c275c2aca1f4a7a7d14c4ea`.
Keep the `.deb`, signed index, and import proof outside Git.

Build offline with `docker build --network none` and then verify the effective
image config, unchanged `/bin/proxy`, package state, and Trivy differential.
This recipe is a candidate, not an authorized deployment or registry push.
