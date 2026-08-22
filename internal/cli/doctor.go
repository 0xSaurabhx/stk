package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/0xsaurabhx/stk/internal/detect"
	"github.com/0xsaurabhx/stk/internal/download"
	"github.com/0xsaurabhx/stk/internal/engine"
	"github.com/0xsaurabhx/stk/internal/platform"
	"github.com/spf13/cobra"
)

func newDoctorCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "doctor",
		Short: "Check dependency status and installation health",
		Long: `Diagnose the current installation and check for required dependencies.
This command shows which conversion engines are installed and provides
installation instructions for missing ones.`,
		RunE: runDoctor,
	}
}

func runDoctor(cmd *cobra.Command, args []string) error {
	plat := platform.Current()

	fmt.Println("STK Doctor")
	fmt.Println("==========")
	fmt.Printf("Platform: %s\n", plat.String())
	fmt.Printf("Go version: %s\n", runtime.Version())
	fmt.Println()

	// Check each engine
	engines := []struct {
		name   string
		engine engine.Engine
	}{
		{"FFmpeg", engine.NewFFmpeg()},
		{"ImageMagick", engine.NewImageMagick()},
	}

	allOK := true

	for _, e := range engines {
		fmt.Printf("Checking %s...\n", e.name)

		if e.engine.IsInstalled() {
			path := e.engine.BinaryPath()
			fmt.Printf("  ✓ %s is installed\n", e.name)
			fmt.Printf("    Path: %s\n", path)

			// Try to get version
			if ff, ok := e.engine.(*engine.FFmpeg); ok {
				if ver, err := ff.Version(); err == nil {
					fmt.Printf("    Version: %s\n", ver)
				}
			}
			if im, ok := e.engine.(*engine.ImageMagick); ok {
				if ver, err := im.Version(); err == nil {
					fmt.Printf("    Version: %s\n", ver)
				}
			}
		} else {
			fmt.Printf("  ✗ %s is NOT installed\n", e.name)
			allOK = false

			// Check if we have a cached version
			cachedPath := filepath.Join(
				homeDir(),
				download.BinaryDir,
				string(detectEngineType(e.name)),
				"latest",
			)
			if _, err := os.Stat(cachedPath); err == nil {
				fmt.Printf("    Found cached version in %s\n", cachedPath)
			} else {
				// Show installation instructions
				printInstallInstructions(e.name, plat)
			}
		}
		fmt.Println()
	}

	// Check platform support
	fmt.Println("Platform Support")
	fmt.Println("----------------")
	if plat.IsSupported() {
		fmt.Printf("  ✓ %s is supported\n", plat.String())
	} else {
		fmt.Printf("  ✗ %s is NOT supported\n", plat.String())
		fmt.Println("  Supported platforms:")
		fmt.Println("    - linux-amd64")
		fmt.Println("    - darwin-amd64")
		fmt.Println("    - darwin-arm64")
		fmt.Println("    - windows-amd64")
	}
	fmt.Println()

	// Check cache directory
	cacheDir := filepath.Join(homeDir(), download.BinaryDir)
	fmt.Println("Cache")
	fmt.Println("-----")
	if info, err := os.Stat(cacheDir); err == nil && info.IsDir() {
		fmt.Printf("  Cache directory: %s\n", cacheDir)

		// List cached engines
		entries, err := os.ReadDir(cacheDir)
		if err == nil && len(entries) > 0 {
			for _, entry := range entries {
				if entry.IsDir() {
					fmt.Printf("    - %s\n", entry.Name())
				}
			}
		} else {
			fmt.Println("    (empty)")
		}
	} else {
		fmt.Printf("  Cache directory: not created yet\n")
	}
	fmt.Println()

	// Summary
	if allOK {
		fmt.Println("✓ All dependencies are installed and ready.")
	} else {
		fmt.Println("✗ Some dependencies are missing. Install them manually or let stk download them automatically when you run a conversion.")
	}

	return nil
}

// detectEngineType maps display name to engine type string.
func detectEngineType(name string) detect.EngineType {
	switch strings.ToLower(name) {
	case "ffmpeg":
		return detect.EngineFFmpeg
	case "imagemagick":
		return detect.EngineImageMagick
	default:
		return detect.EngineNone
	}
}

// printInstallInstructions shows manual installation steps.
func printInstallInstructions(engineName string, plat platform.Platform) {
	switch strings.ToLower(engineName) {
	case "ffmpeg":
		fmt.Println("    Installation:")
		switch plat.OS {
		case "linux":
			fmt.Println("      sudo apt install ffmpeg          # Debian/Ubuntu")
			fmt.Println("      sudo dnf install ffmpeg          # Fedora")
			fmt.Println("      sudo pacman -S ffmpeg            # Arch")
		case "darwin":
			fmt.Println("      brew install ffmpeg              # Homebrew")
		case "windows":
			fmt.Println("      winget install ffmpeg            # Winget")
			fmt.Println("      choco install ffmpeg             # Chocolatey")
		}
	case "imagemagick":
		fmt.Println("    Installation:")
		switch plat.OS {
		case "linux":
			fmt.Println("      sudo apt install imagemagick      # Debian/Ubuntu")
			fmt.Println("      sudo dnf install ImageMagick      # Fedora")
			fmt.Println("      sudo pacman -S imagemagick        # Arch")
		case "darwin":
			fmt.Println("      brew install imagemagick          # Homebrew")
		case "windows":
			fmt.Println("      winget install ImageMagick        # Winget")
			fmt.Println("      choco install imagemagick         # Chocolatey")
		}
	}
}
