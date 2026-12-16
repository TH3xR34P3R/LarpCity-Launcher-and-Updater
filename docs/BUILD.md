# Build and test on Windows x64

The repository contains a single Go main package, the Windows icon resource and five Barlow font files. The release build used Go 1.27.5 on Windows amd64. No external Go modules are required. Run these commands in PowerShell at the repository root.

```powershell
$env:GO111MODULE = 'off'
$env:GOOS = 'windows'
$env:GOARCH = 'amd64'
$env:CGO_ENABLED = '0'
go test .
if ($LASTEXITCODE -ne 0) { throw 'Tests failed' }
go build -trimpath -ldflags '-H windowsgui -s -w' -o LarpcityLauncherUpdater-v2.6.20.exe .
```

Build the package directory so Go links `icon.syso`. The original icon generation procedure is unavailable. Older checkouts without fonts can import them with `./scripts/import-fonts.ps1 -Archive "C:\path\to\Barlow,Barlow_Condensed.zip"`.

## Optional tests

- On Windows, set `$env:LARP_TEST_LIVE_MIRROR = '1'` and run `go test -count=1 -run TestLiveMirror -v .` to simulate a GitHub outage, download a real mirror update into memory and check its checksum and executable path. Remove the variable afterward with `Remove-Item Env:LARP_TEST_LIVE_MIRROR`.
- On Linux, run `bash scripts/test-portable.sh` for platform-independent tests. Windows interface testing is separate.

See [validation](VALIDATION.md) and [publishing](PUBLISH.md).
