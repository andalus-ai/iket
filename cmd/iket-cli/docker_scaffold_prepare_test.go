package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPrepareServerScaffoldCreatesDirectories(t *testing.T) {
	root := t.TempDir()
	layout := newServerScaffoldLayout(filepath.Join(root, "deployment"), "iket-docker.service")

	if err := prepareServerScaffold(layout, "docker", true, true, false); err != nil {
		t.Fatalf("prepareServerScaffold returned error: %v", err)
	}

	for _, dir := range []string{layout.rootDir, layout.configDir, layout.certsDir, layout.logsDir} {
		info, err := os.Stat(dir)
		if err != nil {
			t.Fatalf("expected directory %q to exist: %v", dir, err)
		}
		if !info.IsDir() {
			t.Fatalf("expected %q to be a directory", dir)
		}
	}
}

func TestPrepareServerScaffoldRejectsExistingRequiredFile(t *testing.T) {
	root := t.TempDir()
	layout := newServerScaffoldLayout(root, "iket-docker.service")
	if err := os.MkdirAll(layout.configDir, 0755); err != nil {
		t.Fatalf("create config directory: %v", err)
	}
	if err := os.WriteFile(layout.configPath, []byte("existing"), 0644); err != nil {
		t.Fatalf("create existing config: %v", err)
	}

	err := prepareServerScaffold(layout, "docker", false, false, false)
	if err == nil {
		t.Fatal("expected existing config to be rejected")
	}
	if !strings.Contains(err.Error(), layout.configPath) {
		t.Fatalf("expected error to identify existing path %q, got %q", layout.configPath, err)
	}
}

func TestPrepareServerScaffoldForceAllowsExistingFiles(t *testing.T) {
	root := t.TempDir()
	layout := newServerScaffoldLayout(root, "iket-docker.service")
	if err := os.MkdirAll(layout.configDir, 0755); err != nil {
		t.Fatalf("create config directory: %v", err)
	}
	if err := os.WriteFile(layout.configPath, []byte("existing"), 0644); err != nil {
		t.Fatalf("create existing config: %v", err)
	}

	if err := prepareServerScaffold(layout, "docker", false, false, true); err != nil {
		t.Fatalf("--force should allow existing files, got: %v", err)
	}
}

func TestPrepareServerScaffoldChecksModeSpecificFiles(t *testing.T) {
	root := t.TempDir()
	layout := newServerScaffoldLayout(root, "iket-docker.service")
	if err := os.MkdirAll(layout.rootDir, 0755); err != nil {
		t.Fatalf("create root directory: %v", err)
	}
	if err := os.WriteFile(layout.composePath, []byte("existing"), 0644); err != nil {
		t.Fatalf("create compose file: %v", err)
	}

	if err := prepareServerScaffold(layout, "host", false, false, false); err != nil {
		t.Fatalf("host mode should not check Docker compose file: %v", err)
	}
	if err := prepareServerScaffold(layout, "docker", false, false, false); err == nil {
		t.Fatal("Docker mode should reject an existing compose file")
	}
}
