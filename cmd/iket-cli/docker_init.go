package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
)

const prebuiltDockerComposeTemplate = `version: "3.8"

services:
  postgres:
    image: ${IKET_POSTGRES_IMAGE:-postgres:16-bookworm}
    container_name: iket-postgres
    restart: unless-stopped
    environment:
      - POSTGRES_DB=${IKET_DB_NAME:-iket}
      - POSTGRES_USER=${IKET_DB_USER:-iket}
      - POSTGRES_PASSWORD=${IKET_DB_PASSWORD:-iket}
    volumes:
      - iket-postgres-data:/var/lib/postgresql/data
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U ${IKET_DB_USER:-iket} -d ${IKET_DB_NAME:-iket}"]
      interval: 10s
      timeout: 5s
      retries: 10

  iket:
    image: ${IKET_IMAGE:-%s}
    container_name: iket
    restart: unless-stopped
    user: "${IKET_UID:-1000}:${IKET_GID:-1000}"
    depends_on:
      postgres:
        condition: service_healthy
    ports:
      - "${IKET_HTTP_PORT:-%s}:8080"
      - "${IKET_HTTPS_PORT:-%s}:8443"
      - "${IKET_ENROLLMENT_PORT:-%s}:9443"
    environment:
      - TZ=${TZ:-%s}
      - IKET_CERTS_DIR=/app/certs
      - IKET_POSTGRES_URL=postgres://${IKET_DB_USER:-iket}:${IKET_DB_PASSWORD:-iket}@postgres:5432/${IKET_DB_NAME:-iket}?sslmode=disable
    command: ["--config", "/app/config/config.yaml", "--services", "/app/config/service.yaml"]
    volumes:
      - ./config:/app/config:ro
      - ./certs:/app/certs:rw
      - ./logs:/app/logs:rw

volumes:
  iket-postgres-data:
`

