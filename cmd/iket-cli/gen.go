package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"
)

const generatedDockerComposeTemplate = `version: "3.8"

services:
  postgres:
    image: ${IKET_POSTGRES_IMAGE:-postgres:16-bookworm}
    container_name: %s
    restart: unless-stopped
    environment:
      - POSTGRES_DB=${IKET_DB_NAME:-iket}
      - POSTGRES_USER=${IKET_DB_USER:-iket}
      - POSTGRES_PASSWORD=${IKET_DB_PASSWORD:-iket}
    volumes:
      - %s:/var/lib/postgresql/data
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U ${IKET_DB_USER:-iket} -d ${IKET_DB_NAME:-iket}"]
      interval: 10s
      timeout: 5s
      retries: 10

  iket:
    image: ${IKET_IMAGE:-%s}
    container_name: %s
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
  %s:
`

type dockerWizardAnswers struct {
	OutputDir           string
	DeploymentName      string
	ImageName           string
	AdminPassword       string
	HTTPPort            string
	HTTPSPort           string
	EnrollmentPort      string
	Timezone            string
	UID                 string
	GID                 string
	WithEnv             bool
	WithSystemd         bool
	Overwrite           bool
	SystemdName         string
	ServerNames         []string
	ServerIPs           []string
	EnableBasicAuth     bool
	GovernancePreset    string
	ServiceName         string
	ServiceHost         string
	ServiceBasePath     string
	RoutePath           string
	RouteMethods        []string
	AuthMode            string
	APIKeyHeaderName    string
	APIKeyClientID      string
	APIKeyClientName    string
	APIKeyClientKey     string
	APIKeyClientGroup   string
	APIKeyScopes        []string
	JWTAlgorithm        string
	JWTSecret           string
	JWTPublicKeyFile    string
	OAuth2IntrospectURL string
	OAuth2ClientID      string
	OAuth2ClientSecret  string
	EnableCORS          bool
	CORSOrigins         []string
	EnableRateLimit     bool
	RateLimitRPS        float64
	RateLimitBurst      int
	Services            []generatedServiceAnswers
	OutputMode          string
}

type generatedServiceAnswers struct {
	Name      string
	Host      string
	BasePath  string
	Group     string
	Scopes    []string
	Routes    []generatedRouteAnswers
	AuthMode  string
	AuthLabel string
}

type generatedRouteAnswers struct {
	Path                     string
	Methods                  []string
	Protocol                 string
	RequireAuth              bool
	AuthPlugin               string
	Scopes                   []string
	Timeout                  string
	StripPath                bool
	EnableCORS               bool
	CORSOrigins              []string
	EnableRateLimit          bool
	RateLimitRPS             float64
	RateLimitBurst           int
	EnableConcurrencyLimit   bool
	ConcurrencyMaxInFlight   int
	ConcurrencyQueueTimeout  string
	ConcurrencyMaxQueueDepth int
}

type generatedScaffoldBundle struct {
	RootDir string
	Files   map[string]string
}

type dockerWizardWarning struct {
	Category string
	Message  string
}

type genWizardOptions struct {
	PresetPath          string
	SavePresetPath      string
	AutoApprove         bool
	PresetOverrides     []string
	EnvPrefix           string
	FailOnWarnings      []string
	WarningReport       string
	WarningReportFormat string
	PrintWarningSummary string
}

var supportedDockerWarningCategories = []string{"security", "deployment", "local-dev"}

func initGenCmd(rootCmd *cobra.Command) {
	var (
		dockerMode bool
		hostMode   bool
		options    genWizardOptions
	)

	genCmd := &cobra.Command{
		Use:   "gen",
		Short: "Generate starter deployment scaffolds with a wizard",
		Long:  buildGenCommandLongHelp(),
		RunE: func(cmd *cobra.Command, args []string) error {
			if hostMode {
				return fmt.Errorf("host mode is not implemented yet; use --docker for the Docker wizard")
			}
			if !dockerMode {
				return fmt.Errorf("choose a generator target, for example: iket gen --docker")
			}
			return runDockerGenerationWizard(options)
		},
	}

	genCmd.Flags().BoolVar(&dockerMode, "docker", false, "Generate a Docker deployment scaffold with an interactive wizard")
	genCmd.Flags().BoolVar(&hostMode, "host", false, "Reserved for future host-mode generation")
	genCmd.Flags().StringVar(&options.PresetPath, "preset", "", "Load advanced Docker wizard defaults from a YAML preset file")
	genCmd.Flags().StringVar(&options.SavePresetPath, "save-preset", "", "Save the final advanced Docker wizard answers to a YAML preset file")
	genCmd.Flags().BoolVarP(&options.AutoApprove, "yes", "y", false, "Run non-interactively with a preset-backed advanced configuration")
	genCmd.Flags().StringArrayVar(&options.PresetOverrides, "set", nil, "Override common generator fields inline with key=value, for example --set deployment-name=team-a --set http-port=8080")
	genCmd.Flags().StringVar(&options.EnvPrefix, "from-env", "", "Load generator overrides from environment variables with the given prefix, for example --from-env IKET_GEN_")
	genCmd.Flags().StringArrayVar(&options.FailOnWarnings, "fail-on-warning", nil, "Fail generation when matching warnings are present. Use all or categories: security, deployment, local-dev")
	genCmd.Flags().StringVar(&options.WarningReport, "warning-report", "", "Write a warnings review report to a file before generation continues")
	genCmd.Flags().StringVar(&options.WarningReportFormat, "warning-report-format", "markdown", "Warning report format: markdown or json")
	genCmd.Flags().StringVar(&options.PrintWarningSummary, "print-warning-summary", "", "Print warning data to stdout in markdown or json before generation continues")
	initGenPresetCmd(genCmd)
	rootCmd.AddCommand(genCmd)
}

