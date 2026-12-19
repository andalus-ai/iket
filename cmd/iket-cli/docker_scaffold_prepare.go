package main

import (
	"fmt"
	"os"
)

func prepareServerScaffold(layout serverScaffoldLayout, mode string, withEnv, withSystemd, forceOverwrite bool) error {
	for _, dir := range []string{layout.rootDir, layout.configDir, layout.certsDir, layout.logsDir} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return err
		}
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
