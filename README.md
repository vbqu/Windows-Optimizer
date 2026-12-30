# Windows Optimizer

A small native Windows utility for tuning desktop effects and power settings. See the exact changes before applying them and roll back a batch later.

**[Download the Windows x64 ZIP](https://github.com/vbqu/Windows-Optimizer/archive/refs/heads/main.zip)** · [Source](main_windows.go) · [MIT](LICENSE) · by [vbqu](https://github.com/vbqu)

> **Preview build** · Cross-compiled for Windows 10 and 11 x64. The transaction tests use a simulated system. The native UI and installer have not yet been verified on Windows. The executable is unsigned.

## Quick start

1. Extract the entire ZIP. Run **WindowsOptimizer.exe** directly or use **Install.cmd** to add it to your Start menu.
2. Check CPU usage, available memory and free space on the Windows drive. The dashboard refreshes every two seconds.
3. Pick individual effects or use **Reduce motion** to deselect five animation options. Checked effects are enabled.
4. Choose **Review & apply**. Read the before and after values. The confirmation defaults to No.
5. Use **Undo last change** to restore the previous batch. Repeat for older batches.

Opening the app leaves settings alone. No account, external runtime, network connection or background service is required.

## Controls

| Area | What you can do |
| --- | --- |
| Desktop | Toggle control animations, menus, drop-downs, list scrolling, tooltips, shadows and full-window dragging |
| Power | Keep the current plan, including custom plans, or request Balanced, High performance or Power saver |
| Processor | Change the active plan's minimum processor state on AC power. Battery policy and maximum state stay untouched |
| Windows Settings | Open Startup apps, Storage, Game Mode, Graphics, Power or Installed apps for manual review |

Switch plans before adjusting the CPU minimum. These actions must be applied separately so that Undo knows which plan owns the change. The percentage is a power policy setting, not a CPU usage target. Higher values can increase heat and power use. Some PCs ignore settings or restrict power plans. No FPS improvement is guaranteed.

Windows Settings shortcuts open the corresponding system pages. Actions taken there are outside this app's undo history. This tool does not delete files, disable security features, change drivers or overclock hardware.

## Recovery

Before a batch starts, the app saves a JSON snapshot in `%LOCALAPPDATA%\Windows Optimizer\Backups`. It checks each write and attempts to revert earlier changes if a write fails. A crash or policy change can interrupt recovery. Reopen the app and review the current settings before using Undo.

Undo stops if a saved power plan or CPU setting conflicts with the current configuration. For CPU changes, reselect the original plan before restoring. Completed backups receive a `.restored` suffix. **Reload settings** discards pending selections without writing anything.

To remove the optional installation, close the app and remove the following items. Undo any changes you want to reverse first. Backups remain separate.

- `%LOCALAPPDATA%\Programs\vbqu\Windows Optimizer`
- `%APPDATA%\Microsoft\Windows\Start Menu\Programs\Windows Optimizer.cmd`

## Build and verify

Run **Build.cmd** from a Windows terminal with Go 1.25.5 or later installed. The project uses only the standard library. The included binary was built with Go 1.25.5. Compare the output of the following command with [SHA256SUMS](SHA256SUMS) to check file integrity.

```powershell
Get-FileHash .\WindowsOptimizer.exe -Algorithm SHA256
```

For a cross-build from Linux or macOS run these commands.

```sh
go test ./...
GOOS=windows GOARCH=amd64 go vet ./...
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -buildvcs=false -trimpath -ldflags="-H windowsgui -s -w" -o WindowsOptimizer.exe .
```

[Transaction logic](settings.go) · [Win32 adapter](system_windows.go) · [Tests](settings_test.go)
