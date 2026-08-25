package cli

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/0xsaurabhx/stk/internal/detect"
	"github.com/0xsaurabhx/stk/internal/engine"
	"github.com/0xsaurabhx/stk/internal/platform"
	"github.com/spf13/cobra"
)

func newUpscaleCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "upscale [input file]",
		Short: "Upscale an image or video to higher resolution",
		Long: `Upscale images and videos to higher resolution using high-quality interpolation.

For images, uses ImageMagick with Lanczos resampling and detail recovery sharpening.
For videos, uses FFmpeg with Lanczos scaling and configurable codec settings.

Examples:
  # Image upscaling
  stk upscale photo.jpg                          # 2x upscale (default)
  stk upscale photo.jpg -o big.png -s 4          # 4x to PNG
  stk upscale logo.png -s 3 --filter catrom       # 3x with faster filter

  # Video upscaling
  stk upscale video.mp4 --resolution 4k          # Upscale to 4K
  stk upscale video.mp4 -r 1080p                 # Upscale to 1080p
  stk upscale video.mp4 -r 4k --codec h265       # 4K with H.265
  stk upscale video.mp4 -r 4k --crf 20 --preset slow  # High quality
  stk upscale video.mp4 -s 2                     # Explicit 2x scale`,
		Args: cobra.ExactArgs(1),
		RunE: runUpscale,
	}

	// Common flags
	cmd.Flags().StringP("output", "o", "", "Output file path")
	cmd.Flags().StringP("scale", "s", "2", "Scale factor (e.g., 2, 4, 2.5)")
	cmd.Flags().IntP("quality", "q", 95, "Output quality 1-100 (for lossy image formats)")
	cmd.Flags().Bool("shrink", false, "Allow downscaling if target is smaller")

	// Image-specific flags
	cmd.Flags().String("filter", "lanczos", "Resampling filter: lanczos, catrom, mitchell, hermite, robidoux")

	// Video-specific flags
	cmd.Flags().StringP("resolution", "r", "", "Target resolution: 720p, 1080p, 1440p, 2k, 4k (auto-computes scale)")
	cmd.Flags().String("codec", "h264", "Video codec: h264, h265")
	cmd.Flags().Int("crf", 18, "Constant Rate Factor 0-51 (lower = better quality, default: 18 = visually lossless)")
	cmd.Flags().String("preset", "medium", "Encoding speed: ultrafast, fast, medium, slow, veryslow")
	cmd.Flags().Bool("copy-audio", true, "Copy audio without re-encoding (faster, lossless)")

	return cmd
}

func runUpscale(cmd *cobra.Command, args []string) error {
	inputPath := args[0]
	outputPath, _ := cmd.Flags().GetString("output")
	scaleStr, _ := cmd.Flags().GetString("scale")
	filterStr, _ := cmd.Flags().GetString("filter")
	quality, _ := cmd.Flags().GetInt("quality")
	shrink, _ := cmd.Flags().GetBool("shrink")

	// Video-specific flags
	resolutionStr, _ := cmd.Flags().GetString("resolution")
	codecStr, _ := cmd.Flags().GetString("codec")
	crf, _ := cmd.Flags().GetInt("crf")
	preset, _ := cmd.Flags().GetString("preset")
	copyAudio, _ := cmd.Flags().GetBool("copy-audio")

	// Validate input file
	if _, err := os.Stat(inputPath); os.IsNotExist(err) {
		return fmt.Errorf("input file not found: %s", inputPath)
	}

	// Detect input format
	inputInfo, err := detect.Detect(inputPath)
	if err != nil {
		return fmt.Errorf("failed to detect input format: %w", err)
	}

	// Set up signal handling for graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigChan
		fmt.Fprintf(os.Stderr, "\nInterrupted.\n")
		cancel()
	}()

	plat := platform.Current()

	// Route to the appropriate upscaler based on detected format
	if inputInfo.Engine == detect.EngineFFmpeg {
		return runVideoUpscale(ctx, cmd, inputPath, outputPath, scaleStr, resolutionStr,
			codecStr, crf, preset, copyAudio, plat)
	}

	return runImageUpscale(ctx, cmd, inputPath, outputPath, scaleStr, filterStr,
		quality, shrink, plat)
}

