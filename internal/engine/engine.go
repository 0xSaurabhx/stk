package engine

import (
	"context"
	"fmt"
	"os/exec"
	"runtime"
	"time"
)

// Engine represents an external conversion engine (FFmpeg, ImageMagick, etc.).
type Engine interface {
	// Name returns the display name of the engine.
	Name() string

	// BinaryName returns the binary name to search for in PATH.
	BinaryName() string

	// IsInstalled checks if the engine is available on the system.
	IsInstalled() bool

	// BinaryPath returns the path to the engine binary (either from PATH or STK's cache).
	BinaryPath() string

	// SetBinaryPath overrides the binary path (used after JIT download).
	SetBinaryPath(path string)
}

// BaseEngine provides common functionality for all engines.
type BaseEngine struct {
	name       string
	binaryName string
	cachedPath string // Path after JIT download, or empty if using PATH
}

// NewBaseEngine creates a new base engine.
func NewBaseEngine(name, binaryName string) BaseEngine {
	return BaseEngine{
		name:       name,
		binaryName: binaryName,
	}
}

func (e *BaseEngine) Name() string { return e.name }

func (e *BaseEngine) BinaryName() string {
	if runtime.GOOS == "windows" && e.binaryName != "" {
		return e.binaryName + ".exe"
	}
	return e.binaryName
}

func (e *BaseEngine) IsInstalled() bool {
	path, err := exec.LookPath(e.BinaryName())
	return err == nil && path != ""
}

func (e *BaseEngine) BinaryPath() string {
	if e.cachedPath != "" {
		return e.cachedPath
	}
	path, _ := exec.LookPath(e.BinaryName())
	return path
}

func (e *BaseEngine) SetBinaryPath(path string) {
	e.cachedPath = path
}

// ConversionResult holds the output of a conversion operation.
type ConversionResult struct {
	InputPath  string
	OutputPath string
	Duration   time.Duration
	EngineName string
}

// String returns a human-readable summary of the conversion.
func (r ConversionResult) String() string {
	return fmt.Sprintf("Converted %s → %s using %s in %v",
		r.InputPath, r.OutputPath, r.EngineName, r.Duration.Round(time.Millisecond))
}

// EnsureContextWithTimeout creates a context with a default timeout for conversions.
func EnsureContextWithTimeout(ctx context.Context, timeout time.Duration) (context.Context, context.CancelFunc) {
	if _, ok := ctx.Deadline(); ok {
		return ctx, func() {} // Already has a deadline
	}
	return context.WithTimeout(ctx, timeout)
}
