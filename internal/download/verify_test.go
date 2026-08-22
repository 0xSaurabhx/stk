package download

import (
	"os"
	"path/filepath"
	"testing"
)

// --- ComputeSHA256 tests ---

func TestComputeSHA256_KnownInput(t *testing.T) {
	// SHA-256 of "hello world" is known
	expected := "b94d27b9934d3e08a52e52d7da7dabfac484efe37a5380ee9088f7ace2efcde9"

	dir := t.TempDir()
	path := filepath.Join(dir, "hello.txt")
	if err := os.WriteFile(path, []byte("hello world"), 0644); err != nil {
		t.Fatal(err)
	}

	got, err := ComputeSHA256(path)
	if err != nil {
		t.Fatalf("ComputeSHA256() error = %v", err)
	}
	if got != expected {
		t.Errorf("ComputeSHA256() = %q, want %q", got, expected)
	}
}

func TestComputeSHA256_EmptyFile(t *testing.T) {
	// SHA-256 of empty input
	expected := "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"

	dir := t.TempDir()
	path := filepath.Join(dir, "empty.txt")
	if err := os.WriteFile(path, []byte{}, 0644); err != nil {
		t.Fatal(err)
	}

	got, err := ComputeSHA256(path)
	if err != nil {
		t.Fatalf("ComputeSHA256() error = %v", err)
	}
	if got != expected {
		t.Errorf("ComputeSHA256() = %q, want %q", got, expected)
	}
}

func TestComputeSHA256_BinaryContent(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "binary.dat")

	// 256 bytes of increasing values
	data := make([]byte, 256)
	for i := range data {
		data[i] = byte(i)
	}
	if err := os.WriteFile(path, data, 0644); err != nil {
		t.Fatal(err)
	}

	got, err := ComputeSHA256(path)
	if err != nil {
		t.Fatalf("ComputeSHA256() error = %v", err)
	}

	// Hash should be 64 hex characters
	if len(got) != 64 {
		t.Errorf("hash length = %d, want 64", len(got))
	}
}

func TestComputeSHA256_Deterministic(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "test.bin")
	if err := os.WriteFile(path, []byte("deterministic test"), 0644); err != nil {
		t.Fatal(err)
	}

	hash1, err := ComputeSHA256(path)
	if err != nil {
		t.Fatal(err)
	}
	hash2, err := ComputeSHA256(path)
	if err != nil {
		t.Fatal(err)
	}

	if hash1 != hash2 {
		t.Errorf("ComputeSHA256() not deterministic: %q != %q", hash1, hash2)
	}
}

func TestComputeSHA256_NonexistentFile(t *testing.T) {
	_, err := ComputeSHA256("/nonexistent/path/file.bin")
	if err == nil {
		t.Error("ComputeSHA256() on nonexistent file should return error")
	}
}

// --- IsPlaceholderChecksum tests ---

func TestIsPlaceholderChecksum(t *testing.T) {
	tests := []struct {
		name string
		hash string
		want bool
	}{
		{"empty string", "", true},
		{"placeholder prefix", "PLACEHOLDER_SHA256_LINUX_AMD64", true},
		{"partial placeholder", "PLACEHOLDER", true},
		{"real hex hash", "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855", false},
		{"short hex", "abcdef12", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := IsPlaceholderChecksum(tt.hash)
			if got != tt.want {
				t.Errorf("IsPlaceholderChecksum(%q) = %v, want %v", tt.hash, got, tt.want)
			}
		})
	}
}

// --- VerifyChecksum tests ---

func TestVerifyChecksum_Match(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "match.txt")
	if err := os.WriteFile(path, []byte("hello world"), 0644); err != nil {
		t.Fatal(err)
	}

	expected := "b94d27b9934d3e08a52e52d7da7dabfac484efe37a5380ee9088f7ace2efcde9"
	err := VerifyChecksum(path, expected)
	if err != nil {
		t.Errorf("VerifyChecksum() error = %v, want nil", err)
	}
}

func TestVerifyChecksum_Mismatch(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "mismatch.txt")
	if err := os.WriteFile(path, []byte("hello world"), 0644); err != nil {
		t.Fatal(err)
	}

	wrongHash := "0000000000000000000000000000000000000000000000000000000000000000"
	err := VerifyChecksum(path, wrongHash)
	if err == nil {
		t.Error("VerifyChecksum() should return error on mismatch")
	}
}

func TestVerifyChecksum_PlaceholderBypass(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "bypass.txt")
	if err := os.WriteFile(path, []byte("any content"), 0644); err != nil {
		t.Fatal(err)
	}

	// Placeholder checksums should always pass (dev mode)
	err := VerifyChecksum(path, "PLACEHOLDER_SHA256_LINUX_AMD64")
	if err != nil {
		t.Errorf("VerifyChecksum() with placeholder should pass, got: %v", err)
	}
}

func TestVerifyChecksum_NonexistentFile(t *testing.T) {
	err := VerifyChecksum("/nonexistent/file.bin", "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855")
	if err == nil {
		t.Error("VerifyChecksum() on nonexistent file should return error")
	}
}

func TestVerifyChecksum_EmptyHash(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "file.txt")
	if err := os.WriteFile(path, []byte("test"), 0644); err != nil {
		t.Fatal(err)
	}

	// Empty string is treated as placeholder
	err := VerifyChecksum(path, "")
	if err != nil {
		t.Errorf("VerifyChecksum() with empty hash should pass (placeholder), got: %v", err)
	}
}

func TestVerifyChecksum_LargeFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "large.bin")

	// Write 1MB of data
	data := make([]byte, 1024*1024)
	for i := range data {
		data[i] = byte(i % 256)
	}
	if err := os.WriteFile(path, data, 0644); err != nil {
		t.Fatal(err)
	}

	// Compute the real hash
	actualHash, err := ComputeSHA256(path)
	if err != nil {
		t.Fatal(err)
	}

	// Verify should pass with the real hash
	err = VerifyChecksum(path, actualHash)
	if err != nil {
		t.Errorf("VerifyChecksum() on large file failed: %v", err)
	}

	// Verify should fail with a wrong hash
	err = VerifyChecksum(path, actualHash[:63]+"0")
	if err == nil {
		t.Error("VerifyChecksum() should fail with wrong hash on large file")
	}
}
