package download

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
)

// VerifyChecksum checks if the file at filePath matches the expected SHA-256 hash.
func VerifyChecksum(filePath, expectedHash string) error {
	if IsPlaceholderChecksum(expectedHash) {
		// Skip verification for placeholder checksums (development mode)
		return nil
	}

	actualHash, err := ComputeSHA256(filePath)
	if err != nil {
		return fmt.Errorf("failed to compute checksum: %w", err)
	}

	if actualHash != expectedHash {
		return fmt.Errorf("checksum mismatch: expected %s, got %s", expectedHash, actualHash)
	}

	return nil
}

// ComputeSHA256 computes the SHA-256 hash of a file.
func ComputeSHA256(filePath string) (string, error) {
	f, err := os.Open(filePath)
	if err != nil {
		return "", fmt.Errorf("cannot open file for hashing: %w", err)
	}
	defer f.Close()

	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", fmt.Errorf("failed to hash file: %w", err)
	}

	return hex.EncodeToString(h.Sum(nil)), nil
}
