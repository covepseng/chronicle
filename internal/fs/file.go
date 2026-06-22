package fs

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// ComputeSHA256 returns the hex representation of the file's SHA256.
func ComputeSHA256(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// GetUniquePath handles filename collisions by appending (1), (2), etc.
func GetUniquePath(dir, filename string) string {
	ext := filepath.Ext(filename)
	base := strings.TrimSuffix(filename, ext)

	target := filepath.Join(dir, filename)
	counter := 1

	for {
		if _, err := os.Stat(target); os.IsNotExist(err) {
			break
		}
		target = filepath.Join(dir, fmt.Sprintf("%s (%d)%s", base, counter, ext))
		counter++
	}
	return target
}

// CopyWithVerify streams the file to destination, optionally verifying integrity.
func CopyWithVerify(src, dst string, verify bool) error {
	srcF, err := os.Open(src)
	if err != nil {
		return err
	}
	defer srcF.Close()

	dstF, err := os.Create(dst)
	if err != nil {
		return err
	}

	// io.Copy gestisce internamente i buffer evitando di caricare enormi file video in RAM
	if _, err := io.Copy(dstF, srcF); err != nil {
		dstF.Close()
		os.Remove(dst)
		return err
	}
	dstF.Close()

	if verify {
		srcHash, err := ComputeSHA256(src)
		if err != nil {
			return fmt.Errorf("failed hashing source: %v", err)
		}
		dstHash, err := ComputeSHA256(dst)
		if err != nil {
			return fmt.Errorf("failed hashing dest: %v", err)
		}
		if srcHash != dstHash {
			os.Remove(dst)
			return fmt.Errorf("integrity verification failed: hashes mismatch")
		}
	}
	return nil
}
