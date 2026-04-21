package media

import (
	"os"
	"path/filepath"

	"github.com/google/uuid"
)

func SaveProductFile(root string, productID uuid.UUID, filename string, data []byte) (relPath string, fullPath string, err error) {
	sub := filepath.Join("products", productID.String())
	dir := filepath.Join(root, sub)
	if err := os.MkdirAll(dir, 0750); err != nil {
		return "", "", err
	}
	fullPath = filepath.Join(dir, filename)
	if err := os.WriteFile(fullPath, data, 0644); err != nil {
		return "", "", err
	}
	return filepath.ToSlash(filepath.Join(sub, filename)), fullPath, nil
}

func PublicURL(base, relPath string) string {
	if base == "" {
		return "/" + relPath
	}
	return base + "/" + relPath
}
