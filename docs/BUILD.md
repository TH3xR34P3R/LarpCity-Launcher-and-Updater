# Build and test
Source files are intentionally kept together at repository root: this is a single Go main package with Windows-specific code and a linked icon resource. No external Go modules are required. Go 1.23.2 was used for the preparation check. From the repository root in PowerShell:

```powershell
$env:GO111MODULE='off'
$env:GOOS='windows'
$env:GOARCH='amd64'
$env:CGO_ENABLED='0'
go build -trimpath -ldflags '-H windowsgui -s -w' -o LarpcityLauncherUpdater-v2.6.1.exe .
```

Run `go test` with GO111MODULE=off on Windows, or use `bash scripts/test-portable.sh` on Linux. The portable tests exercise selected platform-independent files, not the Windows GUI. The build command is repeatable but byte-identical reproduction of the earlier release has not been established. The existing icon.syso is a compiled resource retained from the original archive; its generation procedure is not supplied.
