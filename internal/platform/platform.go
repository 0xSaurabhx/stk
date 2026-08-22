package platform

import (
	"fmt"
	"runtime"
	"strings"
)

// Platform represents the current OS and architecture.
type Platform struct {
	OS   string // e.g., "linux", "darwin", "windows"
	Arch string // e.g., "amd64", "arm64"
}

// Current returns the current platform.
func Current() Platform {
	return Platform{
		OS:   normalizeOS(runtime.GOOS),
		Arch: normalizeArch(runtime.GOARCH),
	}
}

// String returns a normalized platform string like "linux-amd64".
func (p Platform) String() string {
	return fmt.Sprintf("%s-%s", p.OS, p.Arch)
}

// normalizeOS maps Go's runtime.GOOS to standard binary naming conventions.
func normalizeOS(goos string) string {
	switch strings.ToLower(goos) {
	case "darwin":
		return "darwin"
	case "linux":
		return "linux"
	case "windows":
		return "windows"
	default:
		return goos
	}
}

// normalizeArch maps Go's runtime.GOARCH to standard binary naming conventions.
func normalizeArch(goarch string) string {
	switch strings.ToLower(goarch) {
	case "amd64", "x86_64":
		return "amd64"
	case "arm64", "aarch64":
		return "arm64"
	case "386", "i386", "i686":
		return "386"
	case "arm", "armv7l":
		return "arm"
	default:
		return goarch
	}
}

// IsSupported checks if the current platform is supported by STK.
func (p Platform) IsSupported() bool {
	supported := map[string]bool{
		"linux-amd64":   true,
		"darwin-amd64":  true,
		"darwin-arm64":  true,
		"windows-amd64": true,
	}
	return supported[p.String()]
}

// ArchiveExtension returns the archive file extension for the current OS.
func (p Platform) ArchiveExtension() string {
	if p.OS == "windows" {
		return ".zip"
	}
	return ".tar.xz"
}

// BinaryName returns the engine binary name for the current OS.
func (p Platform) BinaryName(engine string) string {
	if p.OS == "windows" {
		return engine + ".exe"
	}
	return engine
}
