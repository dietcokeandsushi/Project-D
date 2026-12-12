package storage

import (
	"crypto/rand"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
)

// LocalImageStore writes uploaded photos to a folder on this machine.
type LocalImageStore struct {
	dir string
}

// NewLocalImageStore makes the folder when it does not exist yet.
func NewLocalImageStore(dir string) (*LocalImageStore, error) {
	cleanDir := strings.TrimSpace(dir)
	if cleanDir == "" {
		cleanDir = "./uploads"
	}
	if err := os.MkdirAll(cleanDir, 0o755); err != nil {
		return nil, err
	}
	return &LocalImageStore{dir: cleanDir}, nil
}

// Dir is the folder that holds the photos.
func (s *LocalImageStore) Dir() string {
	return s.dir
}

// Save writes the bytes with a random name and returns that name.
func (s *LocalImageStore) Save(data []byte, extension string) (string, error) {
	random := make([]byte, 12)
	if _, err := rand.Read(random); err != nil {
		return "", err
	}

	name := hex.EncodeToString(random) + "." + strings.ToLower(extension)
	path := filepath.Join(s.dir, name)
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return "", err
	}
	return name, nil
}
