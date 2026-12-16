# v2.6.4 validation
Portable unit suite and Windows amd64 cross-build passed. No live Windows test; verify both CMD profiles, Alt+F4, manual launcher close and custom script compatibility. The existing process guard detects larp.exe only; console-less scripts requiring interactive input are unsupported.

# v2.6.3 validation
Portable tests including provider labels passed; Windows amd64 cross-build passed. Live GUI and endpoints remain untested.

# v2.6.2 validation
Portable tests including mocked provider fallback and identity isolation passed; Windows amd64 cross-build passed. Live endpoints and Windows runtime not verified. Legacy path mapping retained to preserve existing records and pins.

# Validation and publication blockers
Preparation checks: original source archive inspected; portable unit tests passed using Go 1.23.2 on Linux. Windows x64 cross-build checked separately. No live Windows test or independent audit performed during preparation. Prior user feedback confirmed backup location retention and improved indexing in earlier builds, not full v2.6.1 validation.

Source review found a special-case H:\Larp path in versionFile, an older HTTP User-Agent, optional automatic update approval, and legacy registry-add code whose visible caller requests removal only. These are disclosed rather than silently changed in the existing release. Test fixtures contain example Windows paths. Source review was limited and is not proof of absence of secrets or vulnerabilities. Verify source ownership, icon provenance, licence, and private security contact before publication. The existing release artifacts are preserved unchanged; their historical README includes superseded storage instructions. Use the new repository README for current instructions.

## v2.6.5
Portable suite including profile discovery tests and Windows x64 cross-compilation passed. Windows profile selector and save runtime tests pending.

## v2.6.16 repository preparation
Go 1.23.2 portable suite and Windows amd64 cross-build passed with locally imported Barlow fonts. User confirmed visual consistency across windows; full Windows functional and DPI regression remains pending. PowerShell font import helper was not executed on Windows.
