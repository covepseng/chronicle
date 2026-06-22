package index

import (
	"path/filepath"
	"testing"
)

func TestIndexPersistence(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "index.json")

	idx, err := Load(path)
	if err != nil {
		t.Fatalf("Failed to load empty index: %v", err)
	}

	idx.Add("KEY1")
	idx.Add("KEY2")

	if err := idx.Save(); err != nil {
		t.Fatalf("Failed to save index: %v", err)
	}

	idx2, err := Load(path)
	if err != nil {
		t.Fatalf("Failed to reload index: %v", err)
	}

	if !idx2.Exists("KEY1") || !idx2.Exists("KEY2") || idx2.Exists("KEY3") {
		t.Errorf("Loaded index keys are incorrect")
	}
}
