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
