#!/bin/sh
# Isolated pinned-parent container; /out and /evidence use the lab data disk.
set -eu
apt-get update > /evidence/apt-update.log 2>&1
cp /etc/apt/sources.list.d/debian.sources /evidence/
cp /var/lib/apt/lists/*InRelease /evidence/
cp /usr/share/keyrings/debian-archive-keyring.gpg /evidence/
for index in /var/lib/apt/lists/*Packages*; do
  /usr/lib/apt/apt-helper cat-file "$index" > "/evidence/$(basename "$index").raw"
done
set -- libpam0g=1.5.2-6+deb12u3 libpam-runtime=1.5.2-6+deb12u3 \
  libpam-modules=1.5.2-6+deb12u3 libpam-modules-bin=1.5.2-6+deb12u3 \
  librsvg2-2=2.54.7+dfsg-1~deb12u2 librsvg2-common=2.54.7+dfsg-1~deb12u2 \
  librsvg2-dev=2.54.7+dfsg-1~deb12u2 gir1.2-rsvg-2.0=2.54.7+dfsg-1~deb12u2 \
  libzstd1=1.5.4+dfsg2-5+deb12u1 libzstd-dev=1.5.4+dfsg2-5+deb12u1 \
  zlib1g=1:1.2.13.dfsg-1+deb12u1 zlib1g-dev=1:1.2.13.dfsg-1+deb12u1
apt-get -s --no-install-recommends install "$@" > /evidence/simulated-install.txt
apt-cache show "$@" > /evidence/package-index-records.txt
cd /out
apt-get --print-uris download "$@" > /evidence/package-uris.txt
apt-get download "$@" > /evidence/package-download.log 2>&1
sha256sum ./*.deb > SHA256SUMS
