# Windows Optimizer 3.0

**Windows startup approval** · Both setup and the installed app request UAC approval. Canceling stops startup. A short-lived elevated process verifies approval and exits. The application keeps the permissions of the process that launched it. Windows may request administrator credentials or skip the prompt if already elevated, depending on policy.

Review desktop effects and power changes, watch utilization and restore earlier settings on Windows 10 and 11 x64.

**[Download the Windows x64 ZIP](https://github.com/vbqu/Windows-Optimizer/archive/refs/heads/main.zip)** · [Source](main_windows.go) · [MIT](LICENSE) · by [vbqu](https://github.com/vbqu)

> **Preview build** · Cross-compiled for Windows 10 and 11 x64. The transaction tests use a simulated system. The native UI and installer have not yet been verified on Windows. The executable is unsigned.

![Windows Optimizer dashboard with simulated readings](dashboard.png)

## Try the dashboard

Extract the ZIP and open **dashboard.html** directly for an offline demo with sample hardware and simulated graphs. The demo can store a preview preset in your browser. It cannot change Windows settings.

For live data, run **WindowsOptimizer.exe**. It starts a temporary local interface on a random loopback port and opens an Edge app window or your default browser. The app embeds its HTML and needs no internet connection. Click **Exit** to stop it. Closing the window without Exit can leave the process running for up to 90 seconds after the last request. To use the original Win32 interface, run `WindowsOptimizer.exe --classic`.

**Setup.exe** opens a matching installation screen and asks for Windows confirmation before writing the application and Start menu launcher. Keep the filename unchanged.

## Gaming

![Gaming tab with a simulated 1280 × 960 display and Vivid color profile](gaming.png)

### Try a resolution or color filter

1. Open **Gaming** and filter by aspect ratio. Pick a resolution and refresh rate reported by Windows, or keep the current mode. Mode changes require one landscape display in a standard 32-bit mode. The game can override your desktop resolution.
2. Choose **Neutral**, **Vivid**, **Shadows** or **Crisp**, or adjust saturation, contrast and brightness. The swatches approximate the result. The filter uses the Windows Magnification API across the desktop. Try a borderless window if exclusive fullscreen bypasses it. HDR and existing accessibility filters can affect availability or results.
3. Click **Test for 15s**. Choose **Keep** to continue for this session. **Revert**, Escape or a timeout requests restoration. The Windows process runs the timeout independently of the page. **Restore** ends a kept session. Use **Exit** before closing the app. A crash or driver failure can prevent restoration. Use Windows Display settings or sign out if needed.

For stretched 4:3, choose a supported mode and match it in the game's fullscreen settings. Set scaling in the GPU driver. On NVIDIA, use **Adjust desktop size and position → Full-screen**. On AMD, enable **GPU Scaling → Full panel**. The app does not force unsupported modes or change driver settings.

### Export FPS settings

- **Minecraft Java** — Close the game and load its existing options.txt. Choose a cap, VSync, render distance and particles. Export a copy, back up your original, and replace it manually in the correct instance folder. Only existing keys are changed. Some game versions and mods use other formats or round frame limits.
- **Counter-Strike 2** — Export vbqu.cfg with a frame cap and optional fullscreen gamma. Save it under game/csgo/cfg and run `exec vbqu` in the developer console at the main menu. Record your previous settings first.

Exports stay local and do not install themselves. **Optimize** and **Recovery** cover the original desktop and power settings. Gaming uses its own temporary test and file exports. A frame limit is a ceiling, and no FPS gain is guaranteed.

## Toolbox

Open **Toolbox** to switch views without losing staged changes. Select **Overview** to return.

| Report | What it shows |
| --- | --- |
| Hardware | Processor model, logical processors, usable and available RAM, primary display size in logical pixels and uptime |
| Startup entries | Names in the current user and 64-bit machine Run keys, including potentially disabled entries. This is a partial inventory. Use Startup apps to check status. |
| Drive space | Free and total space on fixed drive letters |
| Scan temp | Logical size and count of regular files in the top level of the current user's temporary directory, including a separate total for files modified over seven days ago. The scan stops at 10,000 entries. |

The reports are local and read-only. Select text and use Ctrl+C to copy. **Storage**, **Startup apps**, **Diagnostics** and **App permissions** open Windows Settings for manual review. File age alone does not establish that a file is safe to remove.

**Save selection** remembers the seven desktop effect states in `%LOCALAPPDATA%\Windows Optimizer\desktop.json`. **Load preset** reloads current settings, clears pending power choices and stages the saved effects. Review the changes before applying. Power plans and CPU minimums are excluded from the preset.

## Pick a starting point

- **Gaming** stages five animation changes while leaving your current power plan alone.
- **Performance** also requests High performance and disables menu shadows.
- **Battery saver** requests the Power saver plan and reduces animations.

Clicking **Stage profile** reloads the system state and replaces any pending selections. You can adjust individual options before confirming. Power plans must exist on your machine.

Choose **Custom** to edit individual switches. Save or load your own preset in **Desktop effects**.

## Quick start

1. Extract the entire ZIP. Run **WindowsOptimizer.exe** directly or run **Setup.exe** (keep that filename) or use **Install.cmd** to add it to your Start menu.
2. Check CPU usage, available memory and free space on the Windows drive. The dashboard refreshes every two seconds.
3. On **Overview**, check each change you want. Add a power setting in **Power** if needed. **Clear selection** discards all pending edits. In **Desktop effects**, switches show the desired on/off state.
4. Click **Optimize** once to review the selected batch in Windows. Read the before and after values. The confirmation defaults to No.
5. Use **Recovery → Undo last change** to restore the previous batch. Repeat for older batches.

Opening the app leaves settings alone. The dashboard requires a modern browser. The classic interface works without one.

## Measure instead of guessing

Open **Compare** and click **Capture baseline** and keep your workload steady for five readings, about ten seconds. Apply a change, repeat the workload and click **Compare**. Both CPU and RAM show average utilization. This measures system load, not FPS or game performance. Background activity can affect results. **Reset readings** clears the in-memory baseline.

**Enable GPU monitoring** polls the first NVIDIA GPU using NVIDIA SMI in the Windows system directory. It shows utilization, temperature and memory in use when supported. Monitoring starts off. Unsupported counters stay unavailable. The classic interface also offers a one-time **GPU snapshot**.

## Controls

| Area | What you can do |
| --- | --- |
| Desktop | Toggle control animations, menus, drop-downs, list scrolling, tooltips, shadows and full-window dragging |
| Overview extras | Pointer shadow, hiding the pointer while typing, fading selected items, menu hover highlights and keyboard shortcut underlines. These five choices support Undo and stay outside desktop presets. |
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

## Roadmap

The next priorities are Windows hardware validation, keyboard navigation checks, and broader GPU support. [Report an issue](https://github.com/vbqu/Windows-Optimizer/issues/new) with your Windows version, selected profile and expected result. Please omit machine identifiers and private paths.

## Build and verify

Run **Build.cmd** from a Windows terminal with Go 1.25.5 or later installed. The project uses only the standard library. The two binaries use identical code. Setup mode is selected by filename. The included binary was built with Go 1.27.5. Compare the output of the following command with [SHA256SUMS](SHA256SUMS) to check file integrity.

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


## UI checks

Install Python Playwright and its Chromium browser, then run `python ui_test.py` from the repository root. Set `BRIDGE_TEST=1` to exercise the loopback dashboard and setup against an in-memory Go adapter. Set `SCREENSHOT=1` to regenerate the demo screenshot. Windows system calls and actual installations still require a Windows test machine.