func initGenPresetCmd(genCmd *cobra.Command) {
	var (
		dockerTemplate bool
		outputPath     string
		stdoutMode     bool
		inspectPath    string
		authMode       string
		emptyServices  bool
		overrides      []string
		envPrefix      string
	)

	presetCmd := &cobra.Command{
		Use:   "preset",
		Short: "Create or inspect generator preset files",
		Long:  buildGenPresetCommandLongHelp(),
		RunE: func(cmd *cobra.Command, args []string) error {
			if strings.TrimSpace(inspectPath) != "" {
				return inspectDockerWizardPreset(inspectPath)
			}
			if !dockerTemplate {
				return fmt.Errorf("choose a preset action, for example: iket gen preset --docker")
			}
			return writeDockerWizardPresetTemplate(outputPath, stdoutMode, authMode, !emptyServices, overrides, envPrefix)
		},
	}

	presetCmd.Flags().BoolVar(&dockerTemplate, "docker", false, "Create a Docker generator preset template")
	presetCmd.Flags().StringVar(&outputPath, "output", "", "Write the preset template to a file")
	presetCmd.Flags().BoolVar(&stdoutMode, "stdout", false, "Print the preset template to stdout")
	presetCmd.Flags().StringVar(&inspectPath, "inspect", "", "Inspect an existing Docker generator preset file")
	presetCmd.Flags().StringVar(&authMode, "auth-mode", "", "Shape the Docker preset template for a specific auth mode: public, apikey, jwt, oauth2")
	presetCmd.Flags().BoolVar(&emptyServices, "empty-services", false, "Generate a cleaner preset without the starter example service and route")
	presetCmd.Flags().StringArrayVar(&overrides, "set", nil, "Override common preset fields inline with key=value, for example --set deployment-name=team-a --set http-port=8080")
	presetCmd.Flags().StringVar(&envPrefix, "from-env", "", "Load preset overrides from environment variables with the given prefix, for example --from-env IKET_PRESET_")
	genCmd.AddCommand(presetCmd)
}

func generateBasicDockerScaffold(outputDir string, outputMode string) error {
	rootDir, err := filepath.Abs(strings.TrimSpace(outputDir))
	if err != nil {
		return err
	}
	layout := newServerScaffoldLayout(rootDir, normalizeSystemdName("", "docker"))
	bundle := buildBasicDockerBundle(layout)
	return emitScaffoldBundle(layout, bundle, normalizeOutputMode(outputMode), false)
}

func buildGenCommandLongHelp() string {
	return "Launch an interactive generator for Docker-first Iket deployments, including config.yaml and service.yaml scaffolds.\n\n" +
		"Supported override keys for `--set` and `--from-env`:\n  - " + strings.Join(supportedDockerPresetOverrideKeys, "\n  - ") + "\n\n" +
		"Auth requirements:\n" + formatDockerAuthRequirementsBlock("  ") + "\n" +
		"Preflight checks:\n" + formatDockerPreflightChecksBlock("  ") + "\n" +
		"Warning policy:\n" +
		"  - `--fail-on-warning all` blocks generation on any warning\n" +
		"  - `--fail-on-warning security` blocks generation only on security warnings\n" +
		"  - `--warning-report ./warnings.md` writes a review artifact for local runs or CI\n" +
		"  - `--warning-report-format json` emits machine-readable warnings for CI parsing\n" +
		"  - `--print-warning-summary json` prints the warning payload to stdout\n" +
		"  - categories: " + strings.Join(supportedDockerWarningCategories, ", ") + "\n\n" +
		"Examples:\n" +
		"  iket gen --docker --preset ./presets/base.yaml --set deployment-name=team-a --set http-port=8088 --yes\n" +
		"  iket gen --docker --preset ./presets/base.yaml --from-env IKET_GEN_ --yes\n" +
		"  iket gen --docker --preset ./presets/base.yaml --fail-on-warning security --warning-report ./warnings.json --warning-report-format json --yes\n" +
		"  iket gen --docker --preset ./presets/base.yaml --print-warning-summary json --yes"
}

