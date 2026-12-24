//go:build !windows

package main

import "os/exec"

// The app is for Windows. These let its tests run on other systems.

func main() {}

func findDocker() string {
	p, _ := exec.LookPath("docker")
	return p
}

func hideAndKillTree(*exec.Cmd) {}
