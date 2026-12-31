// Windows entry point and classic Win32 interface.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"unsafe"
)

type windowClass struct {
	Style                         uint32
	Procedure                     uintptr
	ClassExtra, WindowExtra       int32
	Instance, Icon, Cursor, Brush uintptr
	Menu, Name                    *uint16
}
type message struct {
	Window  uintptr
	ID      uint32
	W, L    uintptr
	Time    uint32
	X, Y    int32
	Private uint32
}

var (
	instance, root, heading, normal, bold, brush, metrics, active, combo, status uintptr
	controls                                                                     [power]uintptr
	current                                                                      [settingCount]value
	available                                                                    [settingCount]bool
	sys                                                                          windows
	folder                                                                       string
	busy                                                                         bool
	send                                                                         = user.NewProc("SendMessageW")
	create                                                                       = user.NewProc("CreateWindowExW")
	gdi                                                                          = syscall.NewLazyDLL("gdi32.dll")
	links                                                                        = []struct{ name, uri string }{
		{"Startup apps", "ms-settings:startupapps"}, {"Storage && cleanup", "ms-settings:storagesense"},
		{"Game Mode", "ms-settings:gaming-gamemode"}, {"Graphics preferences", "ms-settings:display-advancedgraphics"},
		{"Power && sleep", "ms-settings:powersleep"}, {"Installed apps", "ms-settings:appsfeatures"},
	}
)

func str(s string) *uint16 { p, _ := syscall.UTF16PtrFromString(s); return p }
func font(height, weight uintptr) uintptr {
	h, _, _ := gdi.NewProc("CreateFontW").Call(height, 0, 0, 0, weight, 0, 0, 0, 1, 0, 0, 5, 0, uintptr(unsafe.Pointer(str("Segoe UI"))))
	return h
}
func control(class, text string, x, y, w, h, id, style, f uintptr) uintptr {
	handle, _, err := create.Call(0, uintptr(unsafe.Pointer(str(class))), uintptr(unsafe.Pointer(str(text))), 0x50000000|style, x, y, w, h, root, id, instance, 0)
	if handle == 0 {
		panic(err)
	}
	if y >= 108 {
		panels[activePage] = append(panels[activePage], handle)
	}
	send.Call(handle, 0x30, f, 1)
	return handle
}
func label(text string, x, y, w, h, f uintptr) uintptr {
	return control("STATIC", text, x, y, w, h, 0, 0x80, f)
}
func button(text string, x, y, w, id uintptr) {
	control("BUTTON", text, x, y, w, 34, id, 0x10000, normal)
}
func set(h uintptr, s string) {
	user.NewProc("SetWindowTextW").Call(h, uintptr(unsafe.Pointer(str(s))))
}
func dialog(text string, ask bool) bool {
	flags := uintptr(0x40)
	if ask {
		flags = 0x10124
	}
	r, _, _ := user.NewProc("MessageBoxW").Call(root, uintptr(unsafe.Pointer(str(text))), uintptr(unsafe.Pointer(str("Windows Optimizer"))), flags)
	return r == 6
}
func enabled(h uintptr, v bool) {
	var b uintptr
	if v {
		b = 1
	}
	user.NewProc("EnableWindow").Call(h, b)
}
func tick(i int, v bool) {
	var b uintptr
	if v {
		b = 1
	}
	send.Call(controls[i], 0xf1, b, 0)
}

var cpuBox uintptr
var levels = []uint32{5, 10, 25, 50, 75, 100}

