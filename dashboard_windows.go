package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

func launchDashboard(setup bool) bool {
	jobs := make(chan gameJob)
	finished := make(chan struct{})
	go func() { gameWorker(jobs); close(finished) }()
	defer func() { close(jobs); <-finished }()
	return serveDashboard(func(q request) (result, error) {
		if q.Action == "init" {
			if setup {
				return result{"setup": true, "path": filepath.Join(os.Getenv("LOCALAPPDATA"), "Programs", "vbqu", "Windows Optimizer")}, nil
			}
			return snapshot(), nil
		}
		if setup {
			if q.Action == "ping" {
				return result{}, nil
			}
			if q.Action != "install" {
				return nil, fmt.Errorf("Setup only")
			}
			self, e := os.Executable()
			if e != nil {
				return nil, e
			}
			local, roaming := os.Getenv("LOCALAPPDATA"), os.Getenv("APPDATA")
			if !filepath.IsAbs(local) || !filepath.IsAbs(roaming) {
				return nil, fmt.Errorf("Missing profile folders")
			}
			dir := filepath.Join(local, "Programs", "vbqu", "Windows Optimizer")
			if setupDialog("Install or replace Windows Optimizer in "+dir+" and add a Start menu entry?", 0x10124) != 6 {
				return nil, fmt.Errorf("Installation canceled")
			}
			return result{}, install(self, dir, filepath.Join(roaming, "Microsoft", "Windows", "Start Menu", "Programs"))
		}
		switch q.Action {
		case "gameModes":
			cur, list, e := modes()
			keys := []string{}
			for key := range list {
				keys = append(keys, key)
			}
			return result{"current": cur.key(), "modes": keys}, e
		case "gameTest", "gameKeep", "gameRestore":
			done := make(chan error, 1)
			jobs <- gameJob{q, done}
			return result{}, <-done
		}
		return dashboardAction(q)
	}, func(url string) bool {
		for _, base := range []string{os.Getenv("ProgramFiles(x86)"), os.Getenv("ProgramFiles")} {
			if !filepath.IsAbs(base) {
				continue
			}
			edge := filepath.Join(base, "Microsoft", "Edge", "Application", "msedge.exe")
			if cmd := exec.Command(edge, "--app="+url); cmd.Start() == nil {
				cmd.Process.Release()
				return true
			}
		}
		n, _, _ := systemLibrary("shell32.dll").NewProc("ShellExecuteW").Call(0, 0, uintptr(unsafe.Pointer(str(url))), 0, 0, 1)
		return n > 32
	})
}
func snapshot() result {
	var flags [power]bool
	var extra [len(extras)]bool
	for i := range current {
		v, e := sys.read(i)
		current[i] = v
		available[i] = e == nil
		if i < power {
			flags[i] = v.On
		} else if i >= extraStart {
			extra[i-extraStart] = v.On
		}
	}
	return result{"extra": extra, "effects": flags, "ok": available, "plan": current[power].label(power), "floor": current[minimum].label(minimum), "cpuName": readCPU()}
}
func gpuStats() result {
	var dir [260]uint16
	n, _, _ := kernel.NewProc("GetSystemDirectoryW").Call(uintptr(unsafe.Pointer(&dir[0])), 260)
	if n == 0 || n >= 260 {
		return nil
	}
	path := filepath.Join(syscall.UTF16ToString(dir[:]), "nvidia-smi.exe")
	if _, e := os.Stat(path); e != nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 1500*time.Millisecond)
	defer cancel()
	cmd := exec.CommandContext(ctx, path, "--query-gpu=name,utilization.gpu,temperature.gpu,memory.used", "--format=csv,noheader,nounits")
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	b, e := cmd.Output()
	if e != nil {
		return nil
	}
	f := strings.Split(strings.Split(string(b), "\n")[0], ", ")
	if len(f) != 4 {
		return nil
	}
	load, e := strconv.Atoi(f[1])
	if e != nil || load < 0 || load > 100 {
		return nil
	}
	return result{"load": load, "name": f[0], "temp": f[2], "memory": strings.TrimSpace(f[3])}
}
func dashboardAction(q request) (result, error) {
	path := filepath.Join(filepath.Dir(folder), "desktop.json")
	switch q.Action {
	case "metrics":
		text := meters()
		return result{"cpu": latestSample.cpu, "ram": latestSample.ram, "text": text}, nil
	case "gpu":
		return result{"gpu": gpuStats()}, nil
	case "hardware":
		return result{"text": hardware()}, nil
	case "startup":
		return result{"text": startup()}, nil
	case "drives":
		return result{"text": disks()}, nil
	case "temp":
		v, e := scanTemp(os.TempDir(), time.Now(), 10000)
		return result{"text": v.String()}, e
	case "open":
		if q.Target >= 0 && q.Target < len(links) {
			open(links[q.Target].uri)
		} else if q.Target == 6 {
			open("ms-settings:privacy-feedback")
		} else if q.Target == 7 {
			open("ms-settings:privacy")
		} else if q.Target == 9 {
			open("ms-settings:gaming-gamedvr")
		} else if q.Target == 10 {
			open("ms-settings:display")
		} else if q.Target == 11 {
			open("ms-settings:display-advanced")
		} else if q.Target == 8 {
			if e := os.MkdirAll(folder, 0700); e != nil {
				return nil, e
			}
			open(folder)
		} else {
			return nil, fmt.Errorf("Unknown shortcut")
		}
		return result{}, nil
	case "save":
		if len(q.Effects) != power {
			return nil, fmt.Errorf("Invalid preset")
		}
		for i := range effects {
			if !available[i] {
				return nil, fmt.Errorf("All seven effects must be available")
			}
		}
		if !dialog("Save this selection and replace any saved desktop preset?", true) {
			return nil, fmt.Errorf("Canceled")
		}
		data, _ := json.Marshal(desktopProfile{1, q.Effects})
		if e := os.MkdirAll(filepath.Dir(path), 0700); e != nil {
			return nil, e
		}
		return result{}, os.WriteFile(path, data, 0600)
	case "load":
		data, e := os.ReadFile(path)
		if e != nil {
			return nil, fmt.Errorf("Save a custom preset first")
		}
		p, e := parseProfile(data)
		return result{"effects": p.Effects}, e
	case "apply":
		cs, e := selected(q, current, available)
		if e != nil {
			return nil, e
		}
		if !dialog("Apply these changes? A local backup will be saved first.\n\n"+describe(cs), true) {
			return nil, fmt.Errorf("Canceled")
		}
		file, e := backup(folder, cs)
		if e != nil {
			return nil, e
		}
		if e = apply(sys, cs); e != nil {
			if left, err := reverse(sys, cs); err == nil && len(left) == 0 {
				os.Remove(file)
			}
			return nil, e
		}
		return snapshot(), nil
	case "undo":
		file, cs, e := latest(folder)
		if e != nil {
			return nil, e
		}
		changes, e := reverse(sys, cs)
		if e != nil {
			return nil, e
		}
		msg := "Restore these settings?\n\n" + describe(changes)
		if len(changes) == 0 {
			msg = "Already restored. Archive this backup?"
		}
		if !dialog(msg, true) {
			return nil, fmt.Errorf("Canceled")
		}
		if len(changes) > 0 {
			if e = apply(sys, changes); e != nil {
				return nil, e
			}
		}
		if e = os.Rename(file, file+".restored"); e != nil {
			return nil, e
		}
		return snapshot(), nil
	}
	return nil, fmt.Errorf("Unknown action")
}
