package main

import (
	"fmt"
	"runtime"
	"time"
	"unsafe"
)

// Win32 DEVMODEW, including the display union and fixed-size trailing fields.
type displayMode struct {
	Device                         [32]uint16
	Spec, Driver, Size, Extra      uint16
	Fields                         uint32
	X, Y                           int32
	Orientation, Fixed             uint32
	Print                          [5]uint16
	Form                           [32]uint16
	DPI                            uint16
	Bits, Width, Height, Flags, Hz uint32
	Tail                           [8]uint32
}

var _ [220]byte = [unsafe.Sizeof(displayMode{})]byte{}

func (m displayMode) key() string { return fmt.Sprintf("%dx%d@%d", m.Width, m.Height, m.Hz) }
func modeAt(i uint32) (displayMode, bool) {
	var m displayMode
	m.Size = uint16(unsafe.Sizeof(m))
	ok, _, _ := user.NewProc("EnumDisplaySettingsW").Call(0, uintptr(i), uintptr(unsafe.Pointer(&m)))
	return m, ok != 0
}
func modes() (displayMode, map[string]displayMode, error) {
	cur, ok := modeAt(^uint32(0))
	if !ok {
		return cur, nil, fmt.Errorf("Cannot read the primary display")
	}
	list := map[string]displayMode{}
	count, _, _ := user.NewProc("GetSystemMetrics").Call(80)
	if count == 1 && cur.Orientation == 0 && cur.Bits == 32 && cur.Flags&2 == 0 && cur.Hz > 1 {
		for i := uint32(0); i < 4096; i++ {
			m, ok := modeAt(i)
			if !ok {
				break
			}
			if m.Orientation == 0 && m.Bits == 32 && m.Flags&2 == 0 && m.Hz > 1 && m.Width >= 1024 && m.Height >= 720 && m.Width >= m.Height {
				list[m.key()] = m
			}
		}
	}
	return cur, list, nil
}
func setMode(m displayMode, flags uintptr) error {
	m.Fields = 0x40000 | 0x80000 | 0x100000 | 0x400000 // bpp, width, height, frequency
	r, _, _ := user.NewProc("ChangeDisplaySettingsW").Call(uintptr(unsafe.Pointer(&m)), flags)
	if int32(r) != 0 {
		return fmt.Errorf("Display mode rejected (%d)", int32(r))
	}
	return nil
}

var mag = systemLibrary("Magnification.dll")

func magCall(name string, m *matrix) error {
	p := mag.NewProc(name)
	if err := p.Find(); err != nil {
		return err
	}
	var ok uintptr
	if m == nil {
		ok, _, _ = p.Call()
	} else {
		ok, _, _ = p.Call(uintptr(unsafe.Pointer(m)))
	}
	if ok == 0 {
		return fmt.Errorf("Windows could not apply the color filter (%s)", name)
	}
	return nil
}
func startGamePreview(o gameOptions) (func() error, error) {
	color, err := o.colors()
	if err != nil {
		return nil, err
	}
	identity, _ := (gameOptions{Saturation: 100, Contrast: 100}).colors()
	cur, list, err := modes()
	if err != nil {
		return nil, err
	}
	target, found := list[o.Mode]
	change := o.Mode != "" && o.Mode != cur.key()
	if change {
		if !found {
			return nil, fmt.Errorf("Unsupported mode. Refresh the display list")
		}
		if err = setMode(target, 2); err != nil {
			return nil, err
		}
	}
	if !change && color == identity {
		return nil, fmt.Errorf("Pick a different mode or color setting")
	}
	var old matrix
	hasColor, hasMode := false, false
	restore := func() error {
		var failure error
		if hasColor {
			var now matrix
			e := magCall("MagGetFullscreenColorEffect", &now)
			if e == nil && now == color {
				e = magCall("MagSetFullscreenColorEffect", &old)
			}
			if e == nil {
				hasColor = false
				magCall("MagUninitialize", nil)
			} else {
				failure = e
			}
		}
		if hasMode {
			now, ok := modeAt(^uint32(0))
			if !ok {
				return fmt.Errorf("Cannot verify current display")
			}
			if now.key() == target.key() {
				if e := setMode(cur, 0); e != nil {
					return e
				}
			}
			hasMode = false
		}
		return failure
	}
	if color != identity {
		if err = magCall("MagInitialize", nil); err != nil {
			return nil, err
		}
		if err = magCall("MagGetFullscreenColorEffect", &old); err != nil || old != identity {
			magCall("MagUninitialize", nil)
			return nil, fmt.Errorf("Color control unavailable or another filter is active")
		}
		if err = magCall("MagSetFullscreenColorEffect", &color); err != nil {
			magCall("MagUninitialize", nil)
			return nil, err
		}
		hasColor = true
	}
	if change {
		if err = setMode(target, 0); err != nil {
			return restore, err
		}
		hasMode = true
	}
	return restore, nil
}

type gameJob struct {
	q    request
	done chan error
}

func gameWorker(jobs <-chan gameJob) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	var s gameSession
	defer s.restore()
	tick := time.NewTicker(250 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case now := <-tick.C:
			if !s.deadline.IsZero() && !now.Before(s.deadline) {
				if s.restore() != nil {
					s.deadline = now.Add(time.Second)
				}
			}
		case job, ok := <-jobs:
			if !ok {
				return
			}
			var err error
			switch job.q.Action {
			case "gameTest":
				if s.revert != nil {
					err = fmt.Errorf("Restore the active preview first")
					break
				}
				s.revert, err = startGamePreview(job.q.Game)
				if s.revert != nil {
					s.deadline = time.Now().Add(15 * time.Second)
				}
				if err != nil {
					if e := s.restore(); e != nil {
						err = e
					}
				}
			case "gameKeep":
				err = s.keep(time.Now())
			case "gameRestore":
				err = s.restore()
			}
			job.done <- err
		}
	}
}
