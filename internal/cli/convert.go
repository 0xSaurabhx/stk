package cli

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"syscall"
	"time"

	"github.com/0xsaurabhx/stk/internal/detect"
	"github.com/0xsaurabhx/stk/internal/download"
	"github.com/0xsaurabhx/stk/internal/engine"
	"github.com/0xsaurabhx/stk/internal/platform"
	"github.com/0xsaurabhx/stk/internal/progress"
	"github.com/spf13/cobra"
)

func newConvertCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "convert [input file]",
		Short: "Convert a file from one format to another",
		Long: `Convert video, audio, image, and PDF files.
The tool automatically detects the input format and selects the appropriate engine.

Examples:
  stk convert video.mp4 -o output.avi
  stk convert photo.png -o output.webp
  stk convert document.pdf -o output.jpg
  stk convert audio.wav -o output.mp3`,
		Args: cobra.ExactArgs(1),
		RunE: runConvert,
	}

	cmd.Flags().StringP("output", "o", "", "Output file path (required)")
	cmd.MarkFlagRequired("output")

	return cmd
}

func runConvert(cmd *cobra.Command, args []string) error {
	inputPath := args[0]
	outputPath, _ := cmd.Flags().GetString("output")

	// Validate input file
	if _, err := os.Stat(inputPath); os.IsNotExist(err) {
		return fmt.Errorf("input file not found: %s", inputPath)
	}

	// Detect input format
	inputInfo, err := detect.Detect(inputPath)
	if err != nil {
		return fmt.Errorf("failed to detect input format: %w", err)
	}

	// Determine required engine for output
	outputEngine := detect.GetOutputEngine(outputPath)
	if outputEngine == detect.EngineNone {
		return fmt.Errorf("unsupported output format: %s", filepath.Ext(outputPath))
	}

	// Check if we need multiple engines (e.g., PDF to JPG needs ImageMagick)
	requiredEngines := map[detect.EngineType]bool{
		inputInfo.Engine: true,
		outputEngine:     true,
	}

	// Ensure engines are available
	plat := platform.Current()
	for engType := range requiredEngines {
		if engType == detect.EngineNone {
			continue
		}
		if err := ensureEngine(engType, plat); err != nil {
			return err
		}
	}

	// Set up signal handling for graceful shutdown
	runner := engine.NewRunner()
	defer runner.KillAll()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigChan
		fmt.Fprintf(os.Stderr, "\nReceived interrupt, cleaning up...\n")
		runner.KillAll()
		cancel()
	}()

	// Perform conversion
	start := time.Now()
	fmt.Fprintf(os.Stderr, "Converting %s → %s...\n", inputPath, outputPath)

	var result *engine.ConversionResult

	switch outputEngine {
	case detect.EngineFFmpeg:
		ff := engine.NewFFmpeg()
		ff.SetBinaryPath(resolveBinaryPath("ffmpeg"))
		result, err = ff.Convert(ctx, inputPath, outputPath)
	case detect.EngineImageMagick:
		im := engine.NewImageMagick()
		im.SetBinaryPath(resolveBinaryPath("convert"))
		result, err = im.Convert(ctx, inputPath, outputPath)
	default:
		return fmt.Errorf("no engine available for conversion")
	}

	if err != nil {
		return fmt.Errorf("conversion failed: %w", err)
	}

	duration := time.Since(start)
	fmt.Fprintf(os.Stderr, "✓ %s\n", result)
	fmt.Fprintf(os.Stderr, "  Completed in %v\n", duration.Round(time.Millisecond))

	return nil
}

