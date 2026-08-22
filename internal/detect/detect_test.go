package detect

import (
	"os"
	"path/filepath"
	"testing"
)

// --- bytesStartsWith tests ---

func TestBytesStartsWith(t *testing.T) {
	tests := []struct {
		name   string
		b      []byte
		prefix []byte
		want   bool
	}{
		{"exact match", []byte{0xFF, 0xD8, 0xFF}, []byte{0xFF, 0xD8, 0xFF}, true},
		{"longer buffer", []byte{0xFF, 0xD8, 0xFF, 0xE0}, []byte{0xFF, 0xD8, 0xFF}, true},
		{"shorter buffer", []byte{0xFF, 0xD8}, []byte{0xFF, 0xD8, 0xFF}, false},
		{"empty prefix", []byte{0xFF}, []byte{}, true},
		{"empty both", []byte{}, []byte{}, true},
		{"no match", []byte{0x00, 0x00, 0x00}, []byte{0xFF, 0xD8, 0xFF}, false},
		{"single byte match", []byte{0x42, 0x4D, 0x00}, []byte{0x42, 0x4D}, true},
		{"single byte mismatch", []byte{0x42, 0x00, 0x00}, []byte{0x42, 0x4D}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := bytesStartsWith(tt.b, tt.prefix)
			if got != tt.want {
				t.Errorf("bytesStartsWith(%v, %v) = %v, want %v", tt.b, tt.prefix, got, tt.want)
			}
		})
	}
}

// --- Magic byte detection tests ---

// writeTestFile creates a temporary file with the given content.
func writeTestFile(t *testing.T, name string, content []byte) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, content, 0644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}
	return path
}

func TestDetectPNG(t *testing.T) {
	// PNG magic bytes: 89 50 4E 47 0D 0A 1A 0A
	png := []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A, 0x00, 0x00}
	path := writeTestFile(t, "test.png", png)

	info, err := Detect(path)
	if err != nil {
		t.Fatalf("Detect() error = %v", err)
	}
	if info.MIMEType != "image/png" {
		t.Errorf("MIMEType = %q, want %q", info.MIMEType, "image/png")
	}
	if info.Engine != EngineImageMagick {
		t.Errorf("Engine = %q, want %q", info.Engine, EngineImageMagick)
	}
	if !info.IsBinary {
		t.Error("IsBinary = false, want true")
	}
}

func TestDetectJPEG(t *testing.T) {
	// JPEG magic bytes: FF D8 FF
	jpeg := []byte{0xFF, 0xD8, 0xFF, 0xE0, 0x00, 0x10}
	path := writeTestFile(t, "test.jpg", jpeg)

	info, err := Detect(path)
	if err != nil {
		t.Fatalf("Detect() error = %v", err)
	}
	if info.MIMEType != "image/jpeg" {
		t.Errorf("MIMEType = %q, want %q", info.MIMEType, "image/jpeg")
	}
	if info.Engine != EngineImageMagick {
		t.Errorf("Engine = %q, want %q", info.Engine, EngineImageMagick)
	}
}

func TestDetectGIF(t *testing.T) {
	// GIF magic bytes: GIF8
	gif := []byte{0x47, 0x49, 0x46, 0x38, 0x39, 0x61, 0x00, 0x00}
	path := writeTestFile(t, "test.gif", gif)

	info, err := Detect(path)
	if err != nil {
		t.Fatalf("Detect() error = %v", err)
	}
	if info.MIMEType != "image/gif" {
		t.Errorf("MIMEType = %q, want %q", info.MIMEType, "image/gif")
	}
}

func TestDetectBMP(t *testing.T) {
	// BMP magic bytes: 42 4D
	bmp := []byte{0x42, 0x4D, 0x36, 0x00, 0x00, 0x00}
	path := writeTestFile(t, "test.bmp", bmp)

	info, err := Detect(path)
	if err != nil {
		t.Fatalf("Detect() error = %v", err)
	}
	if info.MIMEType != "image/bmp" {
		t.Errorf("MIMEType = %q, want %q", info.MIMEType, "image/bmp")
	}
}

