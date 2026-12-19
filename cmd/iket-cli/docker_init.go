package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
)

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
)

type serverScaffoldLayout struct {
	rootDir      string
	configDir    string
	certsDir     string
	logsDir      string
	composePath  string
	configPath   string
	servicesPath string
	envPath      string
	systemdPath  string
	sqliteDir    string
	sqlitePath   string
}

func newServerScaffoldLayout(rootDir, systemdName string) serverScaffoldLayout {
	return serverScaffoldLayout{
		rootDir:      rootDir,
		configDir:    filepath.Join(rootDir, "config"),
		certsDir:     filepath.Join(rootDir, "certs"),
		logsDir:      filepath.Join(rootDir, "logs"),
		composePath:  filepath.Join(rootDir, "docker-compose.yaml"),
		configPath:   filepath.Join(rootDir, "config", "config.yaml"),
		servicesPath: filepath.Join(rootDir, "config", "service.yaml"),
		envPath:      filepath.Join(rootDir, ".env"),
		systemdPath:  filepath.Join(rootDir, systemdName),
		sqliteDir:    filepath.Join(rootDir, ".iket-admin", "sqlite"),
		sqlitePath:   filepath.Join(rootDir, ".iket-admin", "sqlite", "iket.db"),
	}
}

func initServerCmd(rootCmd *cobra.Command) {
	var (
		mode           string
		outputDir      string
		imageName      string
		adminPassword  string
		httpPort       string
		httpsPort      string
		enrollmentPort string
		timezone       string
		withEnv        bool
		withSystemd    bool
		systemdName    string
		forceOverwrite bool
		currentUID     string
		currentGID     string
	)

	serverCmd := &cobra.Command{
		Use:     "server",
		Aliases: []string{"docker"},
		Short:   "Server deployment helpers",
	}

	initCmd := &cobra.Command{
		Use:   "init",
		Short: "Generate a deployment scaffold",
		Long:  "Create a deployment scaffold for Iket in docker or host mode, including config, cert directories, and optional runtime helpers.",
		RunE: func(cmd *cobra.Command, args []string) error {
			if strings.TrimSpace(outputDir) == "" {
				outputDir = "."
			}
			rootDir, err := filepath.Abs(outputDir)
			if err != nil {
				return err
			}
			selectedMode, err := normalizeServerMode(mode)
			if err != nil {
				return err
			}
			selectedSystemdName := normalizeSystemdName(systemdName, selectedMode)
			layout := newServerScaffoldLayout(rootDir, selectedSystemdName)

			for _, dir := range []string{layout.rootDir, layout.configDir, layout.certsDir, layout.logsDir} {
				if err := os.MkdirAll(dir, 0755); err != nil {
					return err
				}
			}

			if !forceOverwrite {
				paths := []string{layout.configPath, layout.servicesPath}
				if selectedMode == "docker" {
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
			}

			switch selectedMode {
			case "docker":
				return writeDockerScaffold(layout, imageName, adminPassword, httpPort, httpsPort, enrollmentPort, timezone, currentUID, currentGID, withEnv, withSystemd)
			case "host":
				return writeHostScaffold(layout, adminPassword, httpPort, httpsPort, enrollmentPort, timezone, withEnv, withSystemd)
			default:
				return fmt.Errorf("unsupported server mode: %s", selectedMode)
			}
		},
	}

	var (
		doctorMode       string
		doctorDir        string
		doctorSystemd    string
		doctorContext    string
		doctorURL        string
		doctorSkipDocker bool
	)
	doctorCmd := &cobra.Command{
		Use:   "doctor",
		Short: "Inspect deployment scaffold and runtime state",
		RunE: func(cmd *cobra.Command, args []string) error {
			if strings.TrimSpace(doctorDir) == "" {
				doctorDir = "."
			}
			rootDir, err := filepath.Abs(doctorDir)
			if err != nil {
				return err
			}
			selectedMode, err := normalizeServerMode(doctorMode)
			if err != nil {
				return err
			}
			selectedSystemdName := normalizeSystemdName(doctorSystemd, selectedMode)
			layout := newServerScaffoldLayout(rootDir, selectedSystemdName)
			switch selectedMode {
			case "docker":
				return runDockerDoctor(layout, doctorContext, doctorURL, doctorSkipDocker)
			case "host":
				return runHostDoctor(layout, doctorContext, doctorURL)
			default:
				return fmt.Errorf("unsupported server mode: %s", selectedMode)
			}
		},
	}

	initCmd.Flags().StringVar(&mode, "mode", "docker", "Deployment mode: docker or host")
	initCmd.Flags().StringVar(&outputDir, "output", ".", "Directory to write scaffold files")
	initCmd.Flags().StringVar(&imageName, "image", "bhangun/iket:latest", "Prebuilt Iket image to deploy")
	initCmd.Flags().StringVar(&adminPassword, "admin-password", "change-this-password", "Initial admin basic-auth password")
	initCmd.Flags().StringVar(&httpPort, "http-port", "7100", "Published plain HTTP port")
	initCmd.Flags().StringVar(&httpsPort, "https-port", "8443", "Published mTLS admin port")
	initCmd.Flags().StringVar(&enrollmentPort, "enrollment-port", "9443", "Published enrollment TLS port")
	initCmd.Flags().StringVar(&timezone, "tz", "UTC", "Container timezone")
	initCmd.Flags().StringVar(&currentUID, "uid", fmt.Sprintf("%d", os.Getuid()), "Host UID to run the container as in docker mode")
	initCmd.Flags().StringVar(&currentGID, "gid", fmt.Sprintf("%d", os.Getgid()), "Host GID to run the container as in docker mode")
	initCmd.Flags().BoolVar(&withEnv, "with-env", true, "Generate a .env file for overrides and runtime hints")
	initCmd.Flags().BoolVar(&withSystemd, "with-systemd", false, "Generate a systemd unit for this deployment")
	initCmd.Flags().StringVar(&systemdName, "systemd-name", "", "Filename for the generated systemd unit")
	initCmd.Flags().BoolVar(&forceOverwrite, "force", false, "Overwrite existing scaffold files")

	doctorCmd.Flags().StringVar(&doctorMode, "mode", "docker", "Deployment mode: docker or host")
	doctorCmd.Flags().StringVar(&doctorDir, "output", ".", "Directory containing the deployment scaffold")
	doctorCmd.Flags().StringVar(&doctorSystemd, "systemd-name", "", "Expected filename for the generated systemd unit")
	doctorCmd.Flags().StringVar(&doctorContext, "context", "", "Optional CLI context name to verify against the running gateway")
	doctorCmd.Flags().StringVar(&doctorURL, "url", "", "Optional target admin URL to verify against the generated server certificate SANs")
	doctorCmd.Flags().BoolVar(&doctorSkipDocker, "skip-docker", false, "Skip docker/docker compose runtime checks")

	initServerRunCmd(serverCmd)
	serverCmd.AddCommand(initCmd, doctorCmd)
	rootCmd.AddCommand(serverCmd)
}

func normalizeServerMode(mode string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case "", "docker":
		return "docker", nil
	case "host":
		return "host", nil
	default:
		return "", fmt.Errorf("unsupported mode %q; expected docker or host", mode)
	}
}

func normalizeSystemdName(systemdName string, mode string) string {
	if strings.TrimSpace(systemdName) != "" {
		return systemdName
	}
	if mode == "host" {
		return "iket.service"
	}
	return "iket-docker.service"
}
