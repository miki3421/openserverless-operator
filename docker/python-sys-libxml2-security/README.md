# Python system-runtime libxml2 overlay

Rebuild the exact ADV `python:sys` image with the already source-qualified
Bookworm libxml2 runtime package. Only `libxml2` changes to
`2.9.14+dfsg-1.3~deb12u6+0ops1`; Python 3.12.16, its compilation marker, proxy,
launcher, pip inventory and existing SQLite correction stay unchanged.

Populate local `libxml2/` from `/out/libxml2/` in the pinned package carrier
`miki3421/ops-advanced-bookworm-security@sha256:65c238b1d8e0463e350c1bb815fcbd830f175f0991247a6b59b9ca226e39c582`.
The recipe checks the package SHA256 independently and builds offline with
`docker build --network none`. Keep packages and operational files outside Git.

Verify the installed library against the package, unchanged SONAME/exports,
valid/malformed XML, SQLite controls, plain and ZIP actions, old compiled
archives, virtualenvs, environment-marker rejection and `pip check`.
The existing narrow guards retain the Bookworm ABI. Retained upstream
fixture-suite limitations remain explicit; rejecting one malformed XML
document does not establish a differential security fix.

The normal Management component update uses its paired Agent and the existing
runtime-catalog watcher. Separate journalled Node.js and Python system probes
check baseline, updated and recovery executions with actual image digests.
No SSH, kubeconfig or direct database connection is needed from Management.