func TestDetectPDF(t *testing.T) {
	// PDF magic bytes: %PDF
	pdf := []byte{0x25, 0x50, 0x44, 0x46, 0x2D, 0x31, 0x2E, 0x37}
	path := writeTestFile(t, "test.pdf", pdf)

	info, err := Detect(path)
	if err != nil {
		t.Fatalf("Detect() error = %v", err)
	}
	if info.MIMEType != "application/pdf" {
		t.Errorf("MIMEType = %q, want %q", info.MIMEType, "application/pdf")
	}
	if info.Engine != EngineImageMagick {
		t.Errorf("Engine = %q, want %q", info.Engine, EngineImageMagick)
	}
}

func TestDetectMP4(t *testing.T) {
	// MP4 magic bytes: ftyp
	mp4 := []byte{0x00, 0x00, 0x00, 0x18, 0x66, 0x74, 0x79, 0x70, 0x69, 0x73, 0x6F, 0x6D}
	path := writeTestFile(t, "test.mp4", mp4)

	info, err := Detect(path)
	if err != nil {
		t.Fatalf("Detect() error = %v", err)
	}
	if info.MIMEType != "video/mp4" {
		t.Errorf("MIMEType = %q, want %q", info.MIMEType, "video/mp4")
	}
	if info.Engine != EngineFFmpeg {
		t.Errorf("Engine = %q, want %q", info.Engine, EngineFFmpeg)
	}
}

func TestDetectMKV(t *testing.T) {
	// MKV/WebM magic bytes: 1A 45 DF A3
	mkv := []byte{0x1A, 0x45, 0xDF, 0xA3, 0x01, 0x00, 0x00, 0x00}
	path := writeTestFile(t, "test.mkv", mkv)

	info, err := Detect(path)
	if err != nil {
		t.Fatalf("Detect() error = %v", err)
	}
	if info.MIMEType != "video/x-matroska" {
		t.Errorf("MIMEType = %q, want %q", info.MIMEType, "video/x-matroska")
	}
	if info.Engine != EngineFFmpeg {
		t.Errorf("Engine = %q, want %q", info.Engine, EngineFFmpeg)
	}
}

func TestDetectMP3(t *testing.T) {
	// MP3 ID3 magic bytes: ID3
	mp3 := []byte{0x49, 0x44, 0x33, 0x04, 0x00, 0x00, 0x00, 0x00}
	path := writeTestFile(t, "test.mp3", mp3)

	info, err := Detect(path)
	if err != nil {
		t.Fatalf("Detect() error = %v", err)
	}
	if info.MIMEType != "audio/mpeg" {
		t.Errorf("MIMEType = %q, want %q", info.MIMEType, "audio/mpeg")
	}
	if info.Engine != EngineFFmpeg {
		t.Errorf("Engine = %q, want %q", info.Engine, EngineFFmpeg)
	}
}

func TestDetectMP3Sync(t *testing.T) {
	// MP3 sync magic bytes: FF FB
	mp3 := []byte{0xFF, 0xFB, 0x90, 0x00, 0x00, 0x00}
	path := writeTestFile(t, "test_sync.mp3", mp3)

	info, err := Detect(path)
	if err != nil {
		t.Fatalf("Detect() error = %v", err)
	}
	if info.MIMEType != "audio/mpeg" {
		t.Errorf("MIMEType = %q, want %q", info.MIMEType, "audio/mpeg")
	}
}

func TestDetectFLAC(t *testing.T) {
	// FLAC magic bytes: fLaC
	flac := []byte{0x66, 0x4C, 0x61, 0x43, 0x00, 0x00, 0x00, 0x22}
	path := writeTestFile(t, "test.flac", flac)

	info, err := Detect(path)
	if err != nil {
		t.Fatalf("Detect() error = %v", err)
	}
	if info.MIMEType != "audio/flac" {
		t.Errorf("MIMEType = %q, want %q", info.MIMEType, "audio/flac")
	}
	if info.Engine != EngineFFmpeg {
		t.Errorf("Engine = %q, want %q", info.Engine, EngineFFmpeg)
	}
}

