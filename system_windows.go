package main

import (
	"fmt"
	"syscall"
	"unsafe"
)

var user = syscall.NewLazyDLL("user32.dll")
var kernel = syscall.NewLazyDLL("kernel32.dll")
var spi = user.NewProc("SystemParametersInfoW")

func systemLibrary(name string) *syscall.LazyDLL {
	var dir [260]uint16
	n, _, _ := kernel.NewProc("GetSystemDirectoryW").Call(uintptr(unsafe.Pointer(&dir[0])), 260)
	if n == 0 || n >= 260 {
		panic("No system directory")
	}
	return syscall.NewLazyDLL(syscall.UTF16ToString(dir[:]) + "\\" + name)
}

var powr = systemLibrary("powrprof.dll")
var processor = guid{0x54533251, 0x82be, 0x4824, [8]byte{0x96, 0xc1, 0x47, 0xb6, 0x0b, 0x74, 0x0d, 0x00}}
var floor = guid{0x893dee8e, 0x2bef, 0x41e0, [8]byte{0x89, 0xc6, 0xb5, 0x5d, 0x09, 0x29, 0x96, 0x4c}}

type windows struct{}

func (windows) read(k int) (value, error) {
	if k == power {
		var p *guid
		code, _, _ := powr.NewProc("PowerGetActiveScheme").Call(0, uintptr(unsafe.Pointer(&p)))
		if code != 0 || p == nil {
			return value{}, fmt.Errorf("Cannot read power plan (code %d)", code)
		}
		v := value{Scheme: *p}
		kernel.NewProc("LocalFree").Call(uintptr(unsafe.Pointer(p)))
		return v, nil
	}
	if k == minimum {
		v, e := sys.read(power)
		if e != nil {
			return value{}, e
		}
		code, _, _ := powr.NewProc("PowerReadACValueIndex").Call(0, uintptr(unsafe.Pointer(&v.Scheme)), uintptr(unsafe.Pointer(&processor)), uintptr(unsafe.Pointer(&floor)), uintptr(unsafe.Pointer(&v.Percent)))
		if code != 0 || v.Percent > 100 {
			return value{}, fmt.Errorf("CPU setting unavailable (code %d)", code)
		}
		return v, nil
	}
	var b int32
	ok, _, err := spi.Call(effects[k].get, 0, uintptr(unsafe.Pointer(&b)), 0)
	if ok == 0 {
		return value{}, err
	}
	return value{On: b != 0}, nil
}
func (windows) write(k int, v value) error {
	if k == power {
		code, _, _ := powr.NewProc("PowerSetActiveScheme").Call(0, uintptr(unsafe.Pointer(&v.Scheme)))
		if code != 0 {
			return fmt.Errorf("Power plan unavailable or restricted (code %d)", code)
		}
		return nil
	}
	if k == minimum {
		plan, e := sys.read(power)
		if e != nil || plan.Scheme != v.Scheme {
			return fmt.Errorf("Active power plan changed")
		}
		code, _, _ := powr.NewProc("PowerWriteACValueIndex").Call(0, uintptr(unsafe.Pointer(&v.Scheme)), uintptr(unsafe.Pointer(&processor)), uintptr(unsafe.Pointer(&floor)), uintptr(v.Percent))
		if code != 0 {
			return fmt.Errorf("CPU setting restricted (code %d)", code)
		}
		return sys.write(power, plan)
	}
	var ui, pv uintptr
	if v.On {
		pv = 1
	}
	if effects[k].set == 0x25 {
		ui, pv = pv, 0
	}
	ok, _, err := spi.Call(effects[k].set, ui, pv, 3)
	if ok == 0 {
		return err
	}
	return nil
}

var lastTotal, lastIdle uint64

var latestSample reading

func meters() string {
	latestSample = reading{-1, -1}
	cpu, ram, disk := "Sampling...", "Unavailable", "Unavailable"
	var idle, k, u uint64
	ok, _, _ := kernel.NewProc("GetSystemTimes").Call(uintptr(unsafe.Pointer(&idle)), uintptr(unsafe.Pointer(&k)), uintptr(unsafe.Pointer(&u)))
	if ok != 0 {
		total := k + u
		if lastTotal != 0 && total > lastTotal && idle >= lastIdle && idle-lastIdle <= total-lastTotal {
			latestSample.cpu = 100 * (1 - float64(idle-lastIdle)/float64(total-lastTotal))
			cpu = fmt.Sprintf("%.0f%% busy", 100*(1-float64(idle-lastIdle)/float64(total-lastTotal)))
		}
		lastIdle, lastTotal = idle, total
	}
	var m struct {
		Size, Used uint32
		Bytes      [7]uint64
	}
	m.Size = uint32(unsafe.Sizeof(m))
	ok, _, _ = kernel.NewProc("GlobalMemoryStatusEx").Call(uintptr(unsafe.Pointer(&m)))
	if ok != 0 {
		latestSample.ram = float64(m.Used)
		ram = fmt.Sprintf("%d%% used  ·  %.1f GiB free", m.Used, float64(m.Bytes[1])/(1<<30))
	}
	var free, total uint64
	var dir [260]uint16
	n, _, _ := kernel.NewProc("GetWindowsDirectoryW").Call(uintptr(unsafe.Pointer(&dir[0])), 260)
	if n > 0 && n < 260 {
		ok, _, _ = kernel.NewProc("GetDiskFreeSpaceExW").Call(uintptr(unsafe.Pointer(&dir[0])), uintptr(unsafe.Pointer(&free)), uintptr(unsafe.Pointer(&total)), 0)
		if ok != 0 {
			disk = fmt.Sprintf("%.1f GiB free", float64(free)/(1<<30))
		}
	}
	return "CPU   " + cpu + "        /        RAM   " + ram + "        /        Windows drive   " + disk
}