func refresh() {
	missing := 0
	for i := 0; i <= minimum; i++ {
		v, e := sys.read(i)
		current[i] = v
		available[i] = e == nil
		if e != nil {
			missing++
		}
		if i == minimum {
			enabled(cpuBox, e == nil)
			send.Call(cpuBox, 0x14b, 0, 0)
			name := "CPU minimum (AC) unavailable"
			if e == nil {
				name = "Keep CPU minimum on AC (" + v.label(i) + ")"
			}
			send.Call(cpuBox, 0x143, 0, uintptr(unsafe.Pointer(str(name))))
			for _, n := range levels {
				send.Call(cpuBox, 0x143, 0, uintptr(unsafe.Pointer(str(fmt.Sprintf("CPU minimum on AC   /   %d%%", n)))))
			}
			send.Call(cpuBox, 0x14e, 0, 0)
		} else if i == power {
			enabled(combo, e == nil)
			text := "Unavailable"
			if e == nil {
				text = v.label(i)
			}
			set(active, "Current plan   /   "+text)
			send.Call(combo, 0x14e, 0, 0)
		} else {
			enabled(controls[i], e == nil)
			tick(i, v.On)
		}
	}
	if missing > 0 {
		set(status, fmt.Sprintf("%d unavailable settings are disabled.", missing))
	} else {
		set(status, "Loaded current settings. Only reviewed changes will be applied.")
	}
}

var measurements comparison
var summary, capture uintptr

