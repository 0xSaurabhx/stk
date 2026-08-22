package download

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/0xsaurabhx/stk/internal/platform"
)

// Extract extracts an archive to the destination directory.
func Extract(archivePath, destDir string, plat platform.Platform) error {
	ext := strings.ToLower(filepath.Ext(archivePath))

	switch {
	case ext == ".zip":
		return extractZip(archivePath, destDir)
	case ext == ".xz" && strings.HasSuffix(strings.ToLower(archivePath), ".tar.xz"):
		return extractTarXZ(archivePath, destDir)
	case ext == ".gz" && strings.HasSuffix(strings.ToLower(archivePath), ".tar.gz"):
		return extractTarGz(archivePath, destDir)
	case ext == ".gz":
		return extractTarGz(archivePath, destDir)
	case ext == "" || ext == ".tar":
		return extractTar(archivePath, destDir)
	default:
		// If it's not an archive, just copy the binary
		return copyBinary(archivePath, destDir, plat)
	}
}

// copyBinary copies a single binary file to the destination directory.
func copyBinary(src, destDir string, plat platform.Platform) error {
	if err := os.MkdirAll(destDir, 0755); err != nil {
		return fmt.Errorf("failed to create destination directory: %w", err)
	}

	// For FFmpeg static builds, the binary is often the file itself
	binaryName := filepath.Base(src)
	destPath := filepath.Join(destDir, binaryName)

	srcFile, err := os.Open(src)
	if err != nil {
		return fmt.Errorf("failed to open source binary: %w", err)
	}
	defer srcFile.Close()

	destFile, err := os.Create(destPath)
	if err != nil {
		return fmt.Errorf("failed to create destination file: %w", err)
	}
	defer destFile.Close()

	if _, err := io.Copy(destFile, srcFile); err != nil {
		return fmt.Errorf("failed to copy binary: %w", err)
	}

	if err := os.Chmod(destPath, 0755); err != nil {
		return fmt.Errorf("failed to set permissions: %w", err)
	}

	return nil
}

// extractZip extracts a ZIP archive.
func extractZip(archivePath, destDir string) error {
	r, err := zip.OpenReader(archivePath)
	if err != nil {
		return fmt.Errorf("failed to open zip archive: %w", err)
	}
	defer r.Close()

	if err := os.MkdirAll(destDir, 0755); err != nil {
		return fmt.Errorf("failed to create destination directory: %w", err)
	}

	for _, f := range r.File {
		fpath := filepath.Join(destDir, f.Name)

		// Prevent path traversal
		if !strings.HasPrefix(filepath.Clean(fpath), filepath.Clean(destDir)+string(os.PathSeparator)) {
			return fmt.Errorf("illegal file path in zip: %s", f.Name)
		}

		if f.FileInfo().IsDir() {
			os.MkdirAll(fpath, 0755)
			continue
		}

		// Create directory for file
		if err := os.MkdirAll(filepath.Dir(fpath), 0755); err != nil {
			return fmt.Errorf("failed to create directory: %w", err)
		}

		outFile, err := os.Create(fpath)
		if err != nil {
			return fmt.Errorf("failed to create file: %w", err)
		}

		rc, err := f.Open()
		if err != nil {
			outFile.Close()
			return fmt.Errorf("failed to open zip entry: %w", err)
		}

		_, err = io.Copy(outFile, rc)
		rc.Close()
		outFile.Close()

		if err != nil {
			return fmt.Errorf("failed to extract file: %w", err)
		}

		// Set permissions
		if f.Mode()&0100 != 0 || strings.Contains(f.Name, "bin") {
			os.Chmod(fpath, 0755)
		}
	}

	return nil
}

// extractTarGz extracts a .tar.gz archive.
func extractTarGz(archivePath, destDir string) error {
	f, err := os.Open(archivePath)
	if err != nil {
		return fmt.Errorf("failed to open tar.gz archive: %w", err)
	}
	defer f.Close()

	gz, err := gzip.NewReader(f)
	if err != nil {
		return fmt.Errorf("failed to create gzip reader: %w", err)
	}
	defer gz.Close()

	return extractTarReader(gz, destDir)
}

// extractTarXZ extracts a .tar.xz archive.
// Note: For full XZ support, we would need an XZ decompressor.
// For now, we fall back to using the system 'tar' command.
func extractTarXZ(archivePath, destDir string) error {
	// Try system tar first (works on Linux/macOS with XZ support)
	cmd := fmt.Sprintf("tar -xf %s -C %s", archivePath, destDir)
	// Use os/exec for this
	if err := os.MkdirAll(destDir, 0755); err != nil {
		return fmt.Errorf("failed to create destination directory: %w", err)
	}

	// For XZ, we'll use exec.Command
	// But to avoid importing os/exec in this package, we'll return a special error
	// that the caller should handle
	return &XZArchiveError{Path: archivePath, DestDir: destDir, Cmd: cmd}
}

// XZArchiveError indicates that system tar should be used for XZ extraction.
type XZArchiveError struct {
	Path    string
	DestDir string
	Cmd     string
}

func (e *XZArchiveError) Error() string {
	return fmt.Sprintf("XZ archive requires system tar: %s", e.Cmd)
}

// extractTar extracts a plain .tar archive.
func extractTar(archivePath, destDir string) error {
	f, err := os.Open(archivePath)
	if err != nil {
		return fmt.Errorf("failed to open tar archive: %w", err)
	}
	defer f.Close()

	return extractTarReader(f, destDir)
}

// extractTarReader reads from a tar.Reader and extracts files.
func extractTarReader(r io.Reader, destDir string) error {
	tr := tar.NewReader(r)

	for {
		header, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("failed to read tar entry: %w", err)
		}

		fpath := filepath.Join(destDir, header.Name)

		// Prevent path traversal
		if !strings.HasPrefix(filepath.Clean(fpath), filepath.Clean(destDir)+string(os.PathSeparator)) {
			return fmt.Errorf("illegal file path in tar: %s", header.Name)
		}

		switch header.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(fpath, 0755); err != nil {
				return fmt.Errorf("failed to create directory: %w", err)
			}
		case tar.TypeReg:
			// Create parent directory
			if err := os.MkdirAll(filepath.Dir(fpath), 0755); err != nil {
				return fmt.Errorf("failed to create directory: %w", err)
			}

			outFile, err := os.Create(fpath)
			if err != nil {
				return fmt.Errorf("failed to create file: %w", err)
			}

			if _, err := io.Copy(outFile, tr); err != nil {
				outFile.Close()
				return fmt.Errorf("failed to extract file: %w", err)
			}
			outFile.Close()

			// Set permissions from tar header
			if header.Mode&0100 != 0 {
				os.Chmod(fpath, os.FileMode(header.Mode))
			}
		}
	}

	return nil
}
