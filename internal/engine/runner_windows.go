//go:build windows

package engine

import (
	"os/exec"
	"time"
)

// setProcessGroup is a no-op on Windows. Windows doesn't use Unix-style
// process groups; instead we rely on taskkill /T for tree termination.
func setProcessGroup(cmd *exec.Cmd) {
	// No equivalent to Setpgid on Windows.
	// Process tree cleanup is handled by killProcessGroup using taskkill.
}

// stopProcess terminates a Windows process gracefully.
func stopProcess(cmd *exec.Cmd) {
	// On Windows, there's no SIGTERM equivalent that most programs handle.
	// Try to terminate the process directly, then force kill.
	cmd.Process.Kill()

	// Wait up to 5 seconds for the process to exit
	done := make(chan struct{})
	go func() {
		cmd.Wait()
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(5 * time.Second):
		// Force kill with taskkill to clean up the process tree
		killWithTaskkill(cmd.Process.Pid)
	}
}

// killProcessGroup kills a process tree on Windows using taskkill.
func killProcessGroup(pid int, cmd *exec.Cmd) {
	// taskkill /T kills the process and all child processes
	killWithTaskkill(pid)

	// Also wait for the cmd to finish
	done := make(chan struct{})
	go func() {
		cmd.Wait()
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(3 * time.Second):
		// Final fallback: direct kill
		if cmd.Process != nil {
			cmd.Process.Kill()
		}
	}
}

// killWithTaskkill uses the Windows taskkill command to kill a process tree.
func killWithTaskkill(pid int) {
	// /F = force, /T = tree (kill child processes), /PID = process ID
	tasks := exec.Command("taskkill", "/F", "/T", "/PID", intToStr(pid))
	tasks.Run() // Ignore errors — process may already be dead
}

// intToStr converts an int to string without importing strconv.
// This avoids an extra dependency for a simple conversion.
func intToStr(n int) string {
	if n == 0 {
		return "0"
	}
	buf := [20]byte{}
	i := len(buf)
	neg := false
	if n < 0 {
		neg = true
		n = -n
	}
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
