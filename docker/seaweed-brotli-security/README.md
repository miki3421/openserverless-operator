# ADV SeaweedFS Brotli candidate

The base is the exact amd64 manifest
`sha256:aba492e2a4e4c90bff795745e8e660affa1f09e7650f5981bd7bccd1a06cd931`
selected from the deployed multiarch index
`sha256:4e61d15fd35994cb1e43e1e553dff106794841fd9a99ade2fc8c8bfce4d7872d`.
Import its verified layers from the retained OCI archive first.

The sole package update is Alpine v3.24 `brotli-libs` `1.2.0-r1` to
`1.2.1-r0`. The input APK and index were downloaded from Alpine v3.24 main,
verified with `apk verify` using the image's trusted keys, and kept outside
Git. APK SHA-256: `62a7e37e43bbfc1f8525a00ad2125fd5897135dc93b849733884cb78ffd8e26c`.
Build offline with `docker build --network none`; inspect config, binary hash,
package state, and Trivy differential before considering a rollout. The
SeaweedFS executable is preserved unchanged.
