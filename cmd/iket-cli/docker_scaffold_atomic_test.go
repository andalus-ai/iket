package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWriteScaffoldFileAtomicReplacesExistingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "services.yaml")
	if err := os.WriteFile(path, []byte("old content"), 0644); err != nil {
		t.Fatalf("create existing scaffold file: %v", err)
	}

	if err := writeScaffoldFileAtomic(path, []byte("services: []\n"), 0644); err != nil {
		t.Fatalf("replace existing scaffold file: %v", err)
	}

	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read replaced scaffold file: %v", err)
	}
	if string(content) != "services: []\n" {
		t.Fatalf("unexpected replacement content %q", content)
	}
}
