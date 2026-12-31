package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

var panels [2][]uintptr
var activePage int
var report, toolButton uintptr
var scanResults = make(chan string, 1)
var scanning bool
var reportType int

func visibility(h uintptr, on bool) {
	var v uintptr
	if on {
		v = 5
	}
	user.NewProc("ShowWindow").Call(h, v)
}
func togglePanel() {
	for _, h := range panels[activePage] {
		visibility(h, false)
	}
	activePage = 1 - activePage
	for _, h := range panels[activePage] {
		visibility(h, true)
	}
	if activePage == 1 {
		set(toolButton, "Back to tuning")
	} else {
		set(toolButton, "Toolbox")
	}
}
func initTools() {
	activePage = 1
	label("System toolbox", 26, 108, 390, 30, bold)
	label("Inspect this PC. Select text in the report to copy it.", 26, 140, 780, 25, normal)
	for i, name := range []string{"Hardware", "Startup entries", "Drive space", "Scan temp"} {
		button(name, 26+uintptr(i)*199, 174, 186, 70+uintptr(i))
	}
	report = control("EDIT", "Choose a report above.", 26, 222, 784, 220, 89, 0x310844, normal)
	send.Call(report, 0xd3, 3, 12|(12<<16))
	label("Windows Settings     /     Changes here are outside Undo", 26, 459, 785, 29, bold)
	for i, name := range []string{"Startup apps", "Storage", "Diagnostics", "App permissions"} {
		button(name, 26+uintptr(i)*199, 499, 186, 74+uintptr(i))
	}
	label("Custom desktop preset     /     Seven effects only. Load stages a preview.", 26, 550, 785, 28, normal)
	button("Save selection", 26, 592, 184, 78)
	button("Load preset", 225, 592, 184, 79)
	togglePanel()
}
func readCPU() string {
	var k syscall.Handle
	if syscall.RegOpenKeyEx(syscall.HKEY_LOCAL_MACHINE, str(`HARDWARE\DESCRIPTION\System\CentralProcessor\0`), 0, syscall.KEY_READ, &k) != nil {
		return "Unavailable"
	}
	defer syscall.RegCloseKey(k)
	var data [512]uint16
	size := uint32(len(data) * 2)
	var kind uint32
	if syscall.RegQueryValueEx(k, str("ProcessorNameString"), nil, &kind, (*byte)(unsafe.Pointer(&data[0])), &size) != nil || kind != syscall.REG_SZ {
		return "Unavailable"
	}
	return strings.TrimSpace(syscall.UTF16ToString(data[:]))
}
func hardware() string {
	var mem struct {
		Size, Used uint32
		Bytes      [7]uint64
	}
	mem.Size = uint32(unsafe.Sizeof(mem))
	ram := "Unavailable"
	if ok, _, _ := kernel.NewProc("GlobalMemoryStatusEx").Call(uintptr(unsafe.Pointer(&mem))); ok != 0 {
		ram = fmt.Sprintf("%.1f GiB usable  /  %.1f GiB available", float64(mem.Bytes[0])/(1<<30), float64(mem.Bytes[1])/(1<<30))
	}
	w, _, _ := user.NewProc("GetSystemMetrics").Call(0)
	h, _, _ := user.NewProc("GetSystemMetrics").Call(1)
	ms, _, _ := kernel.NewProc("GetTickCount64").Call()
	return fmt.Sprintf("HARDWARE\r\n\r\nCPU     %s\r\nLogical processors available     %d\r\nMemory     %s\r\nPrimary display (logical pixels)     %d × %d\r\nSystem uptime     %d h %d min", readCPU(), runtime.NumCPU(), ram, w, h, ms/3600000, ms/60000%60)
}
func disks() string {
	list := []string{"FIXED DRIVES   /   Space available to this user", ""}
	bits, _, _ := kernel.NewProc("GetLogicalDrives").Call()
	for i := 0; i < 26; i++ {
		if bits&(1<<i) == 0 {
			continue
		}
		drive := fmt.Sprintf("%c:\\", 'A'+i)
		kind, _, _ := kernel.NewProc("GetDriveTypeW").Call(uintptr(unsafe.Pointer(str(drive))))
		if kind != 3 {
			continue
		}
		var free, total uint64
		ok, _, _ := kernel.NewProc("GetDiskFreeSpaceExW").Call(uintptr(unsafe.Pointer(str(drive))), uintptr(unsafe.Pointer(&free)), uintptr(unsafe.Pointer(&total)), 0)
		if ok == 0 || total == 0 {
			list = append(list, drive+"   Unavailable")
			continue
		}
		list = append(list, fmt.Sprintf("%s     %.1f GiB free of %.1f GiB     (%.1f%% free)", drive, float64(free)/(1<<30), float64(total)/(1<<30), 100*float64(free)/float64(total)))
	}
	if len(list) == 2 {
		return "No fixed drives available."
	}
	return strings.Join(list, "\r\n")
}
func runNames(rootKey syscall.Handle) []string {
	var k syscall.Handle
	if syscall.RegOpenKeyEx(rootKey, str(`Software\Microsoft\Windows\CurrentVersion\Run`), 0, syscall.KEY_QUERY_VALUE, &k) != nil {
		return []string{"  Unavailable or missing"}
	}
	defer syscall.RegCloseKey(k)
	enum := systemLibrary("advapi32.dll").NewProc("RegEnumValueW")
	var names []string
	var buf [16384]uint16
	for i := 0; i < 512; i++ {
		n := uint32(len(buf))
		code, _, _ := enum.Call(uintptr(k), uintptr(i), uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&n)), 0, 0, 0, 0)
		if code == 259 {
			if len(names) == 0 {
				names = append(names, "  No entries")
			}
			return names
		}
		if code != 0 {
			return append(names, "  Could not read all entries")
		}
		names = append(names, "  •  "+strings.Join(strings.Fields(syscall.UTF16ToString(buf[:n])), " "))
	}
	return append(names, "  List capped at 512 entries")
}
func startup() string {
	lines := []string{"STARTUP   /   Run entries only. Disabled items may still appear.", "Use Startup apps to check status or make changes.", "", "Current user"}
	lines = append(lines, runNames(syscall.HKEY_CURRENT_USER)...)
	lines = append(lines, "", "Computer (64-bit view)")
	return strings.Join(append(lines, runNames(syscall.HKEY_LOCAL_MACHINE)...), "\r\n")
}
func preset(save bool) {
	path := filepath.Join(filepath.Dir(folder), "desktop.json")
	if save {
		p := desktopProfile{1, make([]bool, power)}
		for i, h := range controls {
			if !available[i] {
				dialog("Reload settings first. All seven effects must be available.", false)
				return
			}
			v, _, _ := send.Call(h, 0xf0, 0, 0)
			p.Effects[i] = v == 1
		}
		if !dialog("Save the current desktop selection and replace any saved preset? Power settings are excluded.", true) {
			return
		}
		b, _ := json.MarshalIndent(p, "", "  ")
		if e := os.MkdirAll(filepath.Dir(path), 0700); e != nil {
			dialog(e.Error(), false)
			return
		}
		if e := os.WriteFile(path, b, 0600); e != nil {
			dialog(e.Error(), false)
			return
		}
		dialog("Desktop preset saved.", false)
		return
	}
	b, e := os.ReadFile(path)
	if e != nil {
		dialog("Save a desktop preset first.", false)
		return
	}
	p, e := parseProfile(b)
	if e != nil {
		dialog(e.Error(), false)
		return
	}
	if !dialog("Replace the staged desktop effects with the saved preset? Pending power choices will be reset.", true) {
		return
	}
	refresh()
	for i, v := range p.Effects {
		if available[i] {
			tick(i, v)
		}
	}
	togglePanel()
	set(status, "Preset staged for available effects. Review before applying.")
}
func toolAction(id int) {
	switch id {
	case 69:
		togglePanel()
	case 70, 71, 72, 73:
		reportType = id
		switch id {
		case 70:
			set(report, hardware())
		case 71:
			set(report, startup())
		case 72:
			set(report, disks())
		case 73:
			set(report, "Scanning temporary files…")
			if scanning {
				return
			}
			scanning = true
			go func(hwnd uintptr) {
				s, err := scanTemp(os.TempDir(), time.Now(), 10000)
				text := s.String()
				if err != nil {
					text = "Unable to read the temporary directory."
				}
				scanResults <- text
				user.NewProc("PostMessageW").Call(hwnd, 0x8001, 0, 0)
			}(root)
		}
	case 74, 75, 76, 77:
		open([]string{"ms-settings:startupapps", "ms-settings:storagesense", "ms-settings:privacy-feedback", "ms-settings:privacy"}[id-74])
	case 78, 79:
		preset(id == 78)
	}
}
