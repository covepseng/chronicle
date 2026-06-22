package index

import (
	"encoding/json"
	"os"
	"sync"
)

// Index provides thread-safe deduplication storage.
type Index struct {
	mu       sync.RWMutex
	Keys     map[string]bool `json:"keys"`
	filepath string
}

// Load reads the index from disk or initializes a new one.
func Load(path string) (*Index, error) {
	idx := &Index{
		Keys:     make(map[string]bool),
		filepath: path,
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return idx, nil
		}
		return nil, err
	}

	if err := json.Unmarshal(data, &idx.Keys); err != nil {
		return nil, err
	}
	return idx, nil
}

// Exists checks if a key is present.
func (i *Index) Exists(key string) bool {
	i.mu.RLock()
	defer i.mu.RUnlock()
	return i.Keys[key]
}

// Add inserts a key into the index.
func (i *Index) Add(key string) {
	i.mu.Lock()
	defer i.mu.Unlock()
	i.Keys[key] = true
}

// Save persists the index to disk.
func (i *Index) Save() error {
	i.mu.RLock()
	defer i.mu.RUnlock()

	data, err := json.MarshalIndent(i.Keys, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(i.filepath, data, 0644)
}