func writeAdvancedDockerScaffold(answers dockerWizardAnswers) error {
	rootDir, err := filepath.Abs(strings.TrimSpace(answers.OutputDir))
	if err != nil {
		return err
	}
	layout := newServerScaffoldLayout(rootDir, normalizeSystemdName(answers.SystemdName, "docker"))
	bundle, err := buildAdvancedDockerBundle(layout, answers)
	if err != nil {
		return err
	}
	return emitScaffoldBundle(layout, bundle, normalizeOutputMode(answers.OutputMode), answers.Overwrite)
}

func buildBasicDockerBundle(layout serverScaffoldLayout) generatedScaffoldBundle {
	return generatedScaffoldBundle{
		RootDir: layout.rootDir,
		Files: map[string]string{
			layout.composePath:  fmt.Sprintf(prebuiltDockerComposeTemplate, "bhangun/iket:latest", "7100", "8443", "9443", "UTC"),
			layout.configPath:   fmt.Sprintf(prebuiltConfigTemplate, "change-this-password"),
			layout.servicesPath: serviceConfigTemplate,
			layout.envPath:      fmt.Sprintf(prebuiltEnvTemplate, "bhangun/iket:latest", fmt.Sprintf("%d", os.Getuid()), fmt.Sprintf("%d", os.Getgid()), "7100", "8443", "9443", "UTC"),
		},
	}
}

func buildAdvancedDockerBundle(layout serverScaffoldLayout, answers dockerWizardAnswers) (generatedScaffoldBundle, error) {
	composeContent := renderGeneratedDockerCompose(answers)
	configContent, err := buildGeneratedDockerConfigYAML(answers)
	if err != nil {
		return generatedScaffoldBundle{}, err
	}
	serviceContent, err := buildGeneratedServiceYAML(answers)
	if err != nil {
		return generatedScaffoldBundle{}, err
	}
	envContent := fmt.Sprintf(prebuiltEnvTemplate, answers.ImageName, answers.UID, answers.GID, answers.HTTPPort, answers.HTTPSPort, answers.EnrollmentPort, answers.Timezone)
	systemdContent := fmt.Sprintf(dockerSystemdTemplate, layout.rootDir)

	files := map[string]string{
		layout.composePath:  composeContent,
		layout.configPath:   configContent,
		layout.servicesPath: serviceContent,
	}
	if answers.WithEnv {
		files[layout.envPath] = envContent
	}
	if answers.WithSystemd {
		files[layout.systemdPath] = systemdContent
	}

	return generatedScaffoldBundle{
		RootDir: layout.rootDir,
		Files:   files,
	}, nil
}

func emitScaffoldBundle(layout serverScaffoldLayout, bundle generatedScaffoldBundle, mode string, overwrite bool) error {
	switch normalizeOutputMode(mode) {
	case "preview":
		printScaffoldBundle(bundle, false)
		return nil
	case "stdout":
		printScaffoldBundle(bundle, true)
		return nil
	default:
		return writeScaffoldBundle(layout, bundle, overwrite)
	}
}

func writeScaffoldBundle(layout serverScaffoldLayout, bundle generatedScaffoldBundle, overwrite bool) error {
	for _, dir := range []string{layout.rootDir, layout.configDir, layout.certsDir, layout.logsDir} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return err
		}
	}
	withEnv := bundleHasPath(bundle, layout.envPath)
	withSystemd := bundleHasPath(bundle, layout.systemdPath)
	if err := ensureScaffoldTargets(layout, withEnv, withSystemd, overwrite); err != nil {
		return err
	}
	paths := sortedBundlePaths(bundle)
	for _, path := range paths {
		if err := os.WriteFile(path, []byte(bundle.Files[path]), 0644); err != nil {
			return err
		}
	}

	fmt.Printf("Generated Docker scaffold in %s\n", layout.rootDir)
	for _, path := range paths {
		fmt.Printf("  - %s\n", path)
	}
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
	fmt.Printf("  1. Review %s for your generated security, governance, and plugin settings.\n", layout.configPath)
	fmt.Printf("  2. Review %s for the starter service and route policy scaffold.\n", layout.servicesPath)
	fmt.Printf("  3. Start Iket with: cd %s && docker compose up -d\n", layout.rootDir)
	fmt.Printf("  4. Wait for first boot to auto-generate TLS assets in %s.\n", layout.certsDir)
	fmt.Printf("  5. Bootstrap your first trusted admin context with: iket setup docker --cert-dir %s --url https://<server>:8443\n", layout.certsDir)
	return nil
}

func printScaffoldBundle(bundle generatedScaffoldBundle, stdoutOnly bool) {
	paths := sortedBundlePaths(bundle)
	if !stdoutOnly {
		fmt.Printf("Preview Docker scaffold for %s\n", bundle.RootDir)
		fmt.Println("----------------------------------------")
	}
	for _, path := range paths {
		rel := path
		if bundle.RootDir != "" {
			if short, err := filepath.Rel(bundle.RootDir, path); err == nil {
				rel = short
			}
		}
		fmt.Printf("=== %s ===\n%s\n", rel, strings.TrimRight(bundle.Files[path], "\n"))
		if !strings.HasSuffix(bundle.Files[path], "\n") {
			fmt.Println()
		}
	}
}

