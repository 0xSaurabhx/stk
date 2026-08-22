package engine

import (
	"context"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// ImageMagick implements the Engine interface for ImageMagick.
type ImageMagick struct {
	BaseEngine
	runner *Runner
}

// NewImageMagick creates a new ImageMagick engine.
func NewImageMagick() *ImageMagick {
	return &ImageMagick{
		BaseEngine: NewBaseEngine("ImageMagick", "convert"),
		runner:     NewRunner(),
	}
}

// IsInstalled checks if ImageMagick is available.
func (im *ImageMagick) IsInstalled() bool {
	path := im.BinaryPath()
	if path == "" {
		return false
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, path, "--version")
	return cmd.Run() == nil
}

// Version returns the ImageMagick version string.
func (im *ImageMagick) Version() (string, error) {
	path := im.BinaryPath()
	if path == "" {
		return "", fmt.Errorf("imagemagick not found")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, path, "--version")
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("failed to get imagemagick version: %w", err)
	}

	// Parse version from first line
	lines := strings.SplitN(string(out), "\n", 2)
	if len(lines) > 0 {
		return strings.TrimSpace(lines[0]), nil
	}

	return "", nil
}

// Convert performs an image/PDF conversion using ImageMagick's convert command.
func (im *ImageMagick) Convert(ctx context.Context, inputPath, outputPath string) (*ConversionResult, error) {
	start := time.Now()

	if im.BinaryPath() == "" {
		return nil, fmt.Errorf("imagemagick is not installed; run 'stk doctor' for installation options")
	}

	args := im.buildConversionArgs(inputPath, outputPath)

	// Run the conversion
	err := im.runner.Run(ctx, im.BinaryPath(), args...)
	if err != nil {
		return nil, fmt.Errorf("imagemagick conversion failed: %w", err)
	}

	return &ConversionResult{
		InputPath:  inputPath,
		OutputPath: outputPath,
		Duration:   time.Since(start),
		EngineName: "imagemagick",
	}, nil
}

// buildConversionArgs constructs ImageMagick convert command-line arguments.
func (im *ImageMagick) buildConversionArgs(input, output string) []string {
	args := []string{}

	// Detect input type for format-specific flags
	inputExt := strings.ToLower(filepath.Ext(input))
	outputExt := strings.ToLower(filepath.Ext(output))

	// PDF-specific handling
	if inputExt == ".pdf" {
		// For PDF input, we need special handling
		args = append(args, "-density", "300") // High DPI for PDFs
		args = append(args, "-quality", "95")  // Quality for output
	}

	// Image resize/compression based on output format
	switch outputExt {
	case ".jpg", ".jpeg":
		args = append(args, "-quality", "90")
	case ".png":
		args = append(args, "-quality", "95")
		args = append(args, "-compress", "zip")
	case ".webp":
		args = append(args, "-quality", "90")
	case ".pdf":
		// Output as PDF (e.g., converting images to PDF)
		args = append(args, "-density", "300")
	}

	// Input and output
	args = append(args, input, output)

	return args
}

// GetImageInfo returns information about an image file.
func (im *ImageMagick) GetImageInfo(ctx context.Context, filePath string) (map[string]string, error) {
	path := im.BinaryPath()
	if path == "" {
		return nil, fmt.Errorf("imagemagick not found")
	}

	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, path, "identify", "-verbose", filePath)
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to get image info: %w", err)
	}

	info := make(map[string]string)
	lines := strings.Split(string(out), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		parts := strings.SplitN(line, ":", 2)
		if len(parts) == 2 {
			key := strings.TrimSpace(parts[0])
			val := strings.TrimSpace(parts[1])
			if key != "" {
				info[key] = val
			}
		}
	}

	return info, nil
}

// Close cleans up the runner resources.
func (im *ImageMagick) Close() {
	im.runner.Close()
}