const prebuiltConfigTemplate = `server:
  port: 8080
  readTimeout: "10s"
  writeTimeout: "10s"
  idleTimeout: "60s"
  enableLogging: true

security:
  tls:
    enabled: true
    port: 8443
    http3Enabled: true
    http3Port: 8443
    http3Datagrams: true
    enrollmentPort: 9443
    enrollmentMaxActive: 10
    certFile: "/app/certs/server.crt"
    keyFile: "/app/certs/server.key"
    clientCAFile: "/app/certs/ca.crt"
    clientAuthType: "RequireAndVerifyClientCert"
    minVersion: "TLS1.3"
    serverNames: ["localhost", "iket"]
    serverIPs: ["127.0.0.1"]
    autoGenerate: true
    generateSharedClient: false
  enableBasicAuth: true
  basicAuthUsers:
    admin: "%s"
  mutationPolicy:
    enabled: false
    enforcedScopes: ["all"]
    requireLabel: true
    requireNoteForHighImpact: true
    requireChangeRefForHighImpact: true
    requireDifferentReviewerForProposals: false
    minApproversForHighImpactProposals: 0
    requireNotBeforeForHighImpactProposals: false
    requireVerificationForPromotedHighImpactProposals: false
    maxProposalAge: ""
    maxApprovalAge: ""
    blockedApplyWindows: []
    proposalQueue:
      defaultUrgency:
        readyAgingAfter: "1h"
        readyOverdueAfter: "4h"
        blockedAgingAfter: "4h"
        blockedOverdueAfter: "24h"
      environmentUrgency:
        prod:
          readyAgingAfter: "30m"
          readyOverdueAfter: "2h"
      notifications:
        enabled: false
        interval: "15m"
        minNotificationInterval: "5m"
        onlyOnSLABreach: true
        onlyOnChange: true
        environments: ["prod"]
    policyAlertNotifications:
      enabled: false
      interval: "5m"
      minNotificationInterval: "2m"
      onlyOnChange: true
      window: "5m"
      minCount: 3
      minSeverity: "warning"
    limitAlertNotifications:
      enabled: false
      interval: "5m"
      minNotificationInterval: "2m"
      onlyOnChange: true
      window: "5m"
      minCount: 3
      minSeverity: "warning"
      limitTypePolicies:
        concurrency_queue_full:
          warningCount: 2
          elevatedCount: 3
          criticalCount: 4
  limitAlertBucketClasses:
    vip-jwt:
      keyType: "jwt_sub"
      bucketRegex: "^vip-"
  limitAlertProfiles:
    vip-jwt-buckets:
      minLimitAlertSeverity: "critical"
      limitAlertTypes: ["concurrency_queue_full"]
      limitAlertKeyTypes: ["jwt_sub"]
      limitAlertBucketClasses: ["vip-jwt"]
      limitAlertCooldown: "30m"
  notificationWebhooks:
    - name: "ops-events"
      url: "https://ops.example.com/hooks/iket"
      format: "slack"
      events: ["proposal.applied", "proposal.canary_aborted", "proposal.digest", "proposal.sla_stage_changed", "proposal.sla_resolved", "gateway.limit_alert_digest", "gateway.limit_alert", "gateway.limit_alert_opened", "gateway.limit_alert_stage_changed", "gateway.limit_alert_resolved", "gateway.policy_alert_digest", "gateway.policy_alert", "gateway.policy_alert_opened", "gateway.policy_alert_stage_changed", "gateway.policy_alert_resolved"]
      environments: ["prod", "staging"]
      timeout: "3s"
      retryCount: 2
      retryBackoff: "2s"
      signingSecret: "replace-me"
      signatureHeader: "X-Iket-Signature"
      timestampHeader: "X-Iket-Timestamp"
    - name: "ops-escalation"
      url: "https://pager.example.com/hooks/iket"
      events: ["proposal.sla_breach", "gateway.limit_alert"]
      environments: ["prod"]
      limitAlertProfile: "vip-jwt-buckets"
      minLimitAlertSeverity: "critical"
      limitAlertTypes: ["concurrency_queue_full"]
      limitAlertKeyTypes: ["jwt_sub"]
      limitAlertBucketClasses: ["vip-jwt"]
      limitAlertCooldown: "30m"
      minSLABreachTier: "critical"
      minSLABreachCount: 2
      minConsecutiveSLABreaches: 3
      minSLABreachDuration: "15m"
      slaBreachCooldown: "30m"
      timeout: "3s"
      retryCount: 2
      retryBackoff: "2s"

storage:
  mode: "postgres"
  postgres_url: "${IKET_POSTGRES_URL:-postgres://iket:iket@postgres:5432/iket?sslmode=disable}"
  mirror_files: true

plugins: {}
`

const serviceConfigTemplate = `version: 1
services:
  - name: "Example Service"
    host: "http://localhost:9000/api"
    base_path: "/example"
    routes:
      - path: /hello
        method: GET
        requireAuth: false
        stripPath: false
        backend:
          - url_pattern: /hello
`

const prebuiltEnvTemplate = `IKET_IMAGE=%s
IKET_POSTGRES_IMAGE=postgres:16-bookworm
IKET_UID=%s
IKET_GID=%s
IKET_HTTP_PORT=%s
IKET_HTTPS_PORT=%s
IKET_ENROLLMENT_PORT=%s
IKET_DB_NAME=iket
IKET_DB_USER=iket
IKET_DB_PASSWORD=iket
TZ=%s
`

const dockerSystemdTemplate = `[Unit]
Description=Iket Docker Stack
After=network-online.target docker.service
Requires=docker.service

[Service]
Type=oneshot
RemainAfterExit=yes
WorkingDirectory=%s
ExecStart=/usr/bin/docker compose up -d
ExecStop=/usr/bin/docker compose down
TimeoutStartSec=0

[Install]
WantedBy=multi-user.target
`

