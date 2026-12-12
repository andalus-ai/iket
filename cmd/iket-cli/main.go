package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

var (
	apiClient     *APIClient
	cliConfig     *CLIConfig
	force         bool
	dryRun        bool
	revisionLabel string
	revisionNote  string
	changeRef     string
)

var rootCmd = &cobra.Command{
	Use:   "iket",
	Short: "Iket Gateway management CLI",
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		topLevel := topLevelCommandName(cmd)
		if topLevel == "cert" || topLevel == "setup" || topLevel == "context" || topLevel == "enroll" || topLevel == "server" || topLevel == "docker" || topLevel == "simulate" || topLevel == "test" || topLevel == "gen" {
			return nil
		}

		var err error
		cliConfig, err = loadCLIConfig()
		if err != nil {
			return fmt.Errorf("failed to load config: %w", err)
		}

		ctx := cliConfig.GetCurrentContext()

		// Strict mode protection
		if ctx.Strict && !force {
			cmdPath := cmd.CommandPath()
			isDangerous := isDangerousCommandPath(cmdPath, args)

			if isDangerous {
				requireLabel, requireNote, requireChangeRef := strictRevisionMetadataRequirements(cmd, args)
				if requireLabel && strings.TrimSpace(revisionLabel) == "" {
					return fmt.Errorf("strict mode requires --label for mutating commands like %q", cmdPath)
				}
				if requireNote && strings.TrimSpace(revisionNote) == "" {
					return fmt.Errorf("strict mode requires --note for high-impact commands like %q", cmdPath)
				}
				if requireChangeRef && strings.TrimSpace(changeRef) == "" {
					return fmt.Errorf("strict mode requires --change-ref for high-impact commands like %q", cmdPath)
				}
				fmt.Printf("⚠️  STRICT MODE ENABLED for context %q\n", cliConfig.CurrentContext)
				fmt.Printf("You are about to execute: %s %s\n", cmdPath, strings.Join(args, " "))
				if strings.TrimSpace(revisionLabel) != "" {
					fmt.Printf("Revision label: %s\n", strings.TrimSpace(revisionLabel))
				}
				if strings.TrimSpace(revisionNote) != "" {
					fmt.Printf("Revision note: %s\n", strings.TrimSpace(revisionNote))
				}
				if strings.TrimSpace(changeRef) != "" {
					fmt.Printf("Change reference: %s\n", strings.TrimSpace(changeRef))
				}
				fmt.Print("Are you sure you want to proceed? (y/N): ")
				var confirm string
				fmt.Scanln(&confirm)
				if strings.ToLower(confirm) != "y" {
					return fmt.Errorf("operation cancelled")
				}
			}
		}

		apiClient, err = NewAPIClient(
			ctx.ServerURL,
			ctx.SkipVerify,
			ctx.CAFile,
			ctx.CertFile,
			ctx.KeyFile,
		)
		if err != nil {
			return fmt.Errorf("failed to initialize API client: %w", err)
		}

		return nil
	},
}

func topLevelCommandName(cmd *cobra.Command) string {
	for cmd.Parent() != nil && cmd.Parent().Parent() != nil {
		cmd = cmd.Parent()
	}
	return cmd.Name()
}

