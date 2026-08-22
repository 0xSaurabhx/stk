package platform

import (
	"runtime"
	"testing"
)

// --- normalizeOS tests ---

func TestNormalizeOS(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"linux", "linux"},
		{"Linux", "linux"},
		{"LINUX", "linux"},
		{"darwin", "darwin"},
		{"Darwin", "darwin"},
		{"DARWIN", "darwin"},
		{"windows", "windows"},
		{"Windows", "windows"},
		{"WINDOWS", "windows"},
		{"freebsd", "freebsd"},
		{"unknown", "unknown"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := normalizeOS(tt.input)
			if got != tt.want {
				t.Errorf("normalizeOS(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

// --- normalizeArch tests ---

func TestNormalizeArch(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"amd64", "amd64"},
		{"AMD64", "amd64"},
		{"x86_64", "amd64"},
		{"X86_64", "amd64"},
		{"arm64", "arm64"},
		{"ARM64", "arm64"},
		{"aarch64", "arm64"},
		{"AARCH64", "arm64"},
		{"386", "386"},
		{"i386", "386"},
		{"i686", "386"},
		{"arm", "arm"},
		{"armv7l", "arm"},
		{"riscv64", "riscv64"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := normalizeArch(tt.input)
			if got != tt.want {
				t.Errorf("normalizeArch(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

// --- Platform.String() tests ---

func TestPlatformString(t *testing.T) {
	tests := []struct {
		name string
		p    Platform
		want string
	}{
		{"linux-amd64", Platform{OS: "linux", Arch: "amd64"}, "linux-amd64"},
		{"darwin-arm64", Platform{OS: "darwin", Arch: "arm64"}, "darwin-arm64"},
		{"windows-amd64", Platform{OS: "windows", Arch: "amd64"}, "windows-amd64"},
		{"linux-arm", Platform{OS: "linux", Arch: "arm"}, "linux-arm"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.p.String()
			if got != tt.want {
				t.Errorf("Platform.String() = %q, want %q", got, tt.want)
			}
		})
	}
}

// --- Platform.IsSupported() tests ---

func TestPlatformIsSupported(t *testing.T) {
	tests := []struct {
		name string
		p    Platform
		want bool
	}{
		{"linux-amd64", Platform{OS: "linux", Arch: "amd64"}, true},
		{"darwin-amd64", Platform{OS: "darwin", Arch: "amd64"}, true},
		{"darwin-arm64", Platform{OS: "darwin", Arch: "arm64"}, true},
		{"windows-amd64", Platform{OS: "windows", Arch: "amd64"}, true},
		{"linux-arm64", Platform{OS: "linux", Arch: "arm64"}, false},
		{"linux-arm", Platform{OS: "linux", Arch: "arm"}, false},
		{"windows-arm64", Platform{OS: "windows", Arch: "arm64"}, false},
		{"freebsd-amd64", Platform{OS: "freebsd", Arch: "amd64"}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.p.IsSupported()
			if got != tt.want {
				t.Errorf("Platform{%q, %q}.IsSupported() = %v, want %v",
					tt.p.OS, tt.p.Arch, got, tt.want)
			}
		})
	}
}

// --- Platform.ArchiveExtension() tests ---

func TestPlatformArchiveExtension(t *testing.T) {
	tests := []struct {
		name string
		p    Platform
		want string
	}{
		{"linux", Platform{OS: "linux", Arch: "amd64"}, ".tar.xz"},
		{"darwin", Platform{OS: "darwin", Arch: "arm64"}, ".tar.xz"},
		{"windows", Platform{OS: "windows", Arch: "amd64"}, ".zip"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.p.ArchiveExtension()
			if got != tt.want {
				t.Errorf("ArchiveExtension() = %q, want %q", got, tt.want)
			}
		})
	}
}

// --- Platform.BinaryName() tests ---

func TestPlatformBinaryName(t *testing.T) {
	tests := []struct {
		name     string
		p        Platform
		engine   string
		wantName string
	}{
		{"linux ffmpeg", Platform{OS: "linux", Arch: "amd64"}, "ffmpeg", "ffmpeg"},
		{"darwin convert", Platform{OS: "darwin", Arch: "arm64"}, "convert", "convert"},
		{"windows ffmpeg", Platform{OS: "windows", Arch: "amd64"}, "ffmpeg", "ffmpeg.exe"},
		{"windows convert", Platform{OS: "windows", Arch: "amd64"}, "convert", "convert.exe"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.p.BinaryName(tt.engine)
			if got != tt.wantName {
				t.Errorf("BinaryName(%q) = %q, want %q", tt.engine, got, tt.wantName)
			}
		})
	}
}

// --- Current() integration test ---

func TestCurrent(t *testing.T) {
	p := Current()

	// Verify Current() returns values from runtime
	if p.OS != runtime.GOOS {
		t.Errorf("Current().OS = %q, want %q (runtime.GOOS)", p.OS, runtime.GOOS)
	}
	if p.Arch != runtime.GOARCH {
		t.Errorf("Current().Arch = %q, want %q (runtime.GOARCH)", p.Arch, runtime.GOARCH)
	}

	// Current platform should always be supported
	if !p.IsSupported() {
		t.Errorf("Current platform %s should be supported", p.String())
	}
}

// --- Round-trip test: normalize -> String -> parse ---

func TestNormalizeRoundTrip(t *testing.T) {
	inputs := []struct {
		os   string
		arch string
	}{
		{"linux", "amd64"},
		{"darwin", "arm64"},
		{"windows", "amd64"},
	}

	for _, in := range inputs {
		p := Platform{
			OS:   normalizeOS(in.os),
			Arch: normalizeArch(in.arch),
		}
		s := p.String()

		// Re-parse
		expected := in.os + "-" + in.arch
		if s != expected {
			t.Errorf("Round-trip: normalizeOS(%q) + normalizeArch(%q) -> String() = %q, want %q",
				in.os, in.arch, s, expected)
		}
	}
}
