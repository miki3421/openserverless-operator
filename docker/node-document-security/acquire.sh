#!/bin/sh
# Run only in the pinned parent image; both mounts must be on the lab data disk.
set -eu
apt-get update > /evidence/apt-update.log 2>&1
cp /etc/apt/sources.list.d/debian.sources /evidence/
cp /var/lib/apt/lists/*InRelease /evidence/
cp /usr/share/keyrings/debian-archive-keyring.gpg /evidence/
for index in /var/lib/apt/lists/*Packages*; do
  /usr/lib/apt/apt-helper cat-file "$index" > "/evidence/$(basename "$index").raw"
done
set -- ghostscript=10.0.0~dfsg-11+deb12u9 libgs-common=10.0.0~dfsg-11+deb12u9 \
  libgs10=10.0.0~dfsg-11+deb12u9 libgs10-common=10.0.0~dfsg-11+deb12u9 \
  libheif1=1.15.1-1+deb12u2 libcups2=2.4.2-3+deb12u11
apt-get -s --no-install-recommends install "$@" > /evidence/simulated-install.txt
apt-cache show "$@" > /evidence/package-index-records.txt
cd /out
apt-get --print-uris download "$@" > /evidence/package-uris.txt
apt-get download "$@" > /evidence/package-download.log 2>&1
sha256sum ./*.deb > SHA256SUMS
