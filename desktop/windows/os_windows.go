package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// findDocker returns the path of docker.exe, or "".
func findDocker() string {
	if p, err := exec.LookPath("docker.exe"); err == nil {
		return p
	}
	// A program that was open during the installation has an old PATH.
	for _, dir := range []string{
		filepath.Join(os.Getenv("ProgramFiles"), "Docker", "Docker"),
		filepath.Join(os.Getenv("LOCALAPPDATA"), "Programs", "DockerDesktop"),
	} {
		p := filepath.Join(dir, "resources", "bin", "docker.exe")
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return ""
}

// hideAndKillTree keeps the command from opening a console window, and ends its
// child processes too when it is cancelled: docker.exe runs its plugins as children.
func hideAndKillTree(cmd *exec.Cmd) {
	hidden := &syscall.SysProcAttr{HideWindow: true, CreationFlags: windows.CREATE_NO_WINDOW}
	cmd.SysProcAttr = hidden
	cmd.Cancel = func() error {
		kill := exec.Command(filepath.Join(os.Getenv("SystemRoot"), "System32", "taskkill.exe"), "/T", "/F", "/PID", strconv.Itoa(cmd.Process.Pid))
		kill.SysProcAttr = hidden
		if kill.Run() != nil {
			return cmd.Process.Kill()
		}
		return nil
	}
}

// openInBrowser opens a web address in the default browser.
func openInBrowser(address string) {
	if origin(address) != "" {
		shellOpen(address)
	}
}

func shellOpen(target string) {
	_ = windows.ShellExecute(0, utf16("open"), utf16(target), nil, nil, windows.SW_SHOWNORMAL)
}

// showRunning brings the window of the QUANTIXA that already runs to the front.
func showRunning() {
	hwnd, _, _ := procFindWindow.Call(uintptr(unsafe.Pointer(utf16(windowClass))), 0)
	if minimized, _, _ := procIsIconic.Call(hwnd); minimized != 0 {
		procShowWindow.Call(hwnd, windows.SW_RESTORE)
	}
	procSetForegroundWindow.Call(hwnd)
}