func sortedBundlePaths(bundle generatedScaffoldBundle) []string {
	paths := make([]string, 0, len(bundle.Files))
	for path := range bundle.Files {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	return paths
}

func bundleHasPath(bundle generatedScaffoldBundle, path string) bool {
	_, ok := bundle.Files[path]
	return ok
}

func normalizeOutputMode(mode string) string {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case "preview", "stdout":
		return strings.ToLower(strings.TrimSpace(mode))
	default:
		return "write"
	}
}

func ensureScaffoldTargets(layout serverScaffoldLayout, withEnv, withSystemd, overwrite bool) error {
	if overwrite {
		return nil
	}
	paths := []string{layout.composePath, layout.configPath, layout.servicesPath}
	if withEnv {
		paths = append(paths, layout.envPath)
	}
	if withSystemd {
		paths = append(paths, layout.systemdPath)
	}
	for _, path := range paths {
		if _, err := os.Stat(path); err == nil {
			return fmt.Errorf("%s already exists; rerun the generator and allow overwrite or choose a different output directory", path)
		}
	}
	return nil
}

func renderGeneratedDockerCompose(answers dockerWizardAnswers) string {
	deploymentName := normalizeDeploymentName(answers.DeploymentName)
	postgresName := deploymentName + "-postgres"
	volumeName := deploymentName + "-postgres-data"
	return fmt.Sprintf(
		generatedDockerComposeTemplate,
		postgresName,
		volumeName,
		answers.ImageName,
		deploymentName,
		answers.HTTPPort,
		answers.HTTPSPort,
		answers.EnrollmentPort,
		answers.Timezone,
		volumeName,
	)
}

func buildGeneratedDockerConfigYAML(answers dockerWizardAnswers) (string, error) {
	configText := fmt.Sprintf(prebuiltConfigTemplate, answers.AdminPassword)
	var cfg map[string]interface{}
	if err := yaml.Unmarshal([]byte(configText), &cfg); err != nil {
		return "", err
	}

	security := ensureMap(cfg, "security")
	tls := ensureMap(security, "tls")
	tls["serverNames"] = answers.ServerNames
	tls["serverIPs"] = answers.ServerIPs

	if answers.EnableBasicAuth {
		security["enableBasicAuth"] = true
		security["basicAuthUsers"] = map[string]interface{}{"admin": answers.AdminPassword}
	} else {
		security["enableBasicAuth"] = false
		security["basicAuthUsers"] = map[string]interface{}{}
	}

	plugins := ensureMap(cfg, "plugins")
	for key := range plugins {
		delete(plugins, key)
	}

	if answers.AuthMode == "apikey" {
		plugins["apikey"] = map[string]interface{}{
			"enabled":     true,
			"header_name": answers.APIKeyHeaderName,
			"query_param": "api_key",
			"clients": []map[string]interface{}{{
				"id":     answers.APIKeyClientID,
				"name":   answers.APIKeyClientName,
				"key":    answers.APIKeyClientKey,
				"group":  answers.APIKeyClientGroup,
				"scopes": answers.APIKeyScopes,
			}},
		}
	} else if answers.AuthMode == "jwt" {
		algorithms := []string{answers.JWTAlgorithm}
		plugins["jwt"] = map[string]interface{}{
			"enabled":    true,
			"algorithms": algorithms,
		}
		if strings.EqualFold(strings.TrimSpace(answers.JWTAlgorithm), "HS256") {
			plugins["jwt"].(map[string]interface{})["secret"] = answers.JWTSecret
		} else {
			plugins["jwt"].(map[string]interface{})["public_key_file"] = answers.JWTPublicKeyFile
		}
		security["jwt"] = map[string]interface{}{
			"enabled":    true,
			"algorithms": algorithms,
			"required":   false,
		}
		if strings.EqualFold(strings.TrimSpace(answers.JWTAlgorithm), "HS256") {
			security["jwt"].(map[string]interface{})["secret"] = answers.JWTSecret
		} else {
			security["jwt"].(map[string]interface{})["publicKeyFile"] = answers.JWTPublicKeyFile
		}
	} else if answers.AuthMode == "oauth2" {
		plugins["oauth2"] = map[string]interface{}{
			"enabled":        true,
			"introspect_url": answers.OAuth2IntrospectURL,
			"client_id":      answers.OAuth2ClientID,
			"client_secret":  answers.OAuth2ClientSecret,
		}
	}

	applyGovernancePreset(ensureMap(security, "mutationPolicy"), answers.GovernancePreset)

	bytes, err := yaml.Marshal(cfg)
	if err != nil {
		return "", err
	}
	return string(bytes), nil
}

