package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

// Read only when requested. Never search the current directory or PATH.
func showGPU() {
	var dir [260]uint16
	n, _, _ := kernel.NewProc("GetSystemDirectoryW").Call(uintptr(unsafe.Pointer(&dir[0])), 260)
	if n == 0 || n >= 260 {
		dialog("System directory unavailable.", false)
		return
	}
	file := filepath.Join(syscall.UTF16ToString(dir[:]), "nvidia-smi.exe")
	if _, err := os.Stat(file); err != nil {
		dialog("GPU readings require NVIDIA SMI in the Windows system directory. Other graphics cards can use Task Manager's Performance tab.", false)
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, file, "--query-gpu=name,utilization.gpu,temperature.gpu,memory.used", "--format=csv,noheader")
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	output, err := cmd.Output()
	if err != nil {
		dialog("No GPU reading available. The driver may not support these counters.", false)
		return
	}
	var report strings.Builder
	for _, line := range strings.Split(strings.TrimSpace(string(output)), "\n") {
		fields := strings.Split(line, ", ")
		if len(fields) != 4 {
			continue
		}
		fmt.Fprintf(&report, "%s\nGPU load   %s\nTemperature (°C)   %s\nVideo memory in use   %s\n\n", fields[0], fields[1], fields[2], fields[3])
	}
	if report.Len() == 0 {
		dialog("No compatible GPU readings.", false)
		return
	}
	dialog(report.String(), false)
}