// runImageUpscale handles upscaling of image files using ImageMagick.
func runImageUpscale(ctx context.Context, cmd *cobra.Command, inputPath, outputPath,
	scaleStr, filterStr string, quality int, shrink bool, plat platform.Platform) error {

	// Parse scale factor
	scale, err := engine.ParseScale(scaleStr)
	if err != nil {
		return err
	}

	// Parse filter
	filter, err := engine.ParseFilter(filterStr)
	if err != nil {
		return err
	}

	// Auto-generate output path if not specified
	if outputPath == "" {
		outputPath = generateImageOutputPath(inputPath, scale)
	}

	// Ensure ImageMagick is available
	if err := ensureEngine(detect.EngineImageMagick, plat); err != nil {
		return err
	}

	// Get input dimensions for display
	upscaler := engine.NewMagickUpscaler()
	cachedPath := resolveBinaryPath("convert")
	if cachedPath != "" {
		upscaler.SetBinaryPath(cachedPath)
	}

	inW, inH, dimErr := upscaler.GetDimensions(ctx, inputPath)
	if dimErr == nil {
		outW := int(float64(inW) * scale)
		outH := int(float64(inH) * scale)
		fmt.Fprintf(os.Stderr, "Input:  %s (%dx%d)\n", filepath.Base(inputPath), inW, inH)
		fmt.Fprintf(os.Stderr, "Output: %s (%dx%d) at %.1fx\n", filepath.Base(outputPath), outW, outH, scale)
		fmt.Fprintf(os.Stderr, "Filter: %s | Quality: %d\n", filter, quality)
		fmt.Fprintf(os.Stderr, "\nUpscaling... ")
	} else {
		fmt.Fprintf(os.Stderr, "Upscaling %s at %.1fx... ", filepath.Base(inputPath), scale)
	}

	// Build config
	config := engine.UpscaleConfig{
		InputPath:  inputPath,
		OutputPath: outputPath,
		Scale:      scale,
		Filter:     filter,
		Quality:    quality,
		Shrink:     shrink,
	}

	// Perform upscaling
	result, err := upscaler.Upscale(ctx, config)
	if err != nil {
		fmt.Fprintln(os.Stderr, "FAILED")
		return fmt.Errorf("upscaling failed: %w", err)
	}

	fmt.Fprintln(os.Stderr, "done")
	fmt.Fprintf(os.Stderr, "\n✓ %s\n", result)

	return nil
}

