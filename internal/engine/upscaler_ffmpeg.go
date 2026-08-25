package engine

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// FFmpegUpscaler implements the Upscaler interface using FFmpeg.
// It performs high-quality video upscaling using the Lanczos scaling filter
// with configurable codecs and quality settings.
type FFmpegUpscaler struct {
	BaseEngine
	runner *Runner
}

// NewFFmpegUpscaler creates a new FFmpeg-based upscaler.
func NewFFmpegUpscaler() *FFmpegUpscaler {
	return &FFmpegUpscaler{
		BaseEngine: NewBaseEngine("FFmpeg", "ffmpeg"),
		runner:     NewRunner(),
	}
}

// IsInstalled checks if FFmpeg is available.
func (u *FFmpegUpscaler) IsInstalled() bool {
	path := u.BinaryPath()
	if path == "" {
		return false
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, path, "-version")
	return cmd.Run() == nil
}

// Upscale performs high-quality video upscaling using FFmpeg.
func (u *FFmpegUpscaler) Upscale(ctx context.Context, config UpscaleConfig) (*UpscaleResult, error) {
	start := time.Now()

	if u.BinaryPath() == "" {
		return nil, fmt.Errorf("ffmpeg not installed; run 'stk doctor'")
	}

	// Get input dimensions
	inW, inH, err := u.GetDimensions(ctx, config.InputPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read input dimensions: %w", err)
	}

	// Determine target dimensions
	var outW, outH int
	if config.TargetResolution != "" {
		outW, outH = GetTargetDimensions(config.TargetResolution, inW, inH)
	} else {
		outW = int(float64(inW) * config.Scale)
		outH = int(float64(inH) * config.Scale)
	}

	args := u.buildUpscaleArgs(config, outW, outH)

	// Run the FFmpeg command
	cmd := exec.CommandContext(ctx, u.BinaryPath(), args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("ffmpeg upscaling failed: %w\n%s", err, stderr.String())
	}

	// Compute effective scale
	scale := float64(outW) / float64(inW)

	return &UpscaleResult{
		InputPath:   config.InputPath,
		OutputPath:  config.OutputPath,
		InputWidth:  inW,
		InputHeight: inH,
		OutWidth:    outW,
		OutHeight:   outH,
		Scale:       scale,
		Duration:    time.Since(start),
		EngineName:  "ffmpeg",
	}, nil
}

// buildUpscaleArgs constructs FFmpeg command-line arguments for video upscaling.
//
// Key design decisions:
//   - Lanczos scaling: same high-quality algorithm as the image upscaler
//   - CRF encoding: constant rate factor for consistent quality
//   - Audio copy: no audio re-encoding for speed and lossless audio
//   - Thread limiting: respects MaxThreads() for CPU throttling
func (u *FFmpegUpscaler) buildUpscaleArgs(config UpscaleConfig, outW, outH int) []string {
	args := []string{
		"-y",                   // Overwrite output without asking
		"-i", config.InputPath, // Input file
	}

	// Video scaling filter with Lanczos interpolation
	scaleFilter := fmt.Sprintf("scale=%d:%d:flags=lanczos", outW, outH)
	args = append(args, "-vf", scaleFilter)

	// Video codec selection
	codec := config.VideoCodec
	if codec == "" {
		codec = CodecH264
	}

	switch codec {
	case CodecH265:
		args = append(args, "-c:v", "libx265")
	default:
		args = append(args, "-c:v", "libx264")
	}

	// Encoding preset (speed/quality tradeoff)
	preset := config.EncodingPreset
	if preset == "" {
		preset = "medium"
	}
	args = append(args, "-preset", preset)

	// Constant Rate Factor for quality
	crf := config.CRF
	if crf <= 0 {
		crf = 18 // Visually lossless default
	}
	args = append(args, "-crf", strconv.Itoa(crf))

	// Audio handling
	if config.CopyAudio {
		args = append(args, "-c:a", "copy")
	} else {
		args = append(args, "-c:a", "aac", "-b:a", "192k")
	}

	// Thread limiting for CPU throttling
	args = append(args, "-threads", strconv.Itoa(MaxThreads()))

	// Pixel format for compatibility (yuv420p is most widely supported)
	args = append(args, "-pix_fmt", "yuv420p")

	// Output file
	args = append(args, config.OutputPath)

	return args
}

// GetDimensions returns the width and height of the first video stream.
func (u *FFmpegUpscaler) GetDimensions(ctx context.Context, filePath string) (int, int, error) {
	path := u.BinaryPath()
	if path == "" {
		return 0, 0, fmt.Errorf("ffmpeg not found")
	}

	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	// Use ffprobe-like approach: parse ffmpeg -i stderr output
	cmd := exec.CommandContext(ctx, path, "-i", filePath)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	// ffmpeg -i returns non-zero but still outputs media info
	_ = cmd.Run()

	return parseVideoDimensions(stderr.String())
}

// parseVideoDimensions extracts width and height from FFmpeg's -i output.
// Looks for lines like: "Stream #0:0: Video: h264, yuv420p, 1920x1080, ..."
var videoStreamRegex = regexp.MustCompile(`Video:\s+\w+.*?,\s*(\d{3,5})x(\d{3,5})`)

func parseVideoDimensions(ffmpegOutput string) (int, int, error) {
	lines := strings.Split(ffmpegOutput, "\n")
	for _, line := range lines {
		if strings.Contains(line, "Video:") {
			matches := videoStreamRegex.FindStringSubmatch(line)
			if len(matches) >= 3 {
				width, err := strconv.Atoi(matches[1])
				if err != nil {
					return 0, 0, fmt.Errorf("parse width: %w", err)
				}
				height, err := strconv.Atoi(matches[2])
				if err != nil {
					return 0, 0, fmt.Errorf("parse height: %w", err)
				}
				return width, height, nil
			}
		}
	}
	return 0, 0, fmt.Errorf("no video stream found in %s", ffmpegOutput)
}

// GetVideoDuration extracts the duration string from FFmpeg output.
// Returns the duration in seconds, or 0 if not found.
var durationRegex = regexp.MustCompile(`Duration:\s*(\d{2}):(\d{2}):(\d{2})\.(\d{2})`)

func GetVideoDuration(ffmpegOutput string) float64 {
	matches := durationRegex.FindStringSubmatch(ffmpegOutput)
	if len(matches) < 5 {
		return 0
	}

	hours, _ := strconv.ParseFloat(matches[1], 64)
	minutes, _ := strconv.ParseFloat(matches[2], 64)
	seconds, _ := strconv.ParseFloat(matches[3], 64)
	centis, _ := strconv.ParseFloat(matches[4], 64)

	return hours*3600 + minutes*60 + seconds + centis/100
}

// Close cleans up the runner resources.
func (u *FFmpegUpscaler) Close() {
	u.runner.Close()
}
