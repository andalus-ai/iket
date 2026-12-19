package main

import (
	"fmt"
	"os"
)

func prepareServerScaffold(layout serverScaffoldLayout, mode string, withEnv, withSystemd, forceOverwrite bool) error {
	for _, dir := range []string{layout.rootDir, layout.configDir, layout.certsDir, layout.logsDir} {
		mode := os.FileMode(0750)
		if dir == layout.configDir || dir == layout.certsDir {
			mode = 0700
		}
		if err := os.MkdirAll(dir, mode); err != nil {
			return err
		}
	}
	// MkdirAll does not tighten permissions on pre-existing directories.
	if err := os.Chmod(layout.configDir, 0700); err != nil {
		return fmt.Errorf("secure config directory: %w", err)
	}
	if err := os.Chmod(layout.certsDir, 0700); err != nil {
		return fmt.Errorf("secure certificates directory: %w", err)
	}

	if forceOverwrite {
		return nil
	}

	paths := []string{layout.configPath, layout.servicesPath}
	if mode == "docker" {
		paths = append(paths, layout.composePath)
	}
	if withEnv {
		paths = append(paths, layout.envPath)
	}
	if withSystemd {
		paths = append(paths, layout.systemdPath)
	}
	for _, path := range paths {
		if _, err := os.Stat(path); err == nil {
			return fmt.Errorf("%s already exists; re-run with --force to overwrite", path)
		}
	}
	return nil
}
