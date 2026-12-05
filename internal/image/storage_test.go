package image

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestLocalStorageSaveDelete(t *testing.T) {
	root := t.TempDir()
	storage := NewLocalStorage(root)
	key := "listing-image.png"

	if err := storage.Save(context.Background(), key, bytes.NewReader([]byte("image-data"))); err != nil {
		t.Fatalf("Save() error = %v", err)
	}
	data, err := os.ReadFile(filepath.Join(root, key))
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	if string(data) != "image-data" {
		t.Fatalf("stored data = %q", data)
	}
	if err := storage.Delete(context.Background(), key); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, key)); !os.IsNotExist(err) {
		t.Fatalf("stored file still exists: %v", err)
	}
}

func TestExtensionForContentType(t *testing.T) {
	tests := map[string]string{
		"image/jpeg": ".jpg",
		"image/png":  ".png",
		"image/webp": ".webp",
	}
	for contentType, want := range tests {
		if got := extensionForContentType(contentType); got != want {
			t.Errorf("extensionForContentType(%q) = %q, want %q", contentType, got, want)
		}
	}
}
