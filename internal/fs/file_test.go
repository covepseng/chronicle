package fs

import (
	"os"
	"path/filepath"
	"testing"
)

func TestGetUniquePath(t *testing.T) {
	dir := t.TempDir()
	file1 := filepath.Join(dir, "photo.jpg")
	os.WriteFile(file1, []byte("data"), 0644)

	res := GetUniquePath(dir, "photo.jpg")
	expected := filepath.Join(dir, "photo (1).jpg")
	if res != expected {
		t.Errorf("Expected %s, got %s", expected, res)
	}
}

func TestCopyWithVerify(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "src.txt")
	dst := filepath.Join(dir, "dst.txt")
	os.WriteFile(src, []byte("content"), 0644)

	err := CopyWithVerify(src, dst, true)
	if err != nil {
		t.Fatalf("Copy failed: %v", err)
	}

	hashDst, _ := ComputeSHA256(dst)
	hashSrc, _ := ComputeSHA256(src)
	if hashDst != hashSrc {
		t.Errorf("Hashes mismatch")
	}
}