const hostConfigTemplate = `server:
  port: %s
  readTimeout: "10s"
  writeTimeout: "10s"
  idleTimeout: "60s"
  enableLogging: true

security:
  tls:
    enabled: true
    port: %s
    http3Enabled: true
    http3Port: %s
    http3Datagrams: true
    enrollmentPort: %s
    enrollmentMaxActive: 10
    certFile: "%s"
    keyFile: "%s"
    clientCAFile: "%s"
    clientAuthType: "RequireAndVerifyClientCert"
    minVersion: "TLS1.3"
    serverNames: ["localhost"]
    serverIPs: ["127.0.0.1"]
    autoGenerate: true
    generateSharedClient: false
  enableBasicAuth: true
  basicAuthUsers:
    admin: "%s"
  mutationPolicy:
    enabled: false
    enforcedScopes: ["all"]
    requireLabel: true
    requireNoteForHighImpact: true
    requireChangeRefForHighImpact: true
    requireDifferentReviewerForProposals: false
    minApproversForHighImpactProposals: 0
    requireNotBeforeForHighImpactProposals: false
    requireVerificationForPromotedHighImpactProposals: false
    maxProposalAge: ""
    maxApprovalAge: ""
    blockedApplyWindows: []
    proposalQueue:
      defaultUrgency:
        readyAgingAfter: "1h"
        readyOverdueAfter: "4h"
        blockedAgingAfter: "4h"
        blockedOverdueAfter: "24h"
      environmentUrgency:
        prod:
          readyAgingAfter: "30m"
          readyOverdueAfter: "2h"
      notifications:
        enabled: false
        interval: "15m"
        minNotificationInterval: "5m"
        onlyOnSLABreach: true
        onlyOnChange: true
        environments: ["prod"]
    policyAlertNotifications:
      enabled: false
      interval: "5m"
      minNotificationInterval: "2m"
      onlyOnChange: true
      window: "5m"
      minCount: 3
      minSeverity: "warning"
    limitAlertNotifications:
      enabled: false
      interval: "5m"
      minNotificationInterval: "2m"
      onlyOnChange: true
      window: "5m"
      minCount: 3
      minSeverity: "warning"
      limitTypePolicies:
        concurrency_queue_full:
          warningCount: 2
          elevatedCount: 3
          criticalCount: 4
  limitAlertBucketClasses:
    vip-jwt:
      keyType: "jwt_sub"
      bucketRegex: "^vip-"
  limitAlertProfiles:
    vip-jwt-buckets:
      minLimitAlertSeverity: "critical"
      limitAlertTypes: ["concurrency_queue_full"]
      limitAlertKeyTypes: ["jwt_sub"]
      limitAlertBucketClasses: ["vip-jwt"]
      limitAlertCooldown: "30m"
  notificationWebhooks:
    - name: "ops-events"
      url: "https://ops.example.com/hooks/iket"
      format: "slack"
      events: ["proposal.applied", "proposal.canary_aborted", "proposal.digest", "proposal.sla_stage_changed", "proposal.sla_resolved", "gateway.limit_alert_digest", "gateway.limit_alert", "gateway.limit_alert_opened", "gateway.limit_alert_stage_changed", "gateway.limit_alert_resolved", "gateway.policy_alert_digest", "gateway.policy_alert", "gateway.policy_alert_opened", "gateway.policy_alert_stage_changed", "gateway.policy_alert_resolved"]
      environments: ["prod", "staging"]
      timeout: "3s"
      retryCount: 2
      retryBackoff: "2s"
      signingSecret: "replace-me"
      signatureHeader: "X-Iket-Signature"
      timestampHeader: "X-Iket-Timestamp"
    - name: "ops-escalation"
      url: "https://pager.example.com/hooks/iket"
      events: ["proposal.sla_breach", "gateway.limit_alert"]
      environments: ["prod"]
      limitAlertProfile: "vip-jwt-buckets"
      minLimitAlertSeverity: "critical"
      limitAlertTypes: ["concurrency_queue_full"]
      limitAlertKeyTypes: ["jwt_sub"]
      limitAlertBucketClasses: ["vip-jwt"]
      limitAlertCooldown: "30m"
      minSLABreachTier: "critical"
      minSLABreachCount: 2
      minConsecutiveSLABreaches: 3
      minSLABreachDuration: "15m"
      slaBreachCooldown: "30m"
      timeout: "3s"
      retryCount: 2
      retryBackoff: "2s"

storage:
  mode: "postgres"
  postgres_url: "${IKET_POSTGRES_URL:-postgres://iket:iket@127.0.0.1:55432/iket?sslmode=disable}"
  mirror_files: true

plugins: {}
`

