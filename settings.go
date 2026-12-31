// Windows Optimizer by vbqu. The transaction engine is independent of Win32.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type option struct {
	label    string
	get, set uintptr
}

var effects = []option{
	{"Animate controls inside windows", 0x1042, 0x1043},
	{"Animate menus", 0x1002, 0x1003},
	{"Slide open drop-down lists", 0x1004, 0x1005},
	{"Smooth scrolling in list boxes", 0x1006, 0x1007},
	{"Animate tooltips", 0x1016, 0x1017},
	{"Show menu shadows", 0x1024, 0x1025},
	{"Show window contents while dragging", 0x26, 0x25},
}

const power = 7
const minimum = power + 1

// Preserve keys 7 and 8 for power settings in existing backups.
const extraStart = minimum + 1

var extras = [...]option{
	{"Pointer shadow", 0x101A, 0x101B},
	{"Hide pointer while typing", 0x1020, 0x1021},
	{"Fade selected menu items", 0x1014, 0x1015},
	{"Highlight menus on hover", 0x100E, 0x100F},
	{"Underline keyboard shortcuts", 0x100A, 0x100B},
}

const settingCount = extraStart + len(extras)

func effect(k int) option {
	if k >= extraStart {
		return extras[k-extraStart]
	}
	return effects[k]
}

type guid struct {
	A    uint32
	B, C uint16
	D    [8]byte
}

var plans = []guid{
	{0x381b4222, 0xf694, 0x41f0, [8]byte{0x96, 0x85, 0xff, 0x5b, 0xb2, 0x60, 0xdf, 0x2e}},
	{0x8c5e7fda, 0xe8bf, 0x4a96, [8]byte{0x9a, 0x85, 0xa6, 0xe2, 0x3a, 0x8c, 0x63, 0x5c}},
	{0xa1841308, 0x3541, 0x4fab, [8]byte{0xbc, 0x81, 0xf7, 0x15, 0x56, 0xf2, 0x0b, 0x4a}},
}
var planNames = []string{"Balanced", "High performance", "Power saver"}

type value struct {
	Percent uint32
	On      bool
	Scheme  guid
}
type change struct {
	Key           int
	Before, After value
}
type system interface {
	read(int) (value, error)
	write(int, value) error
}

func (v value) label(k int) string {
	if k == minimum {
		return fmt.Sprintf("%d%%", v.Percent)
	}
	if k == power {
		for i, p := range plans {
			if v.Scheme == p {
				return planNames[i]
			}
		}
		return fmt.Sprintf("Custom (%08X)", v.Scheme.A)
	}
	if v.On {
		return "On"
	}
	return "Off"
}
func title(k int) string {
	if k == power {
		return "Power plan"
	}
	if k == minimum {
		return "CPU minimum on AC, current plan"
	}
	return effect(k).label
}
func describe(changes []change) string {
	var s strings.Builder
	for _, c := range changes {
		fmt.Fprintf(&s, "%s: %s → %s\n", title(c.Key), c.Before.label(c.Key), c.After.label(c.Key))
	}
	return s.String()
}
func validate(cs []change) error {
	seen := map[int]bool{}
	if len(cs) == 0 {
		return fmt.Errorf("No changes selected")
	}
	for _, c := range cs {
		if c.Key < 0 || c.Key >= settingCount || seen[c.Key] || c.Before == c.After {
			return fmt.Errorf("Invalid change list")
		}
		seen[c.Key] = true
		for _, v := range []value{c.Before, c.After} {
			if seen[power] && seen[minimum] {
				return fmt.Errorf("Change the power plan and CPU minimum separately")
			}
			if c.Key == minimum && c.Before.Scheme != c.After.Scheme {
				return fmt.Errorf("CPU plan mismatch")
			}
			if v.Percent > 100 || c.Key != minimum && v.Percent != 0 || (c.Key == power || c.Key == minimum) && (v.Scheme == (guid{}) || v.On) || (c.Key < power || c.Key >= extraStart) && v.Scheme != (guid{}) {
				return fmt.Errorf("Invalid setting value")
			}
		}
	}
	return nil
}
func backup(dir string, cs []change) (string, error) {
	if err := validate(cs); err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return "", err
	}
	data, err := json.MarshalIndent(cs, "", "  ")
	if err != nil {
		return "", err
	}
	tmp, err := os.CreateTemp(dir, "pending-")
	if err != nil {
		return "", err
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.Write(data)
	if err == nil {
		err = tmp.Sync()
	}
	closeErr := tmp.Close()
	if err != nil {
		return "", err
	}
	if closeErr != nil {
		return "", closeErr
	}
	path := filepath.Join(dir, time.Now().UTC().Format("20060102-150405.000000000")+".json")
	return path, os.Rename(tmp.Name(), path)
}
func latest(dir string) (string, []change, error) {
	files, err := filepath.Glob(filepath.Join(dir, "*.json"))
	if err != nil {
		return "", nil, err
	}
	if len(files) == 0 {
		return "", nil, fmt.Errorf("No previous changes to undo")
	}
	path := files[len(files)-1]
	data, err := os.ReadFile(path)
	if err != nil {
		return "", nil, err
	}
	var cs []change
	if err = json.Unmarshal(data, &cs); err != nil {
		return "", nil, err
	}
	return path, cs, validate(cs)
}

// Only reverse our own changes. Preserve later edits made in Settings.
func reverse(sys system, cs []change) ([]change, error) {
	if err := validate(cs); err != nil {
		return nil, err
	}
	var result []change
	for i := len(cs) - 1; i >= 0; i-- {
		c := cs[i]
		v, err := sys.read(c.Key)
		if err != nil {
			return nil, err
		}
		if v == c.Before {
			continue
		}
		if v != c.After {
			return nil, fmt.Errorf("%s changed elsewhere. No settings were overwritten", title(c.Key))
		}
		result = append(result, change{c.Key, v, c.Before})
	}
	return result, nil
}
func apply(sys system, cs []change) error {
	if err := validate(cs); err != nil {
		return err
	}
	for i, c := range cs {
		v, err := sys.read(c.Key)
		if err == nil && v != c.Before {
			err = fmt.Errorf("changed since preview")
		}
		attempted := i
		if err == nil {
			attempted++
			err = sys.write(c.Key, c.After)
			if err == nil {
				v, err = sys.read(c.Key)
				if err == nil && v != c.After {
					err = fmt.Errorf("Windows did not keep this setting")
				}
			}
		}
		if err != nil {
			state := "Earlier changes were reverted."
			for j := attempted - 1; j >= 0; j-- {
				prev := cs[j]
				now, e := sys.read(prev.Key)
				if e == nil && now == prev.Before {
					continue
				}
				if e == nil && now == prev.After {
					e = sys.write(prev.Key, prev.Before)
					if e == nil {
						now, e = sys.read(prev.Key)
					}
				}
				if e != nil || now != prev.Before {
					state = "Rollback incomplete. Review current settings and use Undo."
				}
			}
			return fmt.Errorf("%s: %v. %s", title(c.Key), err, state)
		}
	}
	return nil
}
