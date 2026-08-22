package engine

import (
	"context"
	"fmt"
	"strings"
	"time"
)

// UpscaleFilter represents an interpolation filter for upscaling.
type UpscaleFilter string

const (
	FilterLanczos  UpscaleFilter = "lanczos"   // Best quality, slightly slower
	FilterCatrom   UpscaleFilter = "catrom"    // Good balance of speed/quality
	FilterMitchell UpscaleFilter = "mitchell"  // Good general purpose
	FilterHermite  UpscaleFilter = "hermite"   // Smooth, softer output
	FilterRobidoux UpscaleFilter = "robidoux"  // Sharp, good for photos
)

// AllFilters returns all supported upscale filters.
func AllFilters() []UpscaleFilter {
	return []UpscaleFilter{
		FilterLanczos, FilterCatrom, FilterMitchell,
		FilterHermite, FilterRobidoux,
	}
}

// UpscaleConfig holds parameters for an upscale operation.
type UpscaleConfig struct {
	InputPath  string
	OutputPath string
	Scale      float64       // Scale factor (e.g., 2.0 for 2x)
	Filter     UpscaleFilter // Interpolation filter
	Quality    int           // Output quality 1-100 (for lossy formats)
	Shrink     bool          // Allow downscaling if target is smaller
}

// DefaultUpscaleConfig returns sensible defaults.
func DefaultUpscaleConfig(input, output string) UpscaleConfig {
	return UpscaleConfig{
		InputPath:  input,
		OutputPath: output,
		Scale:      2.0,
		Filter:     FilterLanczos,
		Quality:    95,
		Shrink:     false,
	}
}

// UpscaleResult holds the output of an upscale operation.
type UpscaleResult struct {
	InputPath   string
	OutputPath  string
	InputWidth  int
	InputHeight int
	OutWidth    int
	OutHeight   int
	Scale       float64
	Duration    time.Duration
	EngineName  string
}

// String returns a human-readable summary.
func (r UpscaleResult) String() string {
	return fmt.Sprintf("Upscaled %s (%dx%d) → %s (%dx%d) at %.1fx using %s in %v",
		r.InputPath, r.InputWidth, r.InputHeight,
		r.OutputPath, r.OutWidth, r.OutHeight,
		r.Scale, r.EngineName,
		r.Duration.Round(time.Millisecond))
}

// Upscaler defines the interface for image upscaling engines.
type Upscaler interface {
	Name() string
	IsInstalled() bool
	BinaryPath() string
	SetBinaryPath(path string)
	Upscale(ctx context.Context, config UpscaleConfig) (*UpscaleResult, error)
	GetDimensions(ctx context.Context, filePath string) (width, height int, err error)
}

// ParseFilter converts a string to an UpscaleFilter.
func ParseFilter(s string) (UpscaleFilter, error) {
	s = strings.ToLower(strings.TrimSpace(s))
	for _, f := range AllFilters() {
		if string(f) == s {
			return f, nil
		}
	}
	return "", fmt.Errorf("unknown filter %q; supported: lanczos, catrom, mitchell, hermite, robidoux", s)
}