func TestDetectSVG(t *testing.T) {
	// SVG (XML header)
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="100"></svg>`)
	path := writeTestFile(t, "test.svg", svg)

	info, err := Detect(path)
	if err != nil {
		t.Fatalf("Detect() error = %v", err)
	}
	if info.MIMEType != "image/svg+xml" {
		t.Errorf("MIMEType = %q, want %q", info.MIMEType, "image/svg+xml")
	}
}

func TestDetectOGG(t *testing.T) {
	// OGG magic bytes: OggS
	ogg := []byte{0x4F, 0x67, 0x67, 0x53, 0x00, 0x02, 0x00, 0x00}
	path := writeTestFile(t, "test.ogg", ogg)

	info, err := Detect(path)
	if err != nil {
		t.Fatalf("Detect() error = %v", err)
	}
	if info.MIMEType != "audio/ogg" {
		t.Errorf("MIMEType = %q, want %q", info.MIMEType, "audio/ogg")
	}
	if info.Engine != EngineFFmpeg {
		t.Errorf("Engine = %q, want %q", info.Engine, EngineFFmpeg)
	}
}

func TestDetectTinyFile(t *testing.T) {
	// File with fewer bytes than the magic prefix should not panic
	data := []byte{0xFF, 0xD8} // Only 2 bytes, JPEG prefix needs 3
	path := writeTestFile(t, "tiny.jpg", data)

	// Should fall through to extension detection
	info, err := Detect(path)
	if err != nil {
		t.Fatalf("Detect() error = %v", err)
	}
	if info.MIMEType != "image/jpg" {
		t.Errorf("MIMEType = %q, want %q (extension fallback)", info.MIMEType, "image/jpg")
	}
}

func TestDetectEmptyFile(t *testing.T) {
	path := writeTestFile(t, "empty.bin", []byte{})

	_, err := Detect(path)
	// Empty file has no magic bytes and no recognized extension
	if err == nil {
		t.Error("Detect() on empty .bin should return error")
	}
}

func TestDetectNonexistentFile(t *testing.T) {
	_, err := Detect("/nonexistent/path/file.mp4")
	if err == nil {
		t.Error("Detect() on nonexistent file should return error")
	}
}

// --- Extension fallback tests ---

func TestDetectByExtension(t *testing.T) {
	tests := []struct {
		filename string
		wantMIME string
		wantEng  EngineType
	}{
		{"video.mp4", "video/mp4", EngineFFmpeg},
		{"video.mkv", "video/mkv", EngineFFmpeg},
		{"video.avi", "video/avi", EngineFFmpeg},
		{"video.mov", "video/mov", EngineFFmpeg},
		{"video.webm", "video/webm", EngineFFmpeg},
		{"video.flv", "video/flv", EngineFFmpeg},
		{"video.wmv", "video/wmv", EngineFFmpeg},
		{"audio.mp3", "audio/mp3", EngineFFmpeg},
		{"audio.wav", "audio/wav", EngineFFmpeg},
		{"audio.flac", "audio/flac", EngineFFmpeg},
		{"audio.aac", "audio/aac", EngineFFmpeg},
		{"audio.ogg", "audio/ogg", EngineFFmpeg},
		{"audio.m4a", "audio/m4a", EngineFFmpeg},
		{"audio.opus", "audio/opus", EngineFFmpeg},
		{"image.jpg", "image/jpg", EngineImageMagick},
		{"image.jpeg", "image/jpeg", EngineImageMagick},
		{"image.png", "image/png", EngineImageMagick},
		{"image.gif", "image/gif", EngineImageMagick},
		{"image.webp", "image/webp", EngineImageMagick},
		{"image.bmp", "image/bmp", EngineImageMagick},
		{"image.tiff", "image/tiff", EngineImageMagick},
		{"image.svg", "image/svg", EngineImageMagick},
		{"image.psd", "image/psd", EngineImageMagick},
		{"doc.pdf", "application/pdf", EngineImageMagick},
		{"notes.txt", "text/plain", EngineNone},
		{"readme.md", "text/plain", EngineNone},
		{"config.json", "text/plain", EngineNone},
		{"data.yaml", "text/plain", EngineNone},
		{"style.css", "", EngineNone}, // CSS is not handled — should error
	}

	for _, tt := range tests {
		t.Run(tt.filename, func(t *testing.T) {
			path := writeTestFile(t, tt.filename, []byte{0x00, 0x00, 0x00, 0x01})

			info, err := Detect(path)
			if tt.wantMIME == "" {
				// Expect an error for unsupported formats
				if err == nil {
					t.Errorf("Detect() for %s: expected error, got nil", tt.filename)
				}
				return
			}
			if err != nil {
				t.Fatalf("Detect() error = %v", err)
			}
			if info.MIMEType != tt.wantMIME {
				t.Errorf("MIMEType = %q, want %q", info.MIMEType, tt.wantMIME)
			}
			if info.Engine != tt.wantEng {
				t.Errorf("Engine = %q, want %q", info.Engine, tt.wantEng)
			}
		})
	}
}

func TestDetectUnsupportedExtension(t *testing.T) {
	path := writeTestFile(t, "archive.zip", []byte{0x50, 0x4B, 0x03, 0x04})

	_, err := Detect(path)
	if err == nil {
		t.Error("Detect() for .zip should return error (unsupported)")
	}
}

// --- GetOutputEngine tests ---

func TestGetOutputEngine(t *testing.T) {
	tests := []struct {
		path string
		want EngineType
	}{
		// Video
		{"output.mp4", EngineFFmpeg},
		{"output.mkv", EngineFFmpeg},
		{"output.avi", EngineFFmpeg},
		{"output.mov", EngineFFmpeg},
		{"output.webm", EngineFFmpeg},
		{"output.flv", EngineFFmpeg},
		{"output.wmv", EngineFFmpeg},
		{"output.m4v", EngineFFmpeg},
		{"output.3gp", EngineFFmpeg},
		// Audio
		{"output.mp3", EngineFFmpeg},
		{"output.wav", EngineFFmpeg},
		{"output.flac", EngineFFmpeg},
		{"output.aac", EngineFFmpeg},
		{"output.ogg", EngineFFmpeg},
		{"output.wma", EngineFFmpeg},
		{"output.m4a", EngineFFmpeg},
		{"output.opus", EngineFFmpeg},
		// Image
		{"output.jpg", EngineImageMagick},
		{"output.jpeg", EngineImageMagick},
		{"output.png", EngineImageMagick},
		{"output.gif", EngineImageMagick},
		{"output.webp", EngineImageMagick},
		{"output.bmp", EngineImageMagick},
		{"output.tiff", EngineImageMagick},
		{"output.svg", EngineImageMagick},
		{"output.ico", EngineImageMagick},
		{"output.psd", EngineImageMagick},
		// PDF
		{"output.pdf", EngineImageMagick},
		// Unsupported
		{"output.txt", EngineNone},
		{"output.unknown", EngineNone},
		{"output", EngineNone},
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			got := GetOutputEngine(tt.path)
			if got != tt.want {
				t.Errorf("GetOutputEngine(%q) = %q, want %q", tt.path, got, tt.want)
			}
		})
	}
}

func TestGetOutputEngineCaseInsensitive(t *testing.T) {
	// Uppercase extensions should still be detected
	got := GetOutputEngine("output.MP4")
	if got != EngineFFmpeg {
		t.Errorf("GetOutputEngine(%q) = %q, want %q", "output.MP4", got, EngineFFmpeg)
	}
}

// --- Integration test: magic bytes take priority over extension ---

func TestDetectMagicBytesPriorityOverExtension(t *testing.T) {
	// A file named .mp4 but with PNG magic bytes should detect as PNG
	png := []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A, 0x00, 0x00}
	path := writeTestFile(t, "sneaky.mp4", png)

	info, err := Detect(path)
	if err != nil {
		t.Fatalf("Detect() error = %v", err)
	}
	if info.MIMEType != "image/png" {
		t.Errorf("MIMEType = %q, want %q (magic bytes should win over extension)", info.MIMEType, "image/png")
	}
}
