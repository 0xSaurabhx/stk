package download

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

// DownloadProgress is sent during downloads to report progress.
type DownloadProgress struct {
	BytesRead int64
	Total     int64
}

// Download downloads a file from url to the destination path atomically.
// It downloads to a .tmp file first, then renames on success.
// Progress updates are sent on the optional progressCh channel.
func Download(ctx context.Context, url, destPath string, progressCh chan<- DownloadProgress) error {
	return DownloadWithRetry(ctx, url, destPath, 3, progressCh)
}

// DownloadWithRetry attempts the download with exponential backoff.
func DownloadWithRetry(ctx context.Context, url, destPath string, maxRetries int, progressCh chan<- DownloadProgress) error {
	var lastErr error

	for attempt := 0; attempt <= maxRetries; attempt++ {
		if attempt > 0 {
			// Exponential backoff: 1s, 2s, 4s, ...
			backoff := time.Duration(1<<uint(attempt-1)) * time.Second
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(backoff):
			}
		}

		lastErr = downloadOnce(ctx, url, destPath, progressCh)
		if lastErr == nil {
			return nil
		}

		// Clean up partial download on failure
		tmpPath := destPath + ".tmp"
		os.Remove(tmpPath)
	}

	return fmt.Errorf("download failed after %d attempts: %w", maxRetries+1, lastErr)
}

// downloadOnce performs a single download attempt.
func downloadOnce(ctx context.Context, url, destPath string, progressCh chan<- DownloadProgress) error {
	// Ensure destination directory exists
	dir := filepath.Dir(destPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create directory %s: %w", dir, err)
	}

	tmpPath := destPath + ".tmp"

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to download: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download returned status %d", resp.StatusCode)
	}

	// Create temporary file
	tmpFile, err := os.Create(tmpPath)
	if err != nil {
		return fmt.Errorf("failed to create temp file: %w", err)
	}
	defer func() {
		tmpFile.Close()
		// If rename wasn't called, clean up
		if _, err := os.Stat(tmpPath); err == nil {
			os.Remove(tmpPath)
		}
	}()

	totalBytes := resp.ContentLength

	// Use io.Copy with a progress wrapper
	var bytesRead int64
	buf := make([]byte, 32*1024) // 32KB buffer for streaming I/O
	for {
		n, readErr := resp.Body.Read(buf)
		if n > 0 {
			written, writeErr := tmpFile.Write(buf[:n])
			if writeErr != nil {
				return fmt.Errorf("failed to write to temp file: %w", writeErr)
			}
			bytesRead += int64(written)

			if progressCh != nil {
				select {
				case progressCh <- DownloadProgress{
					BytesRead: bytesRead,
					Total:     totalBytes,
				}:
				default:
					// Don't block if receiver is slow
				}
			}
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			return fmt.Errorf("failed to read from response: %w", readErr)
		}
	}

	// Flush to disk
	if err := tmpFile.Sync(); err != nil {
		return fmt.Errorf("failed to sync temp file: %w", err)
	}
	tmpFile.Close()

	// Atomic rename
	if err := os.Rename(tmpPath, destPath); err != nil {
		return fmt.Errorf("failed to rename temp file: %w", err)
	}

	// Make executable on Unix
	if err := os.Chmod(destPath, 0755); err != nil {
		// Ignore on Windows (Chmod is no-op)
		_ = err
	}

	return nil
}
