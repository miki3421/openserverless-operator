#!/bin/sh
# Run in an isolated, pinned parent-image container with /out and /evidence
# bound to the laboratory data disk. No cluster or running service access.
set -eu
apt-get update > /evidence/apt-update.log 2>&1
cp /etc/apt/sources.list.d/debian.sources /evidence/
cp /var/lib/apt/lists/*InRelease /evidence/
cp /usr/share/keyrings/debian-archive-keyring.pgp /evidence/
for index in /var/lib/apt/lists/*Packages*; do
  /usr/lib/apt/apt-helper cat-file "$index" > "/evidence/$(basename "$index").raw"
done
set -- apt=3.0.4 libapt-pkg7.0=3.0.4 \
  libgssapi-krb5-2=1.21.3-5+deb13u2 libk5crypto3=1.21.3-5+deb13u2 \
  libkrb5-3=1.21.3-5+deb13u2 libkrb5support0=1.21.3-5+deb13u2 \
  libzstd1=1.5.7+dfsg-1+deb13u1 zlib1g=1:1.3.dfsg+really1.3.1-1+deb13u1
apt-get -s --no-install-recommends install "$@" > /evidence/simulated-install.txt
apt-cache show "$@" > /evidence/package-index-records.txt
cd /out
apt-get --print-uris download "$@" > /evidence/package-uris.txt
apt-get download "$@" > /evidence/package-download.log 2>&1
sha256sum ./*.deb > SHA256SUMS
