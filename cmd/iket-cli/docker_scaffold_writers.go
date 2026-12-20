package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func writeDockerScaffold(layout serverScaffoldLayout, options serverScaffoldOptions) error {
	composeContent := fmt.Sprintf(prebuiltDockerComposeTemplate, options.imageName, options.httpPort, options.httpsPort, options.enrollmentPort, options.timezone)
	quotedAdminPassword, err := quoteScaffoldYAMLString(options.adminPassword)
	if err != nil {
		return fmt.Errorf("encode admin password for YAML: %w", err)
	}
	configContent := fmt.Sprintf(prebuiltConfigTemplate, quotedAdminPassword)
	envContent := fmt.Sprintf(prebuiltEnvTemplate, options.imageName, options.currentUID, options.currentGID, options.httpPort, options.httpsPort, options.enrollmentPort, options.databasePassword, options.timezone)
	systemdContent := fmt.Sprintf(dockerSystemdTemplate, layout.rootDir)

	if err := os.WriteFile(layout.composePath, []byte(composeContent), 0644); err != nil {
		return err
	}
	if err := writeScaffoldSecretFile(layout.configPath, []byte(configContent)); err != nil {
		return err
	}
	if err := os.WriteFile(layout.servicesPath, []byte(serviceConfigTemplate), 0644); err != nil {
		return err
	}
	if options.withEnv {
		if err := writeScaffoldSecretFile(layout.envPath, []byte(envContent)); err != nil {
			return err
		}
	}
	if options.withSystemd {
		if err := os.WriteFile(layout.systemdPath, []byte(systemdContent), 0644); err != nil {
			return err
		}
	}

	fmt.Printf("Generated Docker server scaffold in %s\n", layout.rootDir)
	fmt.Printf("  - %s\n", layout.composePath)
	fmt.Printf("  - %s\n", layout.configPath)
	fmt.Printf("  - %s\n", layout.servicesPath)
	if options.withEnv {
		fmt.Printf("  - %s\n", layout.envPath)
	}
	if options.withSystemd {
		fmt.Printf("  - %s\n", layout.systemdPath)
	}
	fmt.Printf("  - %s\n", layout.certsDir)
	fmt.Printf("  - %s\n", layout.logsDir)
	fmt.Println()
	fmt.Println("Next steps:")
	fmt.Printf("  1. Keep %s private; its bootstrap credentials are already configured.\n", layout.configPath)
	fmt.Printf("  2. Review %s and replace the example upstream/service routes.\n", layout.servicesPath)
	if options.withEnv {
		fmt.Printf("  3. Adjust %s if you want different ports, image tags, database credentials, or UID/GID mapping.\n", layout.envPath)
	}
	fmt.Printf("  4. Start Iket with: cd %s && docker compose up -d\n", layout.rootDir)
	fmt.Printf("  5. Docker also starts an internal PostgreSQL service for Iket on the compose network only, so no host PostgreSQL port is used by default.\n")
	fmt.Printf("  6. Wait for first boot to auto-generate TLS assets in %s (ca.crt, ca.key, server.crt, server.key).\n", layout.certsDir)
	if options.withSystemd {
		fmt.Printf("  7. Install the service with: sudo cp %s /etc/systemd/system/%s && sudo systemctl daemon-reload && sudo systemctl enable --now %s\n", layout.systemdPath, filepath.Base(layout.systemdPath), strings.TrimSuffix(filepath.Base(layout.systemdPath), ".service"))
	}
	fmt.Printf("  8. On the trusted server host, bootstrap the first local admin context with: iket setup docker --cert-dir %s --url https://<server>:8443\n", layout.certsDir)
	fmt.Printf("  9. Use enrollment tokens later for additional remote admins: iket enroll create-token --name <admin-name> --out ./enroll.json\n")
	return nil
}

func writeHostScaffold(layout serverScaffoldLayout, options serverScaffoldOptions) error {
	quotedAdminPassword, err := quoteScaffoldYAMLString(options.adminPassword)
	if err != nil {
		return fmt.Errorf("encode admin password for YAML: %w", err)
	}
	configContent := fmt.Sprintf(
		hostConfigTemplate,
		options.httpPort,
		options.httpsPort,
		options.httpsPort,
		options.enrollmentPort,
		filepath.Join(layout.certsDir, "server.crt"),
		filepath.Join(layout.certsDir, "server.key"),
		filepath.Join(layout.certsDir, "ca.crt"),
		quotedAdminPassword,
	)
	envContent := fmt.Sprintf(hostEnvTemplate, layout.configPath, layout.servicesPath, options.httpPort, options.httpsPort, options.enrollmentPort, options.timezone)
	systemdContent := fmt.Sprintf(hostSystemdTemplate, layout.rootDir, layout.envPath, "/usr/local/bin/iket-server", layout.configPath, layout.servicesPath)

	if err := writeScaffoldSecretFile(layout.configPath, []byte(configContent)); err != nil {
		return err
	}
	if err := os.WriteFile(layout.servicesPath, []byte(serviceConfigTemplate), 0644); err != nil {
		return err
	}
	if options.withEnv {
		if err := writeScaffoldSecretFile(layout.envPath, []byte(envContent)); err != nil {
			return err
		}
	}
	if options.withSystemd {
		if err := os.WriteFile(layout.systemdPath, []byte(systemdContent), 0644); err != nil {
			return err
		}
	}

	fmt.Printf("Generated host server scaffold in %s\n", layout.rootDir)
	fmt.Printf("  - %s\n", layout.configPath)
	fmt.Printf("  - %s\n", layout.servicesPath)
	if options.withEnv {
		fmt.Printf("  - %s\n", layout.envPath)
	}
	if options.withSystemd {
		fmt.Printf("  - %s\n", layout.systemdPath)
	}
	fmt.Printf("  - %s\n", layout.certsDir)
	fmt.Printf("  - %s\n", layout.logsDir)
	fmt.Println()
	fmt.Println("Next steps:")
	fmt.Printf("  1. Keep %s private; its bootstrap credentials are already configured.\n", layout.configPath)
	fmt.Printf("  2. Review %s and replace the example upstream/service routes.\n", layout.servicesPath)
	if options.withEnv {
		fmt.Printf("  3. Adjust %s if you want different ports or PostgreSQL connection settings.\n", layout.envPath)
	}
	fmt.Printf("  4. Start Iket with: iket-server --config %s --services %s\n", layout.configPath, layout.servicesPath)
	fmt.Printf("  5. Wait for first boot to auto-generate TLS assets in %s (ca.crt, ca.key, server.crt, server.key).\n", layout.certsDir)
	if options.withSystemd {
		fmt.Printf("  6. Install the service with: sudo cp %s /etc/systemd/system/%s && sudo systemctl daemon-reload && sudo systemctl enable --now %s\n", layout.systemdPath, filepath.Base(layout.systemdPath), strings.TrimSuffix(filepath.Base(layout.systemdPath), ".service"))
	}
	fmt.Printf("  7. On the trusted server host, bootstrap the first local admin context with: iket setup docker --cert-dir %s --url https://<server>:8443\n", layout.certsDir)
	fmt.Printf("  8. Bootstrap remote admin machines later with enrollment: iket enroll create-token --name <admin-name> --out ./enroll.json\n")
	return nil
}