func isDangerousCommandPath(cmdPath string, args []string) bool {
	safeCommandPaths := map[string]bool{
		"iket gateway status":                                                        true,
		"iket gateway edition":                                                       true,
		"iket gateway capabilities":                                                  true,
		"iket gateway capability":                                                    true,
		"iket gateway extension":                                                     true,
		"iket gateway extensions":                                                    true,
		"iket gateway self-test":                                                     true,
		"iket gateway metrics":                                                       true,
		"iket gateway system":                                                        true,
		"iket gateway backends":                                                      true,
		"iket gateway backend-telemetry":                                             true,
		"iket gateway route-policy":                                                  true,
		"iket gateway route-policy-diff":                                             true,
		"iket gateway limit-class-digest-profile":                                    true,
		"iket gateway limit-class-digest-profile-diff":                               true,
		"iket gateway limit-class-digest-profile-explain":                            true,
		"iket gateway limit-class-digest-profile-explain-diff":                       true,
		"iket gateway limit-class-digest-profile-explain-bundle":                     true,
		"iket gateway limit-class-digest-profile-explain-bundle-diff":                true,
		"iket gateway limit-class-digest-assertion-preset":                           true,
		"iket gateway limit-class-digest-assertion-preset-diff":                      true,
		"iket gateway limit-class-digest-assertion-group-preset":                     true,
		"iket gateway limit-class-digest-assertion-group-preset-diff":                true,
		"iket gateway limit-class-digest-assertion-group-preset-explain":             true,
		"iket gateway limit-class-digest-assertion-group-preset-explain-bundle":      true,
		"iket gateway limit-class-digest-assertion-group-preset-explain-bundle-diff": true,
		"iket gateway limit-class-digest-assertion-group-preset-explain-diff":        true,
		"iket gateway limit-class-digest-assertion-preset-explain":                   true,
		"iket gateway limit-class-digest-assertion-preset-explain-bundle":            true,
		"iket gateway limit-class-digest-assertion-preset-explain-bundle-diff":       true,
		"iket gateway limit-class-digest-assertion-preset-explain-diff":              true,
		"iket gateway limit-hits":                                                    true,
		"iket gateway limit-buckets":                                                 true,
		"iket gateway limit-classes":                                                 true,
		"iket gateway limit-class-alerts":                                            true,
		"iket gateway limit-class-snoozes":                                           true,
		"iket gateway notify-limit-class-snoozes":                                    true,
		"iket gateway limit-class-incidents":                                         true,
		"iket gateway acknowledge-limit-class-incident":                              true,
		"iket gateway snooze-limit-class-incident":                                   true,
		"iket gateway notify-limit-class-alerts":                                     true,
		"iket gateway limit-alerts":                                                  true,
		"iket gateway notify-limit-alerts":                                           true,
		"iket gateway policy-hits":                                                   true,
		"iket gateway policy-alerts":                                                 true,
		"iket gateway shadow-report":                                                 true,
		"iket gateway shadow-evaluate":                                               true,
		"iket simulate":                                                              true,
		"iket test":                                                                  true,
		"iket service list":                                                          true,
		"iket route list":                                                            true,
		"iket route get":                                                             true,
		"iket logs tail":                                                             true,
		"iket logs list":                                                             true,
		"iket logs trace":                                                            true,
		"iket plugin list":                                                           true,
		"iket plugin get":                                                            true,
		"iket plugin status":                                                         true,
		"iket plugin health":                                                         true,
		"iket plugin diff-config":                                                    true,
		"iket client list":                                                           true,
		"iket client get":                                                            true,
		"iket context list":                                                          true,
		"iket context test":                                                          true,
		"iket cert status":                                                           true,
		"iket cert list-remote":                                                      true,
		"iket backup list":                                                           true,
		"iket revision list":                                                         true,
		"iket revision show":                                                         true,
		"iket revision diff":                                                         true,
		"iket notification deliveries":                                               true,
		"iket notification show":                                                     true,
		"iket proposal list":                                                         true,
		"iket proposal queue":                                                        true,
		"iket proposal show":                                                         true,
		"iket proposal readiness":                                                    true,
		"iket proposal verify":                                                       true,
		"iket proposal canary status":                                                true,
		"iket proposal canary evaluate":                                              true,
		"iket config diff":                                                           true,
		"iket service diff":                                                          true,
		"iket route diff-create":                                                     true,
		"iket route diff-update":                                                     true,
	}

	if cmdPath == "iket gateway config" && len(args) == 0 {
		return false
	}
	return !safeCommandPaths[cmdPath]
}

func strictRevisionMetadataRequirements(cmd *cobra.Command, args []string) (requireLabel bool, requireNote bool, requireChangeRef bool) {
	if cmd == nil || dryRun {
		return false, false, false
	}
	cmdPath := cmd.CommandPath()
	if !isDangerousCommandPath(cmdPath, args) {
		return false, false, false
	}

	requireLabel = true
	highImpact := map[string]bool{
		"iket service delete":   true,
		"iket route delete":     true,
		"iket route disable":    true,
		"iket plugin disable":   true,
		"iket client delete":    true,
		"iket client disable":   true,
		"iket client enable":    true,
		"iket client rotate":    true,
		"iket client update":    true,
		"iket backup restore":   true,
		"iket revision restore": true,
	}
	if highImpact[cmdPath] {
		return true, true, true
	}

	switch cmdPath {
	case "iket proposal approve", "iket proposal apply", "iket proposal reject", "iket proposal canary advance", "iket proposal canary reconcile", "iket proposal canary expand", "iket proposal canary complete":
		return false, false, false
	case "iket config apply", "iket service apply":
		replace, _ := cmd.Flags().GetBool("replace")
		return true, replace, replace
	case "iket config propose", "iket service propose":
		replace, _ := cmd.Flags().GetBool("replace")
		return true, replace, replace
	case "iket push config", "iket push services":
		strategy, _ := cmd.Flags().GetString("strategy")
		replace := strings.EqualFold(strings.TrimSpace(strategy), "replace")
		return true, replace, replace
	case "iket gateway config":
		return len(args) > 0, len(args) > 0, len(args) > 0
	default:
		return true, false, false
	}
}

