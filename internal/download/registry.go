package download

import (
	"fmt"
	"strings"

	"github.com/0xsaurabhx/stk/internal/platform"
)

// Engine represents a downloadable external engine.
type Engine struct {
	Name      string            // Display name (e.g., "FFmpeg")
	Binary    string            // Binary name (e.g., "ffmpeg")
	Version   string            // Version string
	Mappings  map[string]string // Platform string -> download URL
	Checksums map[string]string // Platform string -> SHA-256 hash
}

// BinaryDir is the base directory for storing downloaded engines.
const BinaryDir = ".stk/engines"

// Engines is the hardcoded registry of supported engines.
// In production, these URLs would point to real GitHub Releases assets.
// The checksums are hardcoded SHA-256 hashes for verification.
var Engines = map[string]*Engine{
	"ffmpeg": {
		Name:    "FFmpeg",
		Binary:  "ffmpeg",
		Version: "6.1.1",
		Mappings: map[string]string{
			"linux-amd64":   "https://github.com/eugeneware/ffmpeg-static/releases/download/b6.0/ffmpeg-linux-x64",
			"darwin-amd64":  "https://github.com/eugeneware/ffmpeg-static/releases/download/b6.0/ffmpeg-osx-x64",
			"darwin-arm64":  "https://github.com/eugeneware/ffmpeg-static/releases/download/b6.0/ffmpeg-osx-arm64",
			"windows-amd64": "https://github.com/eugeneware/ffmpeg-static/releases/download/b6.0/ffmpeg-win32-x64",
		},
		Checksums: map[string]string{
			// NOTE: These are placeholder checksums. Replace with real hashes
			// before production release.
			"linux-amd64":   "PLACEHOLDER_SHA256_LINUX_AMD64",
			"darwin-amd64":  "PLACEHOLDER_SHA256_DARWIN_AMD64",
			"darwin-arm64":  "PLACEHOLDER_SHA256_DARWIN_ARM64",
			"windows-amd64": "PLACEHOLDER_SHA256_WINDOWS_AMD64",
		},
	},
	"imagemagick": {
		Name:    "ImageMagick",
		Binary:  "convert",
		Version: "7.1.1",
		Mappings: map[string]string{
			"linux-amd64":   "https://github.com/0xsaurabhx/stk-deps/releases/download/imagemagick-7.1.1/imagemagick-linux-amd64.tar.xz",
			"darwin-amd64":  "https://github.com/0xsaurabhx/stk-deps/releases/download/imagemagick-7.1.1/imagemagick-darwin-amd64.tar.xz",
			"darwin-arm64":  "https://github.com/0xsaurabhx/stk-deps/releases/download/imagemagick-7.1.1/imagemagick-darwin-arm64.tar.xz",
			"windows-amd64": "https://github.com/0xsaurabhx/stk-deps/releases/download/imagemagick-7.1.1/imagemagick-windows-amd64.zip",
		},
		Checksums: map[string]string{
			"linux-amd64":   "PLACEHOLDER_SHA256_LINUX_AMD64",
			"darwin-amd64":  "PLACEHOLDER_SHA256_DARWIN_AMD64",
			"darwin-arm64":  "PLACEHOLDER_SHA256_DARWIN_ARM64",
			"windows-amd64": "PLACEHOLDER_SHA256_WINDOWS_AMD64",
		},
	},
}

// GetEngine returns the engine registry entry for the given engine name.
func GetEngine(name string) (*Engine, error) {
	engine, ok := Engines[name]
	if !ok {
		return nil, fmt.Errorf("unknown engine: %s", name)
	}
	return engine, nil
}

// GetDownloadURL returns the download URL for the given engine on the current platform.
func GetDownloadURL(engineName string, p platform.Platform) (string, error) {
	engine, err := GetEngine(engineName)
	if err != nil {
		return "", err
	}

	url, ok := engine.Mappings[p.String()]
	if !ok {
		return "", fmt.Errorf("no download available for %s on %s", engineName, p.String())
	}
	return url, nil
}

// GetChecksum returns the expected SHA-256 checksum for the given engine on the current platform.
func GetChecksum(engineName string, p platform.Platform) (string, error) {
	engine, err := GetEngine(engineName)
	if err != nil {
		return "", err
	}

	hash, ok := engine.Checksums[p.String()]
	if !ok {
		return "", fmt.Errorf("no checksum available for %s on %s", engineName, p.String())
	}
	return hash, nil
}

// IsPlaceholderChecksum checks if a checksum is a placeholder (not yet set).
func IsPlaceholderChecksum(hash string) bool {
	return len(hash) == 0 || strings.HasPrefix(hash, "PLACEHOLDER")
}
