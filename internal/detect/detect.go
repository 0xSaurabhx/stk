package detect

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// EngineType represents which external engine is needed for conversion.
type EngineType string

const (
	EngineFFmpeg      EngineType = "ffmpeg"
	EngineImageMagick EngineType = "imagemagick"
	EngineNone        EngineType = ""
)

// FormatInfo contains detected format information.
type FormatInfo struct {
	MIMEType string     // Detected MIME type
	Engine   EngineType // Required engine
	IsBinary bool       // Whether the file is a binary format
}

// mimePrefixes maps magic byte prefixes to MIME types and required engines.
type mimePrefix struct {
	Magic  []byte
	MIME   string
	Engine EngineType
}

// Known MIME prefixes ordered by specificity (longest magic bytes first).
var mimePrefixes = []mimePrefix{
	// PDF
	{[]byte{0x25, 0x50, 0x44, 0x46}, "application/pdf", EngineImageMagick},

	// Images
	{[]byte{0x89, 0x50, 0x4E, 0x47}, "image/png", EngineImageMagick},                 // PNG
	{[]byte{0xFF, 0xD8, 0xFF}, "image/jpeg", EngineImageMagick},                      // JPEG
	{[]byte{0x47, 0x49, 0x46, 0x38}, "image/gif", EngineImageMagick},                 // GIF
	{[]byte{0x52, 0x49, 0x46, 0x46}, "image/webp", EngineImageMagick},                // WEBP (RIFF container)
	{[]byte{0x42, 0x4D}, "image/bmp", EngineImageMagick},                             // BMP
	{[]byte{0x49, 0x49, 0x2A, 0x00}, "image/tiff", EngineImageMagick},                // TIFF (little-endian)
	{[]byte{0x4D, 0x4D, 0x00, 0x2A}, "image/tiff", EngineImageMagick},                // TIFF (big-endian)
	{[]byte{0x38, 0x42, 0x50, 0x53}, "image/vnd.adobe.photoshop", EngineImageMagick}, // PSD
	{[]byte{0x00, 0x00, 0x01, 0x00}, "image/vnd.microsoft.icon", EngineImageMagick},  // ICO

	// SVG (text-based, but XML header)
	{[]byte{0x3C, 0x3F, 0x78, 0x6D, 0x6C}, "image/svg+xml", EngineImageMagick}, // <?xml
	{[]byte{0x3C, 0x73, 0x76, 0x67}, "image/svg+xml", EngineImageMagick},       // <svg

	// Video/Audio
	{[]byte{0x1A, 0x45, 0xDF, 0xA3}, "video/x-matroska", EngineFFmpeg}, // MKV/WebM
	{[]byte{0x52, 0x49, 0x46, 0x46}, "video/avi", EngineFFmpeg},        // AVI (RIFF)
	{[]byte{0x66, 0x74, 0x79, 0x70}, "video/mp4", EngineFFmpeg},        // MP4/MOV (ftyp)
	{[]byte{0x4F, 0x67, 0x67, 0x53}, "audio/ogg", EngineFFmpeg},        // OGG
	{[]byte{0x49, 0x44, 0x33}, "audio/mpeg", EngineFFmpeg},             // MP3 (ID3)
	{[]byte{0xFF, 0xFB}, "audio/mpeg", EngineFFmpeg},                   // MP3 (sync)
	{[]byte{0xFF, 0xF1}, "audio/aac", EngineFFmpeg},                    // AAC
	{[]byte{0xFF, 0xF9}, "audio/aac", EngineFFmpeg},                    // AAC

	// FLAC
	{[]byte{0x66, 0x4C, 0x61, 0x43}, "audio/flac", EngineFFmpeg}, // fLaC
}

// Detect reads the file header and determines the format and required engine.
func Detect(filePath string) (*FormatInfo, error) {
	f, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("cannot open file: %w", err)
	}
	defer f.Close()

	// Read first 512 bytes for magic byte detection
	buf := make([]byte, 512)
	n, err := f.Read(buf)
	if err != nil && n == 0 {
		return nil, fmt.Errorf("cannot read file header: %w", err)
	}
	buf = buf[:n]

	// Check magic byte prefixes
	for _, prefix := range mimePrefixes {
		if len(buf) >= len(prefix.Magic) && bytesStartsWith(buf, prefix.Magic) {
			return &FormatInfo{
				MIMEType: prefix.MIME,
				Engine:   prefix.Engine,
				IsBinary: true,
			}, nil
		}
	}

	// Fallback: check extension for known types
	return detectByExtension(filePath)
}

// detectByExtension provides fallback detection using file extensions.
func detectByExtension(filePath string) (*FormatInfo, error) {
	ext := strings.ToLower(filepath.Ext(filePath))

	switch ext {
	// Video
	case ".mp4", ".mkv", ".avi", ".mov", ".webm", ".flv", ".wmv", ".m4v", ".3gp":
		return &FormatInfo{MIMEType: "video/" + ext[1:], Engine: EngineFFmpeg, IsBinary: true}, nil
	// Audio
	case ".mp3", ".wav", ".flac", ".aac", ".ogg", ".wma", ".m4a", ".opus":
		return &FormatInfo{MIMEType: "audio/" + ext[1:], Engine: EngineFFmpeg, IsBinary: true}, nil
	// Image
	case ".jpg", ".jpeg", ".png", ".gif", ".webp", ".bmp", ".tiff", ".tif", ".svg", ".ico", ".psd":
		return &FormatInfo{MIMEType: "image/" + ext[1:], Engine: EngineImageMagick, IsBinary: true}, nil
	// PDF
	case ".pdf":
		return &FormatInfo{MIMEType: "application/pdf", Engine: EngineImageMagick, IsBinary: true}, nil
	// Text-based formats
	case ".txt", ".md", ".json", ".yaml", ".yml", ".xml", ".csv":
		return &FormatInfo{MIMEType: "text/plain", Engine: EngineNone, IsBinary: false}, nil
	default:
		return nil, fmt.Errorf("unsupported file format: %s (no magic bytes matched)", ext)
	}
}

// bytesStartsWith checks if b starts with prefix.
func bytesStartsWith(b, prefix []byte) bool {
	if len(b) < len(prefix) {
		return false
	}
	for i := range prefix {
		if b[i] != prefix[i] {
			return false
		}
	}
	return true
}

// GetOutputEngine determines which engine is needed for an output format.
func GetOutputEngine(outputPath string) EngineType {
	ext := strings.ToLower(filepath.Ext(outputPath))

	switch ext {
	case ".mp4", ".mkv", ".avi", ".mov", ".webm", ".flv", ".wmv", ".m4v", ".3gp",
		".mp3", ".wav", ".flac", ".aac", ".ogg", ".wma", ".m4a", ".opus":
		return EngineFFmpeg
	case ".jpg", ".jpeg", ".png", ".gif", ".webp", ".bmp", ".tiff", ".tif",
		".svg", ".ico", ".psd", ".pdf":
		return EngineImageMagick
	default:
		return EngineNone
	}
}