// ensureEngine checks if an engine is installed, and attempts JIT download if not.
func ensureEngine(engType detect.EngineType, plat platform.Platform) error {
	engineName := string(engType)

	// Check if already installed in system PATH
	switch engType {
	case detect.EngineFFmpeg:
		ff := engine.NewFFmpeg()
		if ff.IsInstalled() {
			return nil
		}
	case detect.EngineImageMagick:
		im := engine.NewImageMagick()
		if im.IsInstalled() {
			return nil
		}
	}

	// Check if we have it cached
	cachePath := getCachedBinaryPath(engineName)
	if _, err := os.Stat(cachePath); err == nil {
		// Found in cache
		setCachedBinaryPath(engineName, cachePath)
		return nil
	}

	// Need to download
	fmt.Fprintf(os.Stderr, "%s not found. Attempting to download...\n", engineName)

	url, err := download.GetDownloadURL(engineName, plat)
	if err != nil {
		return fmt.Errorf("cannot download %s: %w", engineName, err)
	}

	// Download with progress
	eng, err := download.GetEngine(engineName)
	if err != nil {
		return err
	}

	destDir := filepath.Join(
		homeDir(),
		download.BinaryDir,
		engineName,
		eng.Version,
	)
	binaryPath := filepath.Join(destDir, engineName)
	if plat.OS == "windows" {
		binaryPath += ".exe"
	}

	// Show progress
	if progress.IsTTY() {
		fmt.Fprintf(os.Stderr, "Downloading %s v%s for %s...\n", eng.Name, eng.Version, plat.String())
	} else {
		fmt.Fprintf(os.Stderr, "Downloading %s v%s for %s...\n", eng.Name, eng.Version, plat.String())
	}

	progressCh := make(chan download.DownloadProgress, 10)

	// Create context for download
	downloadCtx := context.Background()

	// Start download in background
	downloadErrCh := make(chan error, 1)
	go func() {
		downloadErrCh <- download.Download(downloadCtx, url, binaryPath, progressCh)
	}()

	// Show progress until done
	lastUpdate := time.Now()
	for {
		select {
		case p := <-progressCh:
			if time.Since(lastUpdate) > 500*time.Millisecond {
				if p.Total > 0 {
					pct := float64(p.BytesRead) / float64(p.Total) * 100
					fmt.Fprintf(os.Stderr, "\r  Downloading: %.1f%% (%s / %s)",
						pct,
						formatBytes(p.BytesRead),
						formatBytes(p.Total),
					)
				} else {
					fmt.Fprintf(os.Stderr, "\r  Downloading: %s", formatBytes(p.BytesRead))
				}
				lastUpdate = time.Now()
			}
		case dlErr := <-downloadErrCh:
			fmt.Fprintln(os.Stderr) // newline after progress
			if dlErr != nil {
				return fmt.Errorf("download failed: %w", dlErr)
			}

			// Verify checksum
			expectedHash, hashErr := download.GetChecksum(engineName, plat)
			if hashErr == nil {
				fmt.Fprintf(os.Stderr, "  Verifying checksum... ")
				if verifyErr := download.VerifyChecksum(binaryPath, expectedHash); verifyErr != nil {
					fmt.Fprintln(os.Stderr, "FAILED")
					os.Remove(binaryPath)
					return fmt.Errorf("checksum verification failed: %w", verifyErr)
				}
				fmt.Fprintln(os.Stderr, "OK")
			}

			fmt.Fprintf(os.Stderr, "  ✓ %s installed successfully\n", eng.Name)
			setCachedBinaryPath(engineName, binaryPath)
			return nil
		}
	}
}

// --- Path helpers ---

// getCachedBinaryPath returns the path to a cached engine binary.
func getCachedBinaryPath(engineName string) string {
	return filepath.Join(homeDir(), download.BinaryDir, engineName, "latest", engineName)
}

// setCachedBinaryPath copies/symlinks a binary to the latest cache location.
func setCachedBinaryPath(engineName, actualPath string) error {
	latestDir := filepath.Join(homeDir(), download.BinaryDir, engineName, "latest")
	if err := os.MkdirAll(latestDir, 0755); err != nil {
		return err
	}

	target := filepath.Join(latestDir, engineName)
	if runtime.GOOS == "windows" {
		target += ".exe"
	}

	// Remove old link/file
	os.Remove(target)

	// Create symlink
	return os.Symlink(actualPath, target)
}

// resolveBinaryPath returns the path for an engine, checking cache first.
func resolveBinaryPath(engineName string) string {
	cached := getCachedBinaryPath(engineName)
	if _, err := os.Stat(cached); err == nil {
		return cached
	}

	// Fall back to PATH
	path, _ := os.Executable()
	_ = path
	// Use exec.LookPath equivalent
	return ""
}

// homeDir returns the user's home directory.
func homeDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		home = "."
	}
	return home
}

// formatBytes formats bytes as a human-readable string.
func formatBytes(b int64) string {
	const unit = 1024
	if b < unit {
		return fmt.Sprintf("%d B", b)
	}
	div, exp := int64(unit), 0
	for n := b / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %ciB", float64(b)/float64(div), "KMGTPE"[exp])
}