func buildGeneratedServiceYAML(answers dockerWizardAnswers) (string, error) {
	services := buildGeneratedServices(answers)

	payload := map[string]interface{}{
		"version":  1,
		"services": services,
	}

	bytes, err := yaml.Marshal(payload)
	if err != nil {
		return "", err
	}
	return string(bytes), nil
}

func validateDockerWizardAnswers(answers dockerWizardAnswers) error {
	if strings.TrimSpace(answers.ImageName) == "" {
		return fmt.Errorf("generator validation: image name is required")
	}
	ports := []string{
		strings.TrimSpace(answers.HTTPPort),
		strings.TrimSpace(answers.HTTPSPort),
		strings.TrimSpace(answers.EnrollmentPort),
	}
	seenPorts := map[string]struct{}{}
	for _, port := range ports {
		if port == "" {
			return fmt.Errorf("generator validation: http, https, and enrollment ports are required")
		}
		if _, err := strconv.Atoi(port); err != nil {
			return fmt.Errorf("generator validation: port %q must be numeric", port)
		}
		if _, exists := seenPorts[port]; exists {
			return fmt.Errorf("generator validation: ports must be unique; %s is duplicated", port)
		}
		seenPorts[port] = struct{}{}
	}

	switch strings.ToLower(strings.TrimSpace(answers.AuthMode)) {
	case "public":
	case "apikey":
		if strings.TrimSpace(answers.APIKeyHeaderName) == "" {
			return fmt.Errorf("generator validation: api key auth requires api-key-header-name")
		}
		if strings.TrimSpace(answers.APIKeyClientID) == "" || strings.TrimSpace(answers.APIKeyClientKey) == "" {
			return fmt.Errorf("generator validation: api key auth requires api-key-client-id and api-key-client-key")
		}
	case "jwt":
		algorithm := strings.ToUpper(strings.TrimSpace(answers.JWTAlgorithm))
		if algorithm != "HS256" && algorithm != "RS256" {
			return fmt.Errorf("generator validation: jwt auth requires jwt-algorithm to be HS256 or RS256")
		}
		if algorithm == "HS256" && strings.TrimSpace(answers.JWTSecret) == "" {
			return fmt.Errorf("generator validation: jwt HS256 auth requires jwt-secret")
		}
		if algorithm == "RS256" && strings.TrimSpace(answers.JWTPublicKeyFile) == "" {
			return fmt.Errorf("generator validation: jwt RS256 auth requires jwt-public-key-file")
		}
	case "oauth2":
		if strings.TrimSpace(answers.OAuth2IntrospectURL) == "" || strings.TrimSpace(answers.OAuth2ClientID) == "" || strings.TrimSpace(answers.OAuth2ClientSecret) == "" {
			return fmt.Errorf("generator validation: oauth2 auth requires oauth2-introspect-url, oauth2-client-id, and oauth2-client-secret")
		}
	default:
		return fmt.Errorf("generator validation: unsupported auth mode %q", answers.AuthMode)
	}

	services := answers.Services
	if len(services) == 0 {
		services = []generatedServiceAnswers{defaultGeneratedService(answers)}
	}
	for _, service := range services {
		if strings.TrimSpace(service.Name) == "" || strings.TrimSpace(service.Host) == "" {
			return fmt.Errorf("generator validation: each service requires a name and host")
		}
		routes := service.Routes
		if len(routes) == 0 {
			routes = []generatedRouteAnswers{defaultGeneratedRoute(answers, service.AuthMode)}
		}
		for _, route := range routes {
			if len(route.Methods) == 0 {
				return fmt.Errorf("generator validation: each route requires at least one method")
			}
			if route.RequireAuth && strings.TrimSpace(route.AuthPlugin) == "" {
				return fmt.Errorf("generator validation: protected routes require an auth plugin")
			}
		}
	}

	return nil
}