const hostEnvTemplate = `IKET_CONFIG=%s
IKET_SERVICES=%s
IKET_HTTP_PORT=%s
IKET_HTTPS_PORT=%s
IKET_ENROLLMENT_PORT=%s
IKET_POSTGRES_URL=postgres://iket:iket@127.0.0.1:55432/iket?sslmode=disable
TZ=%s
`

const hostSystemdTemplate = `[Unit]
Description=Iket Gateway
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
WorkingDirectory=%s
EnvironmentFile=-%s
ExecStart=%s --config %s --services %s
Restart=on-failure
RestartSec=5

[Install]
WantedBy=multi-user.target
`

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

func writeDockerScaffold(layout serverScaffoldLayout, imageName, adminPassword, httpPort, httpsPort, enrollmentPort, timezone, currentUID, currentGID string, withEnv, withSystemd bool) error {
	composeContent := fmt.Sprintf(prebuiltDockerComposeTemplate, imageName, httpPort, httpsPort, enrollmentPort, timezone)
	configContent := fmt.Sprintf(prebuiltConfigTemplate, adminPassword)
	envContent := fmt.Sprintf(prebuiltEnvTemplate, imageName, currentUID, currentGID, httpPort, httpsPort, enrollmentPort, timezone)
	systemdContent := fmt.Sprintf(dockerSystemdTemplate, layout.rootDir)

	if err := os.WriteFile(layout.composePath, []byte(composeContent), 0644); err != nil {
		return err
	}
	if err := os.WriteFile(layout.configPath, []byte(configContent), 0644); err != nil {
		return err
	}
	if err := os.WriteFile(layout.servicesPath, []byte(serviceConfigTemplate), 0644); err != nil {
		return err
	}
	if withEnv {
		if err := os.WriteFile(layout.envPath, []byte(envContent), 0644); err != nil {
			return err
		}
	}
	if withSystemd {
		if err := os.WriteFile(layout.systemdPath, []byte(systemdContent), 0644); err != nil {
			return err
		}
	}

	fmt.Printf("Generated Docker server scaffold in %s\n", layout.rootDir)
	fmt.Printf("  - %s\n", layout.composePath)
	fmt.Printf("  - %s\n", layout.configPath)
	fmt.Printf("  - %s\n", layout.servicesPath)
	if withEnv {
		fmt.Printf("  - %s\n", layout.envPath)
	}
	if withSystemd {
		fmt.Printf("  - %s\n", layout.systemdPath)
	}
	fmt.Printf("  - %s\n", layout.certsDir)
	fmt.Printf("  - %s\n", layout.logsDir)
	fmt.Println()
	fmt.Println("Next steps:")
	fmt.Printf("  1. Review %s and change the admin password.\n", layout.configPath)
	fmt.Printf("  2. Review %s and replace the example upstream/service routes.\n", layout.servicesPath)
	if withEnv {
		fmt.Printf("  3. Adjust %s if you want different ports, image tags, database credentials, or UID/GID mapping.\n", layout.envPath)
	}
	fmt.Printf("  4. Start Iket with: cd %s && docker compose up -d\n", layout.rootDir)
	fmt.Printf("  5. Docker also starts an internal PostgreSQL service for Iket on the compose network only, so no host PostgreSQL port is used by default.\n")
	fmt.Printf("  6. Wait for first boot to auto-generate TLS assets in %s (ca.crt, ca.key, server.crt, server.key).\n", layout.certsDir)
	if withSystemd {
		fmt.Printf("  7. Install the service with: sudo cp %s /etc/systemd/system/%s && sudo systemctl daemon-reload && sudo systemctl enable --now %s\n", layout.systemdPath, filepath.Base(layout.systemdPath), strings.TrimSuffix(filepath.Base(layout.systemdPath), ".service"))
	}
	fmt.Printf("  8. On the trusted server host, bootstrap the first local admin context with: iket setup docker --cert-dir %s --url https://<server>:8443\n", layout.certsDir)
	fmt.Printf("  9. Use enrollment tokens later for additional remote admins: iket enroll create-token --name <admin-name> --out ./enroll.json\n")
	return nil
}

