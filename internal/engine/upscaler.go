package engine

import (
	"context"
	"fmt"
	"math"
	"strings"
	"time"
)

// UpscaleFilter represents an interpolation filter for upscaling.
type UpscaleFilter string

const (
	FilterLanczos  UpscaleFilter = "lanczos"  // Best quality, slightly slower
	FilterCatrom   UpscaleFilter = "catrom"   // Good balance of speed/quality
	FilterMitchell UpscaleFilter = "mitchell" // Good general purpose
	FilterHermite  UpscaleFilter = "hermite"  // Smooth, softer output
	FilterRobidoux UpscaleFilter = "robidoux" // Sharp, good for photos
)

// AllFilters returns all supported upscale filters.
func AllFilters() []UpscaleFilter {
	return []UpscaleFilter{
		FilterLanczos, FilterCatrom, FilterMitchell,
		FilterHermite, FilterRobidoux,
	}
}

// Resolution represents a target video resolution preset.
type Resolution string

const (
	Res720p  Resolution = "720p"  // 1280x720
	Res1080p Resolution = "1080p" // 1920x1080
	Res1440p Resolution = "1440p" // 2560x1440
	Res2K    Resolution = "2k"    // 2560x1440
	Res4K    Resolution = "4k"    // 3840x2160
)

// AllResolutions returns all supported resolution presets.
func AllResolutions() []Resolution {
	return []Resolution{Res720p, Res1080p, Res1440p, Res2K, Res4K}
}

// ParseResolution converts a string to a Resolution.
func ParseResolution(s string) (Resolution, error) {
	s = strings.ToLower(strings.TrimSpace(s))
	for _, r := range AllResolutions() {
		if string(r) == s {
			return r, nil
		}
	}
	return "", fmt.Errorf("unknown resolution %q; supported: 720p, 1080p, 1440p, 2k, 4k", s)
}

// targetWidth returns the target width for a resolution preset.
func (r Resolution) targetWidth() int {
	switch r {
	case Res720p:
		return 1280
	case Res1080p:
		return 1920
	case Res1440p, Res2K:
		return 2560
	case Res4K:
		return 3840
	default:
		return 1920
	}
}

// targetHeight returns the target height for a resolution preset.
func (r Resolution) targetHeight() int {
	switch r {
	case Res720p:
		return 720
	case Res1080p:
		return 1080
	case Res1440p, Res2K:
		return 1440
	case Res4K:
		return 2160
	default:
		return 1080
	}
}

// String returns the display name of the resolution.
func (r Resolution) String() string {
	return string(r)
}

// GetTargetDimensions computes the output width and height for a resolution
// preset, preserving the input aspect ratio. The longer dimension of the input
// is matched to the longer dimension of the target.
func GetTargetDimensions(res Resolution, inW, inH int) (outW, outH int) {
	if inW <= 0 || inH <= 0 {
		return res.targetWidth(), res.targetHeight()
	}

	tW, tH := float64(res.targetWidth()), float64(res.targetHeight())
	iW, iH := float64(inW), float64(inH)

	// Scale so that the output fits within the target resolution box
	// while preserving aspect ratio.
	scaleW := tW / iW
	scaleH := tH / iH
	scale := math.Min(scaleW, scaleH)

	outW = int(math.Round(iW * scale))
	outH = int(math.Round(iH * scale))

	// Ensure dimensions are even (required by most video codecs)
	if outW%2 != 0 {
		outW++
	}
	if outH%2 != 0 {
		outH++
	}

	return outW, outH
}

// VideoCodec represents an output video codec for upscaling.
type VideoCodec string

const (
	CodecH264 VideoCodec = "h264"
	CodecH265 VideoCodec = "h265"
)

// ParseVideoCodec converts a string to a VideoCodec.
func ParseVideoCodec(s string) (VideoCodec, error) {
	s = strings.ToLower(strings.TrimSpace(s))
	switch VideoCodec(s) {
	case CodecH264, CodecH265:
		return VideoCodec(s), nil
	default:
		return "", fmt.Errorf("unknown codec %q; supported: h264, h265", s)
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

	// Video-specific fields
	TargetResolution Resolution // Optional: auto-compute scale from resolution preset
	VideoCodec       VideoCodec // Video codec: h264 or h265
	CRF              int        // Constant Rate Factor (0-51, lower=better quality)
	EncodingPreset   string     // Encoding speed preset: ultrafast, fast, medium, slow
	CopyAudio        bool       // Copy audio stream without re-encoding
}

// DefaultUpscaleConfig returns sensible defaults.
func DefaultUpscaleConfig(input, output string) UpscaleConfig {
	return UpscaleConfig{
		InputPath:      input,
		OutputPath:     output,
		Scale:          2.0,
		Filter:         FilterLanczos,
		Quality:        95,
		Shrink:         false,
		VideoCodec:     CodecH264,
		CRF:            18,
		EncodingPreset: "medium",
		CopyAudio:      true,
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
