package engine

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// FFmpeg implements the Engine interface for FFmpeg.
type FFmpeg struct {
	BaseEngine
	runner *Runner
}

// NewFFmpeg creates a new FFmpeg engine.
func NewFFmpeg() *FFmpeg {
	return &FFmpeg{
		BaseEngine: NewBaseEngine("FFmpeg", "ffmpeg"),
		runner:     NewRunner(),
	}
}

// IsInstalled checks if FFmpeg is available.
func (f *FFmpeg) IsInstalled() bool {
	path := f.BinaryPath()
	if path == "" {
		return false
	}

	// Verify it actually runs
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, path, "-version")
	return cmd.Run() == nil
}

// Version returns the FFmpeg version string.
func (f *FFmpeg) Version() (string, error) {
	path := f.BinaryPath()
	if path == "" {
		return "", fmt.Errorf("ffmpeg not found")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, path, "-version")
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("failed to get ffmpeg version: %w", err)
	}

	// Parse version from first line: "ffmpeg version 6.1.1 ..."
	lines := strings.SplitN(string(out), "\n", 2)
	if len(lines) > 0 {
		parts := strings.Fields(lines[0])
		if len(parts) >= 3 {
			return parts[2], nil
		}
	}

	return strings.TrimSpace(string(out)), nil
}

// Convert performs a video/audio conversion using FFmpeg.
func (f *FFmpeg) Convert(ctx context.Context, inputPath, outputPath string) (*ConversionResult, error) {
	start := time.Now()

	if f.BinaryPath() == "" {
		return nil, fmt.Errorf("ffmpeg is not installed; run 'stk doctor' for installation options")
	}

	args := f.buildConversionArgs(inputPath, outputPath)

	// Run the conversion
	err := f.runner.Run(ctx, f.BinaryPath(), args...)
	if err != nil {
		return nil, fmt.Errorf("ffmpeg conversion failed: %w", err)
	}

	return &ConversionResult{
		InputPath:  inputPath,
		OutputPath: outputPath,
		Duration:   time.Since(start),
		EngineName: "ffmpeg",
	}, nil
}

// buildConversionArgs constructs FFmpeg command-line arguments.
func (f *FFmpeg) buildConversionArgs(input, output string) []string {
	args := []string{
		"-y",        // Overwrite output
		"-i", input, // Input file
	}

	// Get input format info
	format := detectFormatCategory(input)

	// Add format-specific flags
	switch format {
	case "video":
		args = append(args,
			"-c:v", "libx264", // Video codec
			"-preset", "medium", // Encoding speed/quality tradeoff
			"-crf", "23", // Constant rate factor (quality)
			"-c:a", "aac", // Audio codec
			"-b:a", "128k", // Audio bitrate
		)
	case "audio":
		args = append(args,
			"-c:a", "libmp3lame", // Audio codec
			"-b:a", "192k", // Audio bitrate
		)
	}

	// Add thread limiting for CPU throttling
	args = append(args,
		"-threads", fmt.Sprintf("%d", MaxThreads()),
	)

	// Output file
	args = append(args, output)

	return args
}

// GetMediaInfo returns media information about a file.
func (f *FFmpeg) GetMediaInfo(ctx context.Context, filePath string) (map[string]string, error) {
	path := f.BinaryPath()
	if path == "" {
		return nil, fmt.Errorf("ffmpeg not found")
	}

	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, path, "-i", filePath)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	_ = cmd.Run() // FFmpeg returns non-zero for -i but still outputs info

	info := make(map[string]string)
	lines := strings.Split(stderr.String(), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "Duration:") {
			info["duration"] = strings.TrimPrefix(line, "Duration: ")
		}
		if strings.HasPrefix(line, "Stream #") {
			if strings.Contains(line, "Video:") {
				info["video_stream"] = line
			}
			if strings.Contains(line, "Audio:") {
				info["audio_stream"] = line
			}
		}
	}

	return info, nil
}

// detectFormatCategory determines if a file is primarily video or audio.
func detectFormatCategory(filePath string) string {
	ext := strings.ToLower(filepath.Ext(filePath))

	videoExts := map[string]bool{
		".mp4": true, ".mkv": true, ".avi": true, ".mov": true,
		".webm": true, ".flv": true, ".wmv": true, ".m4v": true,
	}

	if videoExts[ext] {
		return "video"
	}
	return "audio"
}

// Close cleans up the runner resources.
func (f *FFmpeg) Close() {
	f.runner.Close()
}
