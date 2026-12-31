// Windows Optimizer by vbqu. The setup executable installs the same portable binary.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"
)

func setupDialog(text string, kind uintptr) uintptr {
	title, _ := syscall.UTF16PtrFromString("Windows Optimizer Setup · vbqu")
	body, _ := syscall.UTF16PtrFromString(text)
	result, _, _ := syscall.NewLazyDLL("user32.dll").NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(body)), uintptr(unsafe.Pointer(title)), kind)
	return result
}
func init() {
	if err := approveLaunch(); err != nil {
		if err != syscall.Errno(1223) {
			setupDialog(err.Error(), 16)
		}
		os.Exit(1)
	}
	self, err := os.Executable()
	if err != nil || !strings.EqualFold(filepath.Base(self), "Setup.exe") {
		return
	}
	if launchDashboard(true) {
		os.Exit(0)
	}
	local, roaming := os.Getenv("LOCALAPPDATA"), os.Getenv("APPDATA")
	if !filepath.IsAbs(local) || !filepath.IsAbs(roaming) {
		setupDialog("Cannot locate your Windows profile.", 16)
		os.Exit(1)
	}
	dir := filepath.Join(local, "Programs", "vbqu", "Windows Optimizer")
	start := filepath.Join(roaming, "Microsoft", "Windows", "Start Menu", "Programs")
	if setupDialog("Install Windows Optimizer for your Windows account?\n\n"+dir+"\n\nThis adds a Start menu entry and replaces a previous Windows Optimizer installation. Close Windows Optimizer before continuing.", 0x124) != 6 {
		os.Exit(0)
	}
	if err := install(self, dir, start); err != nil {
		setupDialog(fmt.Sprintf("Setup could not finish. Close Windows Optimizer and retry.\n\n%v", err), 16)
		os.Exit(1)
	}
	setupDialog("Installed. Open Windows Optimizer from the Start menu.", 64)
	os.Exit(0)
}
