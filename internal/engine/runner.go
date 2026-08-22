package engine

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
	"sync"
	"syscall"
	"time"
)

// Runner manages external process execution with CPU throttling and cleanup.
type Runner struct {
	mu       sync.Mutex
	children map[int]*exec.Cmd // Track child PIDs for cleanup
	logFile  *os.File
}

// NewRunner creates a new subprocess runner.
func NewRunner() *Runner {
	return &Runner{
		children: make(map[int]*exec.Cmd),
	}
}

// SetLogFile sets a log file for capturing subprocess output.
func (r *Runner) SetLogFile(path string) error {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return fmt.Errorf("failed to open log file: %w", err)
	}
	r.logFile = f
	return nil
}

// MaxThreads returns a safe number of threads for subprocess execution.
// It caps at NumCPU() but never uses more than 8 threads to avoid freezing the machine.
func MaxThreads() int {
	n := runtime.NumCPU()
	if n > 8 {
		n = 8
	}
	if n < 1 {
		n = 1
	}
	return n
}

// Run executes a command with CPU throttling and graceful shutdown.
func (r *Runner) Run(ctx context.Context, name string, args ...string) error {
	return r.RunWithOutput(ctx, nil, nil, name, args...)
}

// RunWithOutput executes a command and captures stdout/stderr.
func (r *Runner) RunWithOutput(ctx context.Context, stdout, stderr io.Writer, name string, args ...string) error {
	ctx, cancel := EnsureContextWithTimeout(ctx, 24*time.Hour)
	defer cancel()

	cmd := exec.CommandContext(ctx, name, args...)

	// Set process group for clean termination
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Setpgid: true,
	}

	// CPU throttling: limit threads
	cmd.Env = append(os.Environ(), fmt.Sprintf("OMP_NUM_THREADS=%d", MaxThreads()))

	if stdout != nil {
		cmd.Stdout = stdout
	} else if r.logFile != nil {
		cmd.Stdout = r.logFile
	} else {
		cmd.Stdout = os.Stdout
	}

	if stderr != nil {
		cmd.Stderr = stderr
	} else if r.logFile != nil {
		cmd.Stderr = r.logFile
	} else {
		cmd.Stderr = os.Stderr
	}

	// Track the child process
	r.mu.Lock()
	r.children[cmd.Process.Pid] = cmd
	r.mu.Unlock()

	defer func() {
		r.mu.Lock()
		delete(r.children, cmd.Process.Pid)
		r.mu.Unlock()
	}()

	return cmd.Run()
}

// Start starts a command in the background and returns immediately.
func (r *Runner) Start(ctx context.Context, name string, args ...string) (*exec.Cmd, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Setpgid: true,
	}
	cmd.Env = append(os.Environ(), fmt.Sprintf("OMP_NUM_THREADS=%d", MaxThreads()))

	if r.logFile != nil {
		cmd.Stdout = r.logFile
		cmd.Stderr = r.logFile
	}

	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("failed to start process: %w", err)
	}

	r.mu.Lock()
	r.children[cmd.Process.Pid] = cmd
	r.mu.Unlock()

	return cmd, nil
}

// Stop kills a specific child process.
func (r *Runner) Stop(cmd *exec.Cmd) {
	if cmd == nil || cmd.Process == nil {
		return
	}

	// Send SIGTERM first, then SIGKILL after timeout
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

// KillAll terminates all tracked child processes.
// This should be called during application shutdown.
func (r *Runner) KillAll() {
	r.mu.Lock()
	defer r.mu.Unlock()

	for pid, cmd := range r.children {
		r.killProcessGroup(pid, cmd)
	}

	// Clear the map
	r.children = make(map[int]*exec.Cmd)
}

// killProcessGroup kills an entire process group.
func (r *Runner) killProcessGroup(pid int, cmd *exec.Cmd) {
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

// Close closes the log file if set.
func (r *Runner) Close() {
	if r.logFile != nil {
		r.logFile.Close()
	}
}
