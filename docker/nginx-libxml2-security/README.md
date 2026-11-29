# Nginx libxml2 security overlay

Keep Nginx 1.30.6, its modules, configuration, entrypoints and unprivileged user.
Build the installed Trixie libxml2 source package with the existing narrow
CVE-2026-6653 halt-state guards. Only the runtime libxml2 package is installed;
this is not a cross-distribution binary or a public libxml2 structure change.

APT verifies the Debian signed source/binary indices. Retain the source .dsc,
source/package checksums and applied patch alongside the candidate. The recipe
retains these receipts in `/usr/share/ops-security/libxml2`.

Before publication, execute the owning libxml2 API/recursive/dictionary/character
suites and inspect every runtest failure. Debian's DFSG source omits fixture
corpora: record that limitation, never claim a fully passing fixture suite.
Verify the exact public CVE fixture and valid XML controls against the installed
candidate library, symbol/SONAME compatibility, unchanged Nginx files, static
HTTP and XSLT module behavior. The source backport proves the guard; rejecting a
single malformed XML document does not independently prove the old image safe.
Only the selected paired Agent may update the existing durable static-service
owner. Management must not access Kubernetes directly.