func writeHostScaffold(layout serverScaffoldLayout, adminPassword, httpPort, httpsPort, enrollmentPort, timezone string, withEnv, withSystemd bool) error {
	configContent := fmt.Sprintf(
		hostConfigTemplate,
		httpPort,
		httpsPort,
		httpsPort,
		enrollmentPort,
		filepath.Join(layout.certsDir, "server.crt"),
		filepath.Join(layout.certsDir, "server.key"),
		filepath.Join(layout.certsDir, "ca.crt"),
		adminPassword,
	)
	envContent := fmt.Sprintf(hostEnvTemplate, layout.configPath, layout.servicesPath, httpPort, httpsPort, enrollmentPort, timezone)
	systemdContent := fmt.Sprintf(hostSystemdTemplate, layout.rootDir, layout.envPath, "/usr/local/bin/iket-server", layout.configPath, layout.servicesPath)

	if err := os.WriteFile(layout.configPath, []byte(configContent), 0644); err != nil {
		return err
	}
	if err := os.WriteFile(layout.servicesPath, []byte(serviceConfigTemplate), 0644); err != nil {
		return err
	}
	if withEnv {
		if err := os.WriteFile(layout.envPath, []byte(envContent), 0644); err != nil {
			return err
		}
	}
	if withSystemd {
		if err := os.WriteFile(layout.systemdPath, []byte(systemdContent), 0644); err != nil {
			return err
		}
	}

	fmt.Printf("Generated host server scaffold in %s\n", layout.rootDir)
	fmt.Printf("  - %s\n", layout.configPath)
	fmt.Printf("  - %s\n", layout.servicesPath)
	if withEnv {
		fmt.Printf("  - %s\n", layout.envPath)
	}
	if withSystemd {
		fmt.Printf("  - %s\n", layout.systemdPath)
	}
	fmt.Printf("  - %s\n", layout.certsDir)
	fmt.Printf("  - %s\n", layout.logsDir)
	fmt.Println()
	fmt.Println("Next steps:")
	fmt.Printf("  1. Review %s and change the admin password.\n", layout.configPath)
	fmt.Printf("  2. Review %s and replace the example upstream/service routes.\n", layout.servicesPath)
	if withEnv {
		fmt.Printf("  3. Adjust %s if you want different ports or PostgreSQL connection settings.\n", layout.envPath)
	}
	fmt.Printf("  4. Start Iket with: iket-server --config %s --services %s\n", layout.configPath, layout.servicesPath)
	fmt.Printf("  5. Wait for first boot to auto-generate TLS assets in %s (ca.crt, ca.key, server.crt, server.key).\n", layout.certsDir)
	if withSystemd {
		fmt.Printf("  6. Install the service with: sudo cp %s /etc/systemd/system/%s && sudo systemctl daemon-reload && sudo systemctl enable --now %s\n", layout.systemdPath, filepath.Base(layout.systemdPath), strings.TrimSuffix(filepath.Base(layout.systemdPath), ".service"))
	}
	fmt.Printf("  7. On the trusted server host, bootstrap the first local admin context with: iket setup docker --cert-dir %s --url https://<server>:8443\n", layout.certsDir)
	fmt.Printf("  8. Bootstrap remote admin machines later with enrollment: iket enroll create-token --name <admin-name> --out ./enroll.json\n")
	return nil
}