func main() {
	rootCmd.PersistentFlags().BoolVarP(&force, "force", "f", false, "Force execution without confirmation")
	rootCmd.PersistentFlags().BoolVar(&dryRun, "dry-run", false, "Simulate the command without making changes")
	rootCmd.PersistentFlags().StringVar(&revisionLabel, "label", "", "Attach a short label to recorded configuration revisions for mutating commands")
	rootCmd.PersistentFlags().StringVar(&revisionNote, "note", "", "Attach a human note to recorded configuration revisions for mutating commands")
	rootCmd.PersistentFlags().StringVar(&changeRef, "change-ref", "", "Attach a change ticket, rollout ID, or external reference to recorded configuration revisions")

	initCertCmd(rootCmd)
	initContextCmd(rootCmd)
	initSetupCmd(rootCmd)
	initEnrollCmd(rootCmd)
	initServerCmd(rootCmd)
	initGenCmd(rootCmd)
	initConfigApplyCmd(rootCmd)
	initPushCmd(rootCmd)
	initPullCmd(rootCmd)
	initGatewayCmd(rootCmd)
	initServiceCmd(rootCmd)
	initRouteCmd(rootCmd)
	initPluginCmd(rootCmd)
	initClientCmd(rootCmd)
	initLogsCmd(rootCmd)
	initSimulateCmd(rootCmd)
	initAdminCoverageCmds(rootCmd)

	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func initRouteCmd(rootCmd *cobra.Command) {
	routeCmd := &cobra.Command{
		Use:   "route",
		Short: "Route management",
	}

	routeCmd.AddCommand(&cobra.Command{
		Use:   "list",
		Short: "List routes",
		RunE: func(cmd *cobra.Command, args []string) error {
			resp, err := apiClient.Do("GET", "/api/v1/routes", nil)
			if err != nil {
				return err
			}
			printResponse(resp)
			return nil
		},
	})

	// Add Targeted Set capability
	initRouteSet(routeCmd)

	routeCmd.AddCommand(&cobra.Command{
		Use:   "enable [id]",
		Short: "Enable a route",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			resp, err := apiClient.Do("POST", appendMutationOptions("/api/v1/routes/"+args[0]+"/enable", false), nil)
			if err != nil {
				return err
			}
			printResponse(resp)
			return nil
		},
	})

	routeCmd.AddCommand(&cobra.Command{
		Use:   "disable [id]",
		Short: "Disable a route",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			resp, err := apiClient.Do("POST", appendMutationOptions("/api/v1/routes/"+args[0]+"/disable", false), nil)
			if err != nil {
				return err
			}
			printResponse(resp)
			return nil
		},
	})

	rootCmd.AddCommand(routeCmd)
}

func initPluginCmd(rootCmd *cobra.Command) {
	pluginCmd := &cobra.Command{
		Use:   "plugin",
		Short: "Plugin management",
	}

	pluginCmd.AddCommand(&cobra.Command{
		Use:   "list",
		Short: "List plugins",
		RunE: func(cmd *cobra.Command, args []string) error {
			resp, err := apiClient.Do("GET", "/api/v1/plugins", nil)
			if err != nil {
				return err
			}
			printResponse(resp)
			return nil
		},
	})

	pluginCmd.AddCommand(&cobra.Command{
		Use:   "enable [name]",
		Short: "Enable a plugin",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			resp, err := apiClient.Do("POST", appendMutationOptions("/api/v1/plugins/"+args[0]+"/enable", false), nil)
			if err != nil {
				return err
			}
			printResponse(resp)
			return nil
		},
	})

	pluginCmd.AddCommand(&cobra.Command{
		Use:   "disable [name]",
		Short: "Disable a plugin",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			resp, err := apiClient.Do("POST", appendMutationOptions("/api/v1/plugins/"+args[0]+"/disable", false), nil)
			if err != nil {
				return err
			}
			printResponse(resp)
			return nil
		},
	})

	rootCmd.AddCommand(pluginCmd)
}
