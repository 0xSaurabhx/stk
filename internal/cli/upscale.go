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
		Use:   "upscale [input image]",
		Short: "Upscale an image to higher resolution with AI-quality interpolation",
		Long: `Upscale images to 2x, 4x, or higher resolution using high-quality
Lanczos resampling with detail recovery sharpening.

Supports all common image formats: JPG, PNG, WebP, TIFF, BMP, PSD.

Examples:
  stk upscale photo.jpg                          # 2x upscale (default)
  stk upscale photo.jpg -o big.png -s 4          # 4x to PNG
  stk upscale logo.png -s 3 --filter catrom       # 3x with faster filter
  stk upscale scan.tiff -s 2 --quality 100        # Lossless upscale`,
		Args: cobra.ExactArgs(1),
		RunE: runUpscale,
	}

	cmd.Flags().StringP("output", "o", "", "Output file path (default: input_2x.ext)")
	cmd.Flags().StringP("scale", "s", "2", "Scale factor (e.g., 2, 4, 2.5)")
	cmd.Flags().String("filter", "lanczos", "Resampling filter: lanczos, catrom, mitchell, hermite, robidoux")
	cmd.Flags().IntP("quality", "q", 95, "Output quality 1-100 (for lossy formats)")
	cmd.Flags().Bool("shrink", false, "Allow downscaling if target is smaller")

	return cmd
}

func runUpscale(cmd *cobra.Command, args []string) error {
	inputPath := args[0]
	outputPath, _ := cmd.Flags().GetString("output")
	scaleStr, _ := cmd.Flags().GetString("scale")
	filterStr, _ := cmd.Flags().GetString("filter")
	quality, _ := cmd.Flags().GetInt("quality")
	shrink, _ := cmd.Flags().GetBool("shrink")

	// Validate input file
	if _, err := os.Stat(inputPath); os.IsNotExist(err) {
		return fmt.Errorf("input file not found: %s", inputPath)
	}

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
		outputPath = generateUpscaleOutputPath(inputPath, scale)
	}

	// Detect input format
	inputInfo, err := detect.Detect(inputPath)
	if err != nil {
		return fmt.Errorf("failed to detect input format: %w", err)
	}

	// Only images can be upscaled
	if inputInfo.Engine != detect.EngineImageMagick {
		return fmt.Errorf("upscaling only supports image files, got %s", inputInfo.MIMEType)
	}

	// Ensure ImageMagick is available
	plat := platform.Current()
	if err := ensureEngine(detect.EngineImageMagick, plat); err != nil {
		return err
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

	// Build config
	config := engine.UpscaleConfig{
		InputPath:  inputPath,
		OutputPath: outputPath,
		Scale:      scale,
		Filter:     filter,
		Quality:    quality,
		Shrink:     shrink,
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

// generateUpscaleOutputPath creates a default output filename.
// e.g., photo.jpg → photo_2x.jpg, photo_4x.png
func generateUpscaleOutputPath(inputPath string, scale float64) string {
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