func layout() {
	heading = font(33, 700)
	bold = font(21, 650)
	normal = font(18, 400)
	label("Windows Optimizer", 24, 14, 370, 44, heading)
	label("3.0   /   vbqu", 705, 26, 120, 25, normal)
	button("GPU snapshot", 385, 16, 148, 36)
	toolButton = control("BUTTON", "Toolbox", 542, 16, 148, 34, 69, 0x10000, normal)
	metrics = label(meters(), 26, 64, 808, 30, normal)
	label("01    Desktop effects", 26, 108, 360, 29, bold)
	label("Checked effects are enabled.", 26, 140, 365, 25, normal)
	for i, o := range effects {
		controls[i] = control("BUTTON", o.label, 26, 174+uintptr(i)*32, 376, 28, uintptr(100+i), 0x10003, normal)
	}
	button("Reduce motion", 26, 410, 171, 10)
	button("Reload settings", 211, 410, 177, 11)
	label("02    Power plan", 436, 108, 390, 30, bold)
	active = label("", 436, 140, 381, 26, normal)
	combo = control("COMBOBOX", "", 436, 171, 376, 170, 60, 0x210003, normal)
	for _, s := range append([]string{"Keep current plan"}, planNames...) {
		send.Call(combo, 0x143, 0, uintptr(unsafe.Pointer(str(s))))
	}
	cpuBox = control("COMBOBOX", "", 436, 207, 376, 230, 61, 0x210003, normal)
	label("Higher settings can increase heat and power use.", 436, 244, 400, 25, normal)
	label("03    Open Windows Settings", 436, 272, 385, 29, bold)
	label("Changes made there are outside Undo.", 436, 303, 397, 25, normal)
	for i, l := range links {
		button(l.name, 436+uintptr(i%2)*194, 332+uintptr(i/2)*40, 184, uintptr(20+i))
	}
	button("Gaming", 26, 468, 120, 31)
	button("Performance", 155, 468, 145, 32)
	button("Battery saver", 309, 468, 145, 33)
	capture = control("BUTTON", "Baseline", 475, 468, 139, 34, 34, 0x10000, normal)
	button("Reset readings", 624, 468, 190, 35)
	summary = label("Compare CPU and RAM using the same workload before and after a change.", 26, 514, 805, 28, normal)
	status = label("", 26, 550, 800, 33, normal)
	button("Undo last change", 26, 593, 181, 12)
	button("Backup folder", 220, 593, 148, 13)
	button("Optimize", 619, 593, 195, 14)
	refresh()
	initTools()
}
func review() {
	var cs []change
	idx, _, _ := send.Call(combo, 0x147, 0, 0)
	if available[power] && idx > 0 && idx <= uintptr(len(plans)) {
		v := value{Scheme: plans[idx-1]}
		if v != current[power] {
			cs = append(cs, change{power, current[power], v})
		}
	}
	ci, _, _ := send.Call(cpuBox, 0x147, 0, 0)
	if available[minimum] && ci > 0 && ci <= uintptr(len(levels)) {
		v := current[minimum]
		v.Percent = levels[ci-1]
		if v != current[minimum] {
			if len(cs) > 0 {
				dialog("Switch plans first, then set the CPU minimum for the new plan.", false)
				return
			}
			cs = append(cs, change{minimum, current[minimum], v})
		}
	}
	for i, h := range controls {
		x, _, _ := send.Call(h, 0xf0, 0, 0)
		v := value{On: x == 1}
		if available[i] && v != current[i] {
			cs = append(cs, change{i, current[i], v})
		}
	}
	if len(cs) == 0 {
		dialog("No changes selected.", false)
		return
	}
	if !dialog("Apply these changes? A local backup will be saved first.\n\n"+describe(cs), true) {
		return
	}
	path, err := backup(folder, cs)
	if err != nil {
		dialog("Could not save backup. Nothing changed.\n"+err.Error(), false)
		return
	}
	err = apply(sys, cs)
	refresh()
	if err != nil {
		if remaining, e := reverse(sys, cs); e == nil && len(remaining) == 0 {
			os.Remove(path)
		}
		dialog(err.Error(), false)
		return
	}
	set(status, fmt.Sprintf("Verified %d changes. Undo is available. Some apps need to reopen.", len(cs)))
}
func undo() {
	path, cs, err := latest(folder)
	if err != nil {
		dialog(err.Error(), false)
		return
	}
	changes, err := reverse(sys, cs)
	if err != nil {
		dialog(err.Error(), false)
		return
	}
	if len(changes) > 0 {
		if !dialog("Restore these settings? Unapplied selections will reset.\n\n"+describe(changes), true) {
			return
		}
		if err = apply(sys, changes); err != nil {
			refresh()
			dialog(err.Error(), false)
			return
		}
	} else if !dialog("These settings are already restored. Retire this backup?", true) {
		return
	}
	refresh()
	if err = os.Rename(path, path+".restored"); err != nil {
		dialog(err.Error(), false)
		return
	}
	set(status, "Restored. The backup has been archived.")
}
func open(target string) {
	code, _, _ := systemLibrary("shell32.dll").NewProc("ShellExecuteW").Call(root, 0, uintptr(unsafe.Pointer(str(target))), 0, 0, 1)
	if code <= 32 {
		dialog("Windows could not open this location.", false)
	}
}
func command(id int) {
	if busy {
		return
	}
	busy = true
	defer func() { busy = false }()
	if id >= 69 && id <= 79 {
		toolAction(id)
		return
	}
	switch id {
	case 36:
		if !measurements.running {
			showGPU()
		}
	case 31, 32, 33:
		if measurements.running {
			return
		}
		refresh()
		for i := 0; i < 5; i++ {
			if available[i] {
				tick(i, false)
			}
		}
		if id != 31 && available[power] {
			send.Call(combo, 0x14e, uintptr(id-30), 0)
		}
		if id == 32 && available[5] {
			tick(5, false)
		}
		set(status, "Profile staged. Check the power plan and selected effects before applying.")
	case 34:
		if measurements.running {
			return
		}
		measurements.start()
		meters()
		enabled(capture, false)
		set(summary, "Sampling for about ten seconds. Repeat the same workload in both runs.")
	case 35:
		measurements = comparison{}
		enabled(capture, true)
		set(capture, "Baseline")
		set(summary, "Readings cleared.")
	case 10:
		for i := 0; i < 5; i++ {
			if available[i] {
				tick(i, false)
			}
		}
		set(status, "Motion effects deselected. Click Optimize to apply. Power choice unchanged.")
	case 11:
		refresh()
	case 12:
		if !measurements.running {
			undo()
		}
	case 13:
		if err := os.MkdirAll(folder, 0700); err != nil {
			dialog(err.Error(), false)
		} else {
			open(folder)
		}
	case 14:
		if !measurements.running {
			review()
		}
	default:
		if id >= 20 && id < 20+len(links) {
			open(links[id-20].uri)
		}
	}
}
func proc(hwnd uintptr, msg uint32, w, l uintptr) uintptr {
	switch msg {
	case 0x8001:
		select {
		case text := <-scanResults:
			scanning = false
			if reportType == 73 {
				set(report, text)
			}
		default:
		}
		return 0
	case 0x111:
		if w>>16 == 0 {
			command(int(w & 0xffff))
		}
		return 0
	case 0x113:
		if metrics != 0 {
			set(metrics, meters())
			if measurements.running {
				set(summary, measurements.record(latestSample))
				if !measurements.running {
					enabled(capture, true)
					if measurements.baseline != nil {
						set(capture, "Compare")
					}
				}
			}
		}
		return 0
	case 0x138:
		gdi.NewProc("SetBkColor").Call(w, 0x261d15)
		color := uintptr(0xfaf8f5)
		if l == metrics || l == status || l == summary {
			color = 0xc9f395
		}
		gdi.NewProc("SetTextColor").Call(w, color)
		return brush
	case 0x10:
		if !busy {
			user.NewProc("DestroyWindow").Call(hwnd)
		}
		return 0
	case 2:
		user.NewProc("PostQuitMessage").Call(0)
		return 0
	}
	result, _, _ := user.NewProc("DefWindowProcW").Call(hwnd, uintptr(msg), w, l)
	return result
}
func main() {
	runtime.LockOSThread()
	defer func() {
		if e := recover(); e != nil {
			dialog(fmt.Sprint(e), false)
		}
	}()
	base, err := os.UserCacheDir()
	if err != nil {
		panic(err)
	}
	folder = filepath.Join(base, "Windows Optimizer", "Backups")
	instance, _, _ = kernel.NewProc("GetModuleHandleW").Call(0)
	mutex, _, e := kernel.NewProc("CreateMutexW").Call(0, 0, uintptr(unsafe.Pointer(str("Local\\vbqu.WindowsOptimizer.GUI"))))
	if mutex == 0 || e == syscall.Errno(183) {
		dialog("Cannot start another instance.", false)
		return
	}
	defer kernel.NewProc("CloseHandle").Call(mutex)
	if (len(os.Args) < 2 || os.Args[1] != "--classic") && launchDashboard(false) {
		return
	}
	brush, _, _ = gdi.NewProc("CreateSolidBrush").Call(0x261d15)
	cursor, _, _ := user.NewProc("LoadCursorW").Call(0, 32512)
	icon, _, _ := user.NewProc("LoadIconW").Call(0, 32512)
	cls := windowClass{Procedure: syscall.NewCallback(proc), Instance: instance, Cursor: cursor, Icon: icon, Brush: brush, Name: str("vbquOptimizer")}
	ok, _, er := user.NewProc("RegisterClassW").Call(uintptr(unsafe.Pointer(&cls)))
	if ok == 0 {
		panic(er)
	}
	root, _, er = create.Call(0, uintptr(unsafe.Pointer(cls.Name)), uintptr(unsafe.Pointer(str("Windows Optimizer"))), 0x02ca0000, 0x80000000, 0, 862, 690, 0, 0, instance, 0)
	if root == 0 {
		panic(er)
	}
	// Request rounded corners, dark title bar and Mica where supported.
	dwm := systemLibrary("dwmapi.dll").NewProc("DwmSetWindowAttribute")
	if dwm.Find() == nil {
		for id, v := range map[uintptr]uint32{20: 1, 33: 2, 38: 2} {
			dwm.Call(root, id, uintptr(unsafe.Pointer(&v)), 4)
		}
	}
	layout()
	user.NewProc("ShowWindow").Call(root, 1)
	user.NewProc("SetTimer").Call(root, 1, 2000, 0)
	var m message
	for {
		r, _, _ := user.NewProc("GetMessageW").Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		handled, _, _ := user.NewProc("IsDialogMessageW").Call(root, uintptr(unsafe.Pointer(&m)))
		if handled == 0 {
			user.NewProc("TranslateMessage").Call(uintptr(unsafe.Pointer(&m)))
			user.NewProc("DispatchMessageW").Call(uintptr(unsafe.Pointer(&m)))
		}
	}
}