func buildGeneratedServices(answers dockerWizardAnswers) []map[string]interface{} {
	serviceAnswers := answers.Services
	if len(serviceAnswers) == 0 {
		serviceAnswers = []generatedServiceAnswers{defaultGeneratedService(answers)}
	}

	services := make([]map[string]interface{}, 0, len(serviceAnswers))
	for _, svc := range serviceAnswers {
		routeAnswers := svc.Routes
		if len(routeAnswers) == 0 {
			routeAnswers = []generatedRouteAnswers{defaultGeneratedRoute(answers, svc.AuthMode)}
		}

		routes := make([]map[string]interface{}, 0, len(routeAnswers))
		for _, routeAnswer := range routeAnswers {
			route := map[string]interface{}{
				"path":    normalizePath(routeAnswer.Path, true),
				"methods": routeAnswer.Methods,
			}
			if protocol := strings.TrimSpace(strings.ToLower(routeAnswer.Protocol)); protocol != "" && protocol != "http" {
				route["protocol"] = protocol
			}
			if timeout := strings.TrimSpace(routeAnswer.Timeout); timeout != "" {
				route["timeout"] = timeout
			}
			if routeAnswer.StripPath {
				route["stripPath"] = true
			}

			if routeAnswer.RequireAuth {
				route["requireAuth"] = true
				if strings.TrimSpace(routeAnswer.AuthPlugin) != "" {
					route["auth_plugin"] = routeAnswer.AuthPlugin
				}
				if len(routeAnswer.Scopes) > 0 {
					route["scopes"] = routeAnswer.Scopes
				}
			} else {
				route["requireAuth"] = false
			}

			if routeAnswer.EnableCORS {
				allowedHeaders := []string{"Content-Type", "Authorization"}
				if answers.AuthMode == "apikey" && strings.TrimSpace(answers.APIKeyHeaderName) != "" {
					allowedHeaders = append(allowedHeaders, answers.APIKeyHeaderName)
				}
				route["cors"] = map[string]interface{}{
					"allowedOrigins": routeAnswer.CORSOrigins,
					"allowedMethods": routeAnswer.Methods,
					"allowedHeaders": allowedHeaders,
					"maxAge":         600,
				}
			}

			if routeAnswer.EnableRateLimit {
				route["rateLimitPolicy"] = map[string]interface{}{
					"requestsPerSecond": routeAnswer.RateLimitRPS,
					"burst":             routeAnswer.RateLimitBurst,
				}
			}
			if routeAnswer.EnableConcurrencyLimit {
				route["concurrencyLimitPolicy"] = map[string]interface{}{
					"maxInFlight":   routeAnswer.ConcurrencyMaxInFlight,
					"queueTimeout":  routeAnswer.ConcurrencyQueueTimeout,
					"maxQueueDepth": routeAnswer.ConcurrencyMaxQueueDepth,
				}
			}

			routes = append(routes, route)
		}

		service := map[string]interface{}{
			"name":      svc.Name,
			"host":      svc.Host,
			"base_path": normalizePath(svc.BasePath, true),
			"routes":    routes,
		}

		if strings.TrimSpace(svc.Group) != "" {
			service["group"] = svc.Group
		}
		if len(svc.Scopes) > 0 {
			service["scopes"] = svc.Scopes
		}

		services = append(services, service)
	}

	return services
}

func applyGovernancePreset(policy map[string]interface{}, preset string) {
	switch strings.TrimSpace(strings.ToLower(preset)) {
	case "strict":
		policy["enabled"] = true
		policy["enforcedScopes"] = []string{"all"}
		policy["requireLabel"] = true
		policy["requireNoteForHighImpact"] = true
		policy["requireChangeRefForHighImpact"] = true
		policy["requireDifferentReviewerForProposals"] = true
		policy["minApproversForHighImpactProposals"] = 1
	case "standard":
		policy["enabled"] = true
		policy["enforcedScopes"] = []string{"all"}
		policy["requireLabel"] = true
		policy["requireNoteForHighImpact"] = false
		policy["requireChangeRefForHighImpact"] = false
		policy["requireDifferentReviewerForProposals"] = false
		policy["minApproversForHighImpactProposals"] = 0
	default:
		policy["enabled"] = false
	}
}

func ensureMap(root map[string]interface{}, key string) map[string]interface{} {
	if value, ok := root[key].(map[string]interface{}); ok {
		return value
	}
	next := map[string]interface{}{}
	root[key] = next
	return next
}

func printAdvancedDockerSummary(answers dockerWizardAnswers) {
	fmt.Println()
	fmt.Println("Generation summary")
	fmt.Println("------------------")
	fmt.Print(formatAdvancedDockerSummary(answers))
	fmt.Println()
}

