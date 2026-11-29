from pathlib import Path
p=Path('debian/changelog')
p.write_text("""libxml2 (2.12.7+dfsg+really2.9.14-2.1+deb13u3+0ops1) trixie; urgency=high

  * Backport halt-state guards for CVE-2026-6653, retaining the Trixie ABI.

 -- OpenServerless ADV build <noreply@invalid.example>  Sun, 29 Nov 2026 00:00:00 +0000

"""+p.read_text())