// runVideoUpscale handles upscaling of video files using FFmpeg.
func runVideoUpscale(ctx context.Context, cmd *cobra.Command, inputPath, outputPath,
	scaleStr, resolutionStr, codecStr string, crf int, preset string,
	copyAudio bool, plat platform.Platform) error {

	// Parse video codec
	codec, err := engine.ParseVideoCodec(codecStr)
	if err != nil {
		return err
	}

	// Parse resolution preset (if specified)
	var targetRes engine.Resolution
	if resolutionStr != "" {
		targetRes, err = engine.ParseResolution(resolutionStr)
		if err != nil {
			return err
		}
	}

	// Parse scale factor (used if no resolution is specified)
	scale, err := engine.ParseScale(scaleStr)
	if err != nil {
		return err
	}

	// If resolution is set, compute the effective scale for display
	if targetRes != "" {
		// We'll compute actual dimensions after getting input info
		// For now, use the resolution preset
	}

	// Ensure FFmpeg is available
	if err := ensureEngine(detect.EngineFFmpeg, plat); err != nil {
		return err
	}

	// Create upscaler to get input info
	ffmpegUp := engine.NewFFmpegUpscaler()
	cachedPath := resolveBinaryPath("ffmpeg")
	if cachedPath != "" {
		ffmpegUp.SetBinaryPath(cachedPath)
	}

	// Get input dimensions
	inW, inH, dimErr := ffmpegUp.GetDimensions(ctx, inputPath)
	if dimErr != nil {
		return fmt.Errorf("failed to read video dimensions: %w", dimErr)
	}

	// Compute target dimensions
	var outW, outH int
	if targetRes != "" {
		outW, outH = engine.GetTargetDimensions(targetRes, inW, inH)
	} else {
		outW = int(float64(inW) * scale)
		outH = int(float64(inH) * scale)
	}

	// Auto-generate output path if not specified
	if outputPath == "" {
		outputPath = generateVideoOutputPath(inputPath, targetRes, scale)
	}

	// Display info
	scaleLabel := fmt.Sprintf("%.1fx", float64(outW)/float64(inW))
	if targetRes != "" {
		scaleLabel = string(targetRes)
	}

	fmt.Fprintf(os.Stderr, "Input:    %s (%dx%d)\n", filepath.Base(inputPath), inW, inH)
	fmt.Fprintf(os.Stderr, "Output:   %s (%dx%d) at %s\n", filepath.Base(outputPath), outW, outH, scaleLabel)
	fmt.Fprintf(os.Stderr, "Codec:    %s | CRF: %d | Preset: %s\n", codec, crf, preset)
	if copyAudio {
		fmt.Fprintf(os.Stderr, "Audio:    copy (no re-encoding)\n")
	} else {
		fmt.Fprintf(os.Stderr, "Audio:    aac 192k\n")
	}
	fmt.Fprintf(os.Stderr, "\nUpscaling... ")

	// Build config
	config := engine.UpscaleConfig{
		InputPath:        inputPath,
		OutputPath:       outputPath,
		Scale:            scale,
		TargetResolution: targetRes,
		VideoCodec:       codec,
		CRF:              crf,
		EncodingPreset:   preset,
		CopyAudio:        copyAudio,
	}

	// Perform upscaling
	result, err := ffmpegUp.Upscale(ctx, config)
	if err != nil {
		fmt.Fprintln(os.Stderr, "FAILED")
		return fmt.Errorf("upscaling failed: %w", err)
	}

	fmt.Fprintln(os.Stderr, "done")
	fmt.Fprintf(os.Stderr, "\n✓ %s\n", result)

	return nil
}

// generateImageOutputPath creates a default output filename for images.
// e.g., photo.jpg → photo_2x.jpg, photo_4x.png
func generateImageOutputPath(inputPath string, scale float64) string {
	dir := filepath.Dir(inputPath)
	ext := filepath.Ext(inputPath)
	base := strings.TrimSuffix(filepath.Base(inputPath), ext)

	scaleLabel := fmt.Sprintf("%.0fx", scale)
	// Handle non-integer scales like 2.5x
	if scale != float64(int(scale)) {
		scaleLabel = fmt.Sprintf("%gx", scale)
	}

	return filepath.Join(dir, base+"_"+scaleLabel+ext)
}

// generateVideoOutputPath creates a default output filename for videos.
// e.g., video.mp4 → video_4k.mp4 or video_2x.mp4
func generateVideoOutputPath(inputPath string, targetRes engine.Resolution, scale float64) string {
	dir := filepath.Dir(inputPath)
	ext := filepath.Ext(inputPath)
	base := strings.TrimSuffix(filepath.Base(inputPath), ext)

	var suffix string
	if targetRes != "" {
		suffix = string(targetRes)
	} else {
		suffix = fmt.Sprintf("%.0fx", scale)
		if scale != float64(int(scale)) {
			suffix = fmt.Sprintf("%gx", scale)
		}
	}

	return filepath.Join(dir, base+"_"+suffix+ext)
}