func formatAdvancedDockerSummary(answers dockerWizardAnswers) string {
	var builder strings.Builder

	fmt.Fprintf(&builder, "Output\n")
	fmt.Fprintf(&builder, "  mode: %s\n", normalizeOutputMode(answers.OutputMode))
	fmt.Fprintf(&builder, "  directory: %s\n", strings.TrimSpace(answers.OutputDir))
	fmt.Fprintf(&builder, "  overwrite: %t\n", answers.Overwrite)

	fmt.Fprintf(&builder, "Deployment\n")
	fmt.Fprintf(&builder, "  name: %s\n", normalizeDeploymentName(answers.DeploymentName))
	fmt.Fprintf(&builder, "  image: %s\n", strings.TrimSpace(answers.ImageName))
	fmt.Fprintf(&builder, "  timezone: %s\n", strings.TrimSpace(answers.Timezone))
	fmt.Fprintf(&builder, "  ports: http=%s https=%s enrollment=%s\n", strings.TrimSpace(answers.HTTPPort), strings.TrimSpace(answers.HTTPSPort), strings.TrimSpace(answers.EnrollmentPort))
	fmt.Fprintf(&builder, "  port requirements: http/https/enrollment ports must be numeric and unique\n")
	fmt.Fprintf(&builder, "  env file: %t\n", answers.WithEnv)
	fmt.Fprintf(&builder, "  systemd: %t\n", answers.WithSystemd)
	if answers.WithSystemd {
		fmt.Fprintf(&builder, "  systemd file: %s\n", normalizeSystemdName(answers.SystemdName, "docker"))
	}

	fmt.Fprintf(&builder, "Security\n")
	fmt.Fprintf(&builder, "  auth mode: %s\n", strings.TrimSpace(answers.AuthMode))
	fmt.Fprintf(&builder, "  global basic auth: %t\n", answers.EnableBasicAuth)
	fmt.Fprintf(&builder, "  governance: %s\n", strings.TrimSpace(answers.GovernancePreset))
	fmt.Fprintf(&builder, "  tls names: %s\n", strings.Join(answers.ServerNames, ", "))
	fmt.Fprintf(&builder, "  tls ips: %s\n", strings.Join(answers.ServerIPs, ", "))
	fmt.Fprintf(&builder, "  requirements: %s\n", dockerAuthRequirementSummary(strings.TrimSpace(answers.AuthMode)))

	switch strings.TrimSpace(answers.AuthMode) {
	case "apikey":
		fmt.Fprintf(&builder, "  api key header: %s\n", strings.TrimSpace(answers.APIKeyHeaderName))
		fmt.Fprintf(&builder, "  bootstrap client: %s (%s)\n", strings.TrimSpace(answers.APIKeyClientID), strings.TrimSpace(answers.APIKeyClientGroup))
		if len(answers.APIKeyScopes) > 0 {
			fmt.Fprintf(&builder, "  scopes: %s\n", strings.Join(answers.APIKeyScopes, ", "))
		}
	case "jwt":
		fmt.Fprintf(&builder, "  jwt algorithm: %s\n", strings.TrimSpace(answers.JWTAlgorithm))
		if strings.EqualFold(strings.TrimSpace(answers.JWTAlgorithm), "HS256") {
			fmt.Fprintf(&builder, "  jwt secret: configured\n")
		} else {
			fmt.Fprintf(&builder, "  jwt public key file: %s\n", strings.TrimSpace(answers.JWTPublicKeyFile))
		}
		if len(answers.APIKeyScopes) > 0 {
			fmt.Fprintf(&builder, "  scopes: %s\n", strings.Join(answers.APIKeyScopes, ", "))
		}
	case "oauth2":
		fmt.Fprintf(&builder, "  oauth2 introspection: %s\n", strings.TrimSpace(answers.OAuth2IntrospectURL))
		fmt.Fprintf(&builder, "  oauth2 client id: %s\n", strings.TrimSpace(answers.OAuth2ClientID))
		if len(answers.APIKeyScopes) > 0 {
			fmt.Fprintf(&builder, "  scopes: %s\n", strings.Join(answers.APIKeyScopes, ", "))
		}
	}

	services := answers.Services
	if len(services) == 0 {
		services = []generatedServiceAnswers{defaultGeneratedService(answers)}
	}
	fmt.Fprintf(&builder, "Services (%d)\n", len(services))
	fmt.Fprintf(&builder, "  requirements: each service needs a name and host; each route needs methods; protected routes need auth_plugin\n")
	for idx, service := range services {
		fmt.Fprintf(&builder, "  %d. %s -> %s%s\n", idx+1, strings.TrimSpace(service.Name), strings.TrimSpace(service.Host), normalizePath(service.BasePath, true))
		if strings.TrimSpace(service.Group) != "" {
			fmt.Fprintf(&builder, "     group: %s\n", strings.TrimSpace(service.Group))
		}
		if len(service.Scopes) > 0 {
			fmt.Fprintf(&builder, "     scopes: %s\n", strings.Join(service.Scopes, ", "))
		}

		routes := service.Routes
		if len(routes) == 0 {
			routes = []generatedRouteAnswers{defaultGeneratedRoute(answers, service.AuthMode)}
		}
		for routeIdx, route := range routes {
			fmt.Fprintf(&builder, "     route %d: %s %s", routeIdx+1, strings.Join(route.Methods, ","), normalizePath(route.Path, true))
			if protocol := strings.TrimSpace(route.Protocol); protocol != "" && protocol != "http" {
				fmt.Fprintf(&builder, " [%s]", protocol)
			}
			if route.RequireAuth && strings.TrimSpace(route.AuthPlugin) != "" {
				fmt.Fprintf(&builder, " auth=%s", strings.TrimSpace(route.AuthPlugin))
			}
			if route.EnableRateLimit {
				fmt.Fprintf(&builder, " ratelimit=%.0frps/%d", route.RateLimitRPS, route.RateLimitBurst)
			}
			if route.EnableConcurrencyLimit {
				fmt.Fprintf(&builder, " concurrency=%d", route.ConcurrencyMaxInFlight)
			}
			if route.EnableCORS {
				fmt.Fprintf(&builder, " cors")
			}
			fmt.Fprintf(&builder, "\n")
		}
	}

	warnings := collectDockerWizardWarnings(answers)
	if len(warnings) > 0 {
		fmt.Fprintf(&builder, "Warnings (%d)\n", len(warnings))
		grouped := groupDockerWizardWarnings(warnings)
		for _, category := range supportedDockerWarningCategories {
			items := grouped[category]
			if len(items) == 0 {
				continue
			}
			fmt.Fprintf(&builder, "  %s (%d)\n", category, len(items))
			for _, warning := range items {
				fmt.Fprintf(&builder, "    - %s\n", warning.Message)
			}
		}
	}

	return builder.String()
}

