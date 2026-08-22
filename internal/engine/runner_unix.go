//go:build !windows

package engine

import (
	"os/exec"
	"syscall"
	"time"
)

// setProcessGroup configures the command to create a new process group on Unix.
// This allows killing the entire group (parent + children) on cleanup.
func setProcessGroup(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Setpgid: true,
	}
}

// stopProcess sends SIGTERM, then SIGKILL after a timeout, to a process.
func stopProcess(cmd *exec.Cmd) {
	// Send SIGTERM to the process group
	pgid, _ := syscall.Getpgid(cmd.Process.Pid)
	if pgid > 0 {
		syscall.Kill(-pgid, syscall.SIGTERM)
	} else {
		cmd.Process.Signal(syscall.SIGTERM)
	}

	// Wait up to 5 seconds for graceful shutdown
	done := make(chan struct{})
	go func() {
		cmd.Wait()
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(5 * time.Second):
		// Force kill
		if pgid > 0 {
			syscall.Kill(-pgid, syscall.SIGKILL)
		} else {
			cmd.Process.Kill()
		}
	}
}

// killProcessGroup kills an entire process group on Unix.
func killProcessGroup(pid int, cmd *exec.Cmd) {
	pgid, err := syscall.Getpgid(pid)
	if err == nil && pgid > 0 {
		// Kill the entire process group
		syscall.Kill(-pgid, syscall.SIGTERM)
	} else {
		cmd.Process.Signal(syscall.SIGTERM)
	}

	// Wait up to 3 seconds then force kill
	done := make(chan struct{})
	go func() {
		cmd.Wait()
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(3 * time.Second):
		if pgid > 0 {
			syscall.Kill(-pgid, syscall.SIGKILL)
		} else {
			cmd.Process.Kill()
		}
	}
}