func dockerAuthRequirementSummary(authMode string) string {
	switch strings.ToLower(strings.TrimSpace(authMode)) {
	case "public":
		return "no extra auth fields required"
	case "apikey":
		return "requires api-key-header-name, api-key-client-id, and api-key-client-key"
	case "jwt":
		return "requires jwt-algorithm plus jwt-secret for HS256 or jwt-public-key-file for RS256"
	case "oauth2":
		return "requires oauth2-introspect-url, oauth2-client-id, and oauth2-client-secret"
	default:
		return "unsupported auth mode"
	}
}

func formatDockerAuthRequirementsBlock(indent string) string {
	lines := []string{
		indent + "- public: no extra auth fields required",
		indent + "- apikey: requires api-key-header-name, api-key-client-id, and api-key-client-key",
		indent + "- jwt: requires jwt-algorithm plus jwt-secret for HS256 or jwt-public-key-file for RS256",
		indent + "- oauth2: requires oauth2-introspect-url, oauth2-client-id, and oauth2-client-secret",
	}
	return strings.Join(lines, "\n") + "\n"
}

func formatDockerPreflightChecksBlock(indent string) string {
	lines := []string{
		indent + "- image-name must be set",
		indent + "- http-port, https-port, and enrollment-port must be numeric and unique",
		indent + "- each service needs a name and host",
		indent + "- each route needs at least one method",
		indent + "- protected routes must declare an auth_plugin",
	}
	return strings.Join(lines, "\n") + "\n"
}

func defaultGeneratedService(answers dockerWizardAnswers) generatedServiceAnswers {
	service := generatedServiceAnswers{
		Name:     answers.ServiceName,
		Host:     answers.ServiceHost,
		BasePath: answers.ServiceBasePath,
		AuthMode: answers.AuthMode,
	}
	if authModeUsesServiceIdentity(answers.AuthMode) {
		service.Group = answers.APIKeyClientGroup
		service.Scopes = append([]string(nil), answers.APIKeyScopes...)
	}
	return service
}

func defaultGeneratedRoute(answers dockerWizardAnswers, authMode string) generatedRouteAnswers {
	route := generatedRouteAnswers{
		Path:                     answers.RoutePath,
		Methods:                  append([]string(nil), answers.RouteMethods...),
		Protocol:                 "http",
		RequireAuth:              authModeRequiresRouteAuth(authMode),
		Timeout:                  "15s",
		StripPath:                false,
		EnableCORS:               answers.EnableCORS,
		CORSOrigins:              append([]string(nil), answers.CORSOrigins...),
		EnableRateLimit:          answers.EnableRateLimit,
		RateLimitRPS:             answers.RateLimitRPS,
		RateLimitBurst:           answers.RateLimitBurst,
		EnableConcurrencyLimit:   false,
		ConcurrencyMaxInFlight:   10,
		ConcurrencyQueueTimeout:  "250ms",
		ConcurrencyMaxQueueDepth: 20,
	}
	switch authMode {
	case "apikey":
		route.AuthPlugin = "apikey"
		route.Scopes = append([]string(nil), answers.APIKeyScopes...)
	case "jwt":
		route.AuthPlugin = "jwt"
		route.Scopes = append([]string(nil), answers.APIKeyScopes...)
	case "oauth2":
		route.AuthPlugin = "oauth2"
		route.Scopes = append([]string(nil), answers.APIKeyScopes...)
	}
	return route
}

func authModeRequiresRouteAuth(mode string) bool {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case "apikey", "jwt", "oauth2":
		return true
	default:
		return false
	}
}

func authModeUsesServiceIdentity(mode string) bool {
	return authModeRequiresRouteAuth(mode)
}

func normalizePath(value string, allowRoot bool) string {
	value = strings.TrimSpace(value)
	if value == "" {
		if allowRoot {
			return "/"
		}
		return ""
	}
	if !strings.HasPrefix(value, "/") {
		value = "/" + value
	}
	if value != "/" {
		value = strings.TrimRight(value, "/")
	}
	return value
}

func normalizeDeploymentName(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	if value == "" {
		return "iket"
	}
	replacer := strings.NewReplacer(" ", "-", "_", "-", "/", "-", "\\", "-", ".", "-")
	value = replacer.Replace(value)
	value = strings.Trim(value, "-")
	if value == "" {
		return "iket"
	}
	return value
}
