package main

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"
)

var gatewayPolicyHitsWindow string
var gatewayLimitHitsWindow string
var gatewayLimitBucketsWindow string
var gatewayLimitBucketsMinCount int
var gatewayLimitClassesWindow string
var gatewayLimitClassesMinCount int
var gatewayLimitClassAlertsWindow string
var gatewayLimitClassAlertsMinCount int
var gatewayLimitClassSnoozesExpiringWithin string
var gatewayLimitClassIncidentsSeverity string
var gatewayLimitClassIncidentsBucketClass string
var gatewayLimitClassIncidentsServiceName string
var gatewayLimitClassIncidentsRoutePath string
var gatewayLimitClassIncidentsLimitType string
var gatewayLimitClassIncidentsKeyType string
var gatewayLimitClassIncidentID string
var gatewayLimitClassIncidentReviewer string
var gatewayLimitClassIncidentNote string
var gatewayLimitClassIncidentSnoozeDuration string
var gatewayLimitAlertsWindow string
var gatewayLimitAlertsMinCount int
var gatewayPolicyAlertsWindow string
var gatewayPolicyAlertsMinCount int
var gatewayRoutePolicyPath string
var gatewayRoutePolicyMethod string
var gatewayRoutePolicyHeaders []string
var gatewayRoutePolicyBucketKey string
var gatewayRoutePolicyDiffFromPath string
var gatewayRoutePolicyDiffFromMethod string
var gatewayRoutePolicyDiffFromHeaders []string
var gatewayRoutePolicyDiffFromBucketKey string
var gatewayRoutePolicyDiffToPath string
var gatewayRoutePolicyDiffToMethod string
var gatewayRoutePolicyDiffToHeaders []string
var gatewayRoutePolicyDiffToBucketKey string
var gatewayLimitClassDigestProfileWebhook string
var gatewayLimitClassDigestProfileName string
var gatewayLimitClassDigestProfileDiffFromWebhook string
var gatewayLimitClassDigestProfileDiffFromProfile string
var gatewayLimitClassDigestProfileDiffToWebhook string
var gatewayLimitClassDigestProfileDiffToProfile string
var gatewayLimitClassDigestProfileExplainWebhook string
var gatewayLimitClassDigestProfileExplainProfile string
var gatewayLimitClassDigestProfileExplainField string
var gatewayLimitClassDigestProfileExplainDiffFromWebhook string
var gatewayLimitClassDigestProfileExplainDiffFromProfile string
var gatewayLimitClassDigestProfileExplainDiffToWebhook string
var gatewayLimitClassDigestProfileExplainDiffToProfile string
var gatewayLimitClassDigestProfileExplainDiffField string
var gatewayLimitClassDigestProfileExplainBundleWebhook string
var gatewayLimitClassDigestProfileExplainBundleProfile string
var gatewayLimitClassDigestProfileExplainBundleBundles []string
var gatewayLimitClassDigestProfileExplainBundleFields []string
var gatewayLimitClassDigestProfileExplainBundleDiffFromWebhook string
var gatewayLimitClassDigestProfileExplainBundleDiffFromProfile string
var gatewayLimitClassDigestProfileExplainBundleDiffToWebhook string
var gatewayLimitClassDigestProfileExplainBundleDiffToProfile string
var gatewayLimitClassDigestProfileExplainBundleDiffBundles []string
var gatewayLimitClassDigestProfileExplainBundleDiffFields []string
var gatewayLimitClassDigestProfileExplainBundleDiffProfiles []string
var gatewayLimitClassDigestProfileExplainBundleDiffFromRole string
var gatewayLimitClassDigestProfileExplainBundleDiffToRole string
var gatewayLimitClassDigestAssertionPresetName string
var gatewayLimitClassDigestAssertionPresetDiffFromName string
var gatewayLimitClassDigestAssertionPresetDiffToName string
var gatewayLimitClassDigestAssertionPresetExplainName string
var gatewayLimitClassDigestAssertionPresetExplainKind string
var gatewayLimitClassDigestAssertionPresetExplainBundleName string
var gatewayLimitClassDigestAssertionPresetExplainBundleBundles []string
var gatewayLimitClassDigestAssertionPresetExplainBundleKinds []string
var gatewayLimitClassDigestAssertionPresetExplainBundleDiffFromName string
var gatewayLimitClassDigestAssertionPresetExplainBundleDiffToName string
var gatewayLimitClassDigestAssertionPresetExplainBundleDiffProfiles []string
var gatewayLimitClassDigestAssertionPresetExplainBundleDiffBundles []string
var gatewayLimitClassDigestAssertionPresetExplainBundleDiffKinds []string
var gatewayLimitClassDigestAssertionPresetExplainDiffFromName string
var gatewayLimitClassDigestAssertionPresetExplainDiffToName string
var gatewayLimitClassDigestAssertionPresetExplainDiffKind string
var gatewayLimitClassDigestAssertionGroupPresetName string
var gatewayLimitClassDigestAssertionGroupPresetDiffFromName string
var gatewayLimitClassDigestAssertionGroupPresetDiffToName string
var gatewayLimitClassDigestAssertionGroupPresetExplainName string
var gatewayLimitClassDigestAssertionGroupPresetExplainBundleBundles []string
var gatewayLimitClassDigestAssertionGroupPresetExplainBundlePresets []string
var gatewayLimitClassDigestAssertionGroupPresetExplainBundleDiffFromBundles []string
var gatewayLimitClassDigestAssertionGroupPresetExplainBundleDiffFromPresets []string
var gatewayLimitClassDigestAssertionGroupPresetExplainBundleDiffToBundles []string
var gatewayLimitClassDigestAssertionGroupPresetExplainBundleDiffToPresets []string
var gatewayLimitClassDigestAssertionGroupPresetExplainDiffFromName string
var gatewayLimitClassDigestAssertionGroupPresetExplainDiffToName string

func initAdminCoverageCmds(rootCmd *cobra.Command) {
	initGatewayAdminCmds(rootCmd)
	initPluginAdminCmds(rootCmd)
	initRouteAdminCmds(rootCmd)
	initCertRemoteCmds(rootCmd)
	initBackupCmd(rootCmd)
	initRevisionCmd(rootCmd)
	initProposalCmd(rootCmd)
	initNotificationCmd(rootCmd)
}

func adminSubcommand(parent *cobra.Command, use string) *cobra.Command {
	name := strings.TrimSpace(strings.Split(use, " ")[0])
	for _, cmd := range parent.Commands() {
		if cmd.Name() == name {
			return cmd
		}
	}
	panic("admin subcommand not found: " + use)
}

func initGatewayAdminCmds(rootCmd *cobra.Command) {
	gatewayCmd, _, err := rootCmd.Find([]string{"gateway"})
	if err != nil || gatewayCmd == nil {
		return
	}

	registerGatewayOverviewCommands(gatewayCmd)
	registerGatewayDigestProfileCommands(gatewayCmd)
	registerGatewayDigestPresetCommands(gatewayCmd)
	registerGatewayLimitCommands(gatewayCmd)
	registerGatewayPolicyCommands(gatewayCmd)
}

func initPluginAdminCmds(rootCmd *cobra.Command) {
	pluginCmd, _, err := rootCmd.Find([]string{"plugin"})
	if err != nil || pluginCmd == nil {
		return
	}

	pluginCmd.AddCommand(&cobra.Command{
		Use:   "get [name]",
		Short: "Get plugin details",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			resp, err := apiClient.Do("GET", "/api/v1/plugins/"+url.PathEscape(args[0]), nil)
			if err != nil {
				return err
			}
			printResponse(resp)
			return nil
		},
	})

	pluginCmd.AddCommand(&cobra.Command{
		Use:   "status [name]",
		Short: "Get plugin status",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			resp, err := apiClient.Do("GET", "/api/v1/plugins/"+url.PathEscape(args[0])+"/status", nil)
			if err != nil {
				return err
			}
			printResponse(resp)
			return nil
		},
	})

	pluginCmd.AddCommand(&cobra.Command{
		Use:   "health [name]",
		Short: "Get plugin health",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			resp, err := apiClient.Do("GET", "/api/v1/plugins/"+url.PathEscape(args[0])+"/health", nil)
			if err != nil {
				return err
			}
			printResponse(resp)
			return nil
		},
	})

	configSetCmd := &cobra.Command{
		Use:   "set-config [name] [file]",
		Short: "Update plugin config from a file",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			payload, err := loadStructuredFile(args[1])
			if err != nil {
				return err
			}
			resp, err := apiClient.Do("PUT", appendMutationOptions("/api/v1/plugins/"+url.PathEscape(args[0])+"/config", dryRun), payload)
			if err != nil {
				return err
			}
			printResponse(resp)
			return nil
		},
	}
	pluginCmd.AddCommand(configSetCmd)

	pluginCmd.AddCommand(&cobra.Command{
		Use:   "diff-config [name] [file]",
		Short: "Preview plugin config changes from a file",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			payload, err := loadStructuredFile(args[1])
			if err != nil {
				return err
			}
			resp, err := apiClient.Do("PUT", appendMutationOptions("/api/v1/plugins/"+url.PathEscape(args[0])+"/config", true), payload)
			if err != nil {
				return err
			}
			printResponse(resp)
			return nil
		},
	})
}

func initRouteAdminCmds(rootCmd *cobra.Command) {
	routeCmd, _, err := rootCmd.Find([]string{"route"})
	if err != nil || routeCmd == nil {
		return
	}

	routeCmd.AddCommand(&cobra.Command{
		Use:   "get [id]",
		Short: "Get route details",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			resp, err := apiClient.Do("GET", "/api/v1/routes/"+url.PathEscape(args[0]), nil)
			if err != nil {
				return err
			}
			printResponse(resp)
			return nil
		},
	})

	createCmd := &cobra.Command{
		Use:   "create [file]",
		Short: "Create a route from a file",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			payload, err := loadStructuredFile(args[0])
			if err != nil {
				return err
			}
			resp, err := apiClient.Do("POST", appendMutationOptions("/api/v1/routes", dryRun), payload)
			if err != nil {
				return err
			}
			printResponse(resp)
			return nil
		},
	}
	routeCmd.AddCommand(createCmd)

	routeCmd.AddCommand(&cobra.Command{
		Use:   "diff-create [file]",
		Short: "Preview creating a route from a file",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			payload, err := loadStructuredFile(args[0])
			if err != nil {
				return err
			}
			resp, err := apiClient.Do("POST", appendMutationOptions("/api/v1/routes", true), payload)
			if err != nil {
				return err
			}
			printResponse(resp)
			return nil
		},
	})

	updateCmd := &cobra.Command{
		Use:   "update [id] [file]",
		Short: "Update a route from a file",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			payload, err := loadStructuredFile(args[1])
			if err != nil {
				return err
			}
			resp, err := apiClient.Do("PUT", appendMutationOptions("/api/v1/routes/"+url.PathEscape(args[0]), dryRun), payload)
			if err != nil {
				return err
			}
			printResponse(resp)
			return nil
		},
	}
	routeCmd.AddCommand(updateCmd)

	routeCmd.AddCommand(&cobra.Command{
		Use:   "diff-update [id] [file]",
		Short: "Preview updating a route from a file",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			payload, err := loadStructuredFile(args[1])
			if err != nil {
				return err
			}
			resp, err := apiClient.Do("PUT", appendMutationOptions("/api/v1/routes/"+url.PathEscape(args[0]), true), payload)
			if err != nil {
				return err
			}
			printResponse(resp)
			return nil
		},
	})

	routeCmd.AddCommand(&cobra.Command{
		Use:   "delete [id]",
		Short: "Delete a route",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			resp, err := apiClient.Do("DELETE", "/api/v1/routes/"+url.PathEscape(args[0]), nil)
			if err != nil {
				return err
			}
			printResponse(resp)
			return nil
		},
	})
}

func initCertRemoteCmds(rootCmd *cobra.Command) {
	certCmd, _, err := rootCmd.Find([]string{"cert"})
	if err != nil || certCmd == nil {
		return
	}

	certCmd.AddCommand(&cobra.Command{
		Use:   "list-remote",
		Short: "List certificates on the remote gateway",
		RunE: func(cmd *cobra.Command, args []string) error {
			resp, err := apiClient.Do("GET", "/api/v1/certificates", nil)
			if err != nil {
				return err
			}
			printResponse(resp)
			return nil
		},
	})

	uploadCmd := &cobra.Command{
		Use:   "upload [file]",
		Short: "Upload certificate metadata or payload to the remote gateway",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			payload, err := loadStructuredFile(args[0])
			if err != nil {
				return err
			}
			resp, err := apiClient.Do("POST", "/api/v1/certificates", payload)
			if err != nil {
				return err
			}
			printResponse(resp)
			return nil
		},
	}
	certCmd.AddCommand(uploadCmd)

	certCmd.AddCommand(&cobra.Command{
		Use:   "delete-remote [id]",
		Short: "Delete a remote certificate",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			resp, err := apiClient.Do("DELETE", "/api/v1/certificates/"+url.PathEscape(args[0]), nil)
			if err != nil {
				return err
			}
			printResponse(resp)
			return nil
		},
	})
}

func initBackupCmd(rootCmd *cobra.Command) {
	backupCmd := &cobra.Command{
		Use:   "backup",
		Short: "Backup and restore gateway state",
	}

	backupCmd.AddCommand(&cobra.Command{
		Use:   "list",
		Short: "List remote backups",
		RunE: func(cmd *cobra.Command, args []string) error {
			resp, err := apiClient.Do("GET", "/api/v1/backup", nil)
			if err != nil {
				return err
			}
			printResponse(resp)
			return nil
		},
	})

	backupCmd.AddCommand(&cobra.Command{
		Use:   "create",
		Short: "Create a remote backup",
		RunE: func(cmd *cobra.Command, args []string) error {
			resp, err := apiClient.Do("POST", "/api/v1/backup", nil)
			if err != nil {
				return err
			}
			printResponse(resp)
			return nil
		},
	})

	backupCmd.AddCommand(&cobra.Command{
		Use:   "restore [id]",
		Short: "Restore a remote backup",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			resp, err := apiClient.Do("POST", "/api/v1/backup/"+url.PathEscape(args[0])+"/restore", nil)
			if err != nil {
				return err
			}
			printResponse(resp)
			return nil
		},
	})

	rootCmd.AddCommand(backupCmd)
}

func initRevisionCmd(rootCmd *cobra.Command) {
	revisionCmd := &cobra.Command{
		Use:   "revision",
		Short: "Configuration revision history and rollback",
	}

	revisionCmd.AddCommand(&cobra.Command{
		Use:   "list",
		Short: "List recorded remote configuration revisions",
		RunE: func(cmd *cobra.Command, args []string) error {
			resp, err := apiClient.Do("GET", "/api/v1/revisions", nil)
			if err != nil {
				return err
			}
			printResponse(resp)
			return nil
		},
	})

	revisionCmd.AddCommand(&cobra.Command{
		Use:   "show [id]",
		Short: "Show a recorded remote configuration revision",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			resp, err := apiClient.Do("GET", "/api/v1/revisions/"+url.PathEscape(args[0]), nil)
			if err != nil {
				return err
			}
			printResponse(resp)
			return nil
		},
	})

	revisionCmd.AddCommand(&cobra.Command{
		Use:   "diff [from] [to]",
		Short: "Compare two revisions or a revision against current",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			path := "/api/v1/revisions/diff?from=" + url.QueryEscape(args[0]) + "&to=" + url.QueryEscape(args[1])
			resp, err := apiClient.Do("GET", path, nil)
			if err != nil {
				return err
			}
			printResponse(resp)
			return nil
		},
	})

	revisionCmd.AddCommand(&cobra.Command{
		Use:   "restore [id]",
		Short: "Restore a recorded remote configuration revision",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			resp, err := apiClient.Do("POST", "/api/v1/revisions/"+url.PathEscape(args[0])+"/restore", nil)
			if err != nil {
				return err
			}
			printResponse(resp)
			return nil
		},
	})

	rootCmd.AddCommand(revisionCmd)
}

func initProposalCmd(rootCmd *cobra.Command) {
	var (
		proposalReviewer            string
		proposalReviewNote          string
		proposalProposer            string
		proposalEnv                 string
		proposalQueueStatus         string
		proposalQueueNextAction     string
		proposalQueueUrgency        string
		proposalBatchAction         string
		proposalBatchView           string
		proposalBatchOutput         string
		proposalQueueReadyOnly      bool
		proposalQueueBlockedOnly    bool
		proposalQueueLimit          int
		proposalNotBefore           string
		proposalCanaryServices      []string
		proposalCanaryRoutes        []string
		proposalCanaryHeaders       []string
		proposalCanaryPercent       int
		proposalCanarySteps         []int
		proposalCanaryMinRequests   int
		proposalCanaryMaxErrorRate  float64
		proposalCanaryMaxP95Latency string
		proposalCanaryAuto          bool
		proposalCanaryAutoInterval  string
		proposalCanaryAutoReviewer  string
	)

	proposalCmd := &cobra.Command{
		Use:   "proposal",
		Short: "Pending configuration proposals and approvals",
	}

	proposalCmd.AddCommand(&cobra.Command{
		Use:   "list",
		Short: "List pending and reviewed proposals",
		RunE: func(cmd *cobra.Command, args []string) error {
			resp, err := apiClient.Do("GET", "/api/v1/proposals", nil)
			if err != nil {
				return err
			}
			printResponse(resp)
			return nil
		},
	})

	queueCmd := &cobra.Command{
		Use:   "queue",
		Short: "Show proposals with readiness summaries and current blockers",
	}
	queueCmd.Flags().StringVar(&proposalEnv, "env", "", "Filter queue entries to one environment")
	queueCmd.Flags().StringVar(&proposalQueueStatus, "status", "", "Filter queue entries to one proposal status")
	queueCmd.Flags().StringVar(&proposalQueueNextAction, "next-action", "", "Filter queue entries to one next action such as apply, needs_approval, needs_schedule, or needs_verification")
	queueCmd.Flags().StringVar(&proposalQueueUrgency, "urgency", "", "Filter queue entries to one urgency level: fresh, aging, or overdue")
	queueCmd.Flags().BoolVar(&proposalQueueReadyOnly, "ready-only", false, "Only include proposals ready to apply")
	queueCmd.Flags().BoolVar(&proposalQueueBlockedOnly, "blocked-only", false, "Only include proposals that still have blockers")
	queueCmd.Flags().IntVar(&proposalQueueLimit, "limit", 0, "Limit the number of queue entries returned")
	queueCmd.RunE = func(cmd *cobra.Command, args []string) error {
		if proposalQueueReadyOnly && proposalQueueBlockedOnly {
			return fmt.Errorf("--ready-only and --blocked-only cannot be used together")
		}
		path := "/api/v1/proposals/queue"
		path = appendQueryParam(path, "environment", proposalEnv)
		path = appendQueryParam(path, "status", proposalQueueStatus)
		path = appendQueryParam(path, "next_action", proposalQueueNextAction)
		path = appendQueryParam(path, "urgency", proposalQueueUrgency)
		if proposalQueueReadyOnly {
			path = appendQueryParam(path, "ready", "true")
		}
		if proposalQueueBlockedOnly {
			path = appendQueryParam(path, "ready", "false")
		}
		if proposalQueueLimit > 0 {
			path = appendQueryParam(path, "limit", fmt.Sprintf("%d", proposalQueueLimit))
		}
		resp, err := apiClient.Do("GET", path, nil)
		if err != nil {
			return err
		}
		printResponse(resp)
		return nil
	}
	proposalCmd.AddCommand(queueCmd)

	digestCmd := &cobra.Command{
		Use:   "digest",
		Short: "Show a compact rollout digest from the proposal queue and blocked report",
		RunE: func(cmd *cobra.Command, args []string) error {
			digest, err := loadProposalQueueDigest(proposalEnv, proposalQueueStatus, proposalQueueNextAction, proposalQueueUrgency, proposalQueueReadyOnly, proposalQueueBlockedOnly, proposalQueueLimit)
			if err != nil {
				return err
			}
			printResponse(digest)
			return nil
		},
	}
	digestCmd.Flags().StringVar(&proposalEnv, "env", "", "Only include proposals in one environment")
	digestCmd.Flags().StringVar(&proposalQueueStatus, "status", "", "Only include proposals in one status")
	digestCmd.Flags().StringVar(&proposalQueueNextAction, "next-action", "", "Only include proposals with one next action such as apply, needs_approval, needs_schedule, or needs_verification")
	digestCmd.Flags().StringVar(&proposalQueueUrgency, "urgency", "", "Only include proposals with one urgency level: fresh, aging, or overdue")
	digestCmd.Flags().BoolVar(&proposalQueueReadyOnly, "ready-only", false, "Only include proposals ready to apply")
	digestCmd.Flags().BoolVar(&proposalQueueBlockedOnly, "blocked-only", false, "Only include proposals that still have blockers")
	digestCmd.Flags().IntVar(&proposalQueueLimit, "limit", 0, "Limit the number of queue entries used for the digest")
	proposalCmd.AddCommand(digestCmd)

	exportDigestCmd := &cobra.Command{
		Use:   "export-digest [file]",
		Short: "Export the compact rollout digest to a JSON or YAML file",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			digest, err := loadProposalQueueDigest(proposalEnv, proposalQueueStatus, proposalQueueNextAction, proposalQueueUrgency, proposalQueueReadyOnly, proposalQueueBlockedOnly, proposalQueueLimit)
			if err != nil {
				return err
			}
			if err := writeStructuredOutputFile(args[0], digest, "proposal digest"); err != nil {
				return err
			}
			fmt.Printf("Exported proposal digest to %s\n", args[0])
			return nil
		},
	}
	exportDigestCmd.Flags().StringVar(&proposalEnv, "env", "", "Only include proposals in one environment")
	exportDigestCmd.Flags().StringVar(&proposalQueueStatus, "status", "", "Only include proposals in one status")
	exportDigestCmd.Flags().StringVar(&proposalQueueNextAction, "next-action", "", "Only include proposals with one next action such as apply, needs_approval, needs_schedule, or needs_verification")
	exportDigestCmd.Flags().StringVar(&proposalQueueUrgency, "urgency", "", "Only include proposals with one urgency level: fresh, aging, or overdue")
	exportDigestCmd.Flags().BoolVar(&proposalQueueReadyOnly, "ready-only", false, "Only include proposals ready to apply")
	exportDigestCmd.Flags().BoolVar(&proposalQueueBlockedOnly, "blocked-only", false, "Only include proposals that still have blockers")
	exportDigestCmd.Flags().IntVar(&proposalQueueLimit, "limit", 0, "Limit the number of queue entries used for the digest")
	proposalCmd.AddCommand(exportDigestCmd)

	notifyDigestCmd := &cobra.Command{
		Use:   "notify-digest",
		Short: "Emit proposal queue digest notifications through configured webhooks",
		RunE: func(cmd *cobra.Command, args []string) error {
			path, err := buildProposalQueuePath(proposalEnv, proposalQueueStatus, proposalQueueNextAction, proposalQueueUrgency, proposalQueueReadyOnly, proposalQueueBlockedOnly, proposalQueueLimit)
			if err != nil {
				return err
			}
			path = strings.Replace(path, "/api/v1/proposals/queue", "/api/v1/proposals/queue/notify-digest", 1)
			resp, err := apiClient.Do("POST", path, nil)
			if err != nil {
				return err
			}
			printResponse(resp)
			return nil
		},
	}
	notifyDigestCmd.Flags().StringVar(&proposalEnv, "env", "", "Only include proposals in one environment")
	notifyDigestCmd.Flags().StringVar(&proposalQueueStatus, "status", "", "Only include proposals in one status")
	notifyDigestCmd.Flags().StringVar(&proposalQueueNextAction, "next-action", "", "Only include proposals with one next action such as apply, needs_approval, needs_schedule, or needs_verification")
	notifyDigestCmd.Flags().StringVar(&proposalQueueUrgency, "urgency", "", "Only include proposals with one urgency level: fresh, aging, or overdue")
	notifyDigestCmd.Flags().BoolVar(&proposalQueueReadyOnly, "ready-only", false, "Only include proposals ready to apply")
	notifyDigestCmd.Flags().BoolVar(&proposalQueueBlockedOnly, "blocked-only", false, "Only include proposals that still have blockers")
	notifyDigestCmd.Flags().IntVar(&proposalQueueLimit, "limit", 0, "Limit the number of queue entries used for the digest notification")
	proposalCmd.AddCommand(notifyDigestCmd)

	blockedReportCmd := &cobra.Command{
		Use:   "blocked-report",
		Short: "Summarize blocked proposals by blocker reason",
		RunE: func(cmd *cobra.Command, args []string) error {
			path := "/api/v1/proposals/queue/blocked-report"
			path = appendQueryParam(path, "environment", proposalEnv)
			path = appendQueryParam(path, "status", proposalQueueStatus)
			resp, err := apiClient.Do("GET", path, nil)
			if err != nil {
				return err
			}
			printResponse(resp)
			return nil
		},
	}
	blockedReportCmd.Flags().StringVar(&proposalEnv, "env", "", "Only include blocked proposals in one environment")
	blockedReportCmd.Flags().StringVar(&proposalQueueStatus, "status", "", "Only include blocked proposals in one status")
	proposalCmd.AddCommand(blockedReportCmd)

	exportQueueCmd := &cobra.Command{
		Use:   "export-queue [file]",
		Short: "Export the proposal queue to a JSON or YAML file",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if proposalQueueReadyOnly && proposalQueueBlockedOnly {
				return fmt.Errorf("--ready-only and --blocked-only cannot be used together")
			}
			path := "/api/v1/proposals/queue"
			path = appendQueryParam(path, "environment", proposalEnv)
			path = appendQueryParam(path, "status", proposalQueueStatus)
			path = appendQueryParam(path, "next_action", proposalQueueNextAction)
			path = appendQueryParam(path, "urgency", proposalQueueUrgency)
			if proposalQueueReadyOnly {
				path = appendQueryParam(path, "ready", "true")
			}
			if proposalQueueBlockedOnly {
				path = appendQueryParam(path, "ready", "false")
			}
			if proposalQueueLimit > 0 {
				path = appendQueryParam(path, "limit", fmt.Sprintf("%d", proposalQueueLimit))
			}
			resp, err := apiClient.Do("GET", path, nil)
			if err != nil {
				return err
			}
			if err := writeStructuredOutputFile(args[0], resp, "proposal queue"); err != nil {
				return err
			}
			fmt.Printf("Exported proposal queue to %s\n", args[0])
			return nil
		},
	}
	exportQueueCmd.Flags().StringVar(&proposalEnv, "env", "", "Only include queue entries in one environment")
	exportQueueCmd.Flags().StringVar(&proposalQueueStatus, "status", "", "Only include queue entries in one status")
	exportQueueCmd.Flags().StringVar(&proposalQueueNextAction, "next-action", "", "Only include queue entries with one next action such as apply, needs_approval, needs_schedule, or needs_verification")
	exportQueueCmd.Flags().StringVar(&proposalQueueUrgency, "urgency", "", "Only include queue entries with one urgency level: fresh, aging, or overdue")
	exportQueueCmd.Flags().BoolVar(&proposalQueueReadyOnly, "ready-only", false, "Only export proposals ready to apply")
	exportQueueCmd.Flags().BoolVar(&proposalQueueBlockedOnly, "blocked-only", false, "Only export proposals that still have blockers")
	exportQueueCmd.Flags().IntVar(&proposalQueueLimit, "limit", 0, "Limit the number of queue entries exported")
	proposalCmd.AddCommand(exportQueueCmd)

	exportBlockedCmd := &cobra.Command{
		Use:   "export-blocked [file]",
		Short: "Export the blocked proposal report to a JSON or YAML file",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			path := "/api/v1/proposals/queue/blocked-report"
			path = appendQueryParam(path, "environment", proposalEnv)
			path = appendQueryParam(path, "status", proposalQueueStatus)
			resp, err := apiClient.Do("GET", path, nil)
			if err != nil {
				return err
			}
			if err := writeStructuredOutputFile(args[0], resp, "blocked report"); err != nil {
				return err
			}
			fmt.Printf("Exported blocked proposal report to %s\n", args[0])
			return nil
		},
	}
	exportBlockedCmd.Flags().StringVar(&proposalEnv, "env", "", "Only include blocked proposals in one environment")
	exportBlockedCmd.Flags().StringVar(&proposalQueueStatus, "status", "", "Only include blocked proposals in one status")
	proposalCmd.AddCommand(exportBlockedCmd)

	approveReadyCmd := &cobra.Command{
		Use:   "approve-ready",
		Short: "Record approvals for approval-blocked proposals oldest-first",
		RunE: func(cmd *cobra.Command, args []string) error {
			path := appendMutationOptions("/api/v1/proposals/queue/approve-ready", dryRun)
			path = appendProposalReviewOptions(path, proposalReviewer, proposalReviewNote)
			path = appendQueryParam(path, "environment", proposalEnv)
			path = appendQueryParam(path, "status", proposalQueueStatus)
			path = appendQueryParam(path, "next_action", proposalQueueNextAction)
			path = appendQueryParam(path, "urgency", proposalQueueUrgency)
			if proposalQueueLimit > 0 {
				path = appendQueryParam(path, "limit", fmt.Sprintf("%d", proposalQueueLimit))
			}
			resp, err := apiClient.Do("POST", path, nil)
			if err != nil {
				return err
			}
			printResponse(resp)
			return nil
		},
	}
	approveReadyCmd.Flags().StringVar(&proposalReviewer, "reviewer", "", "Reviewer identity to record when batch-approving proposals")
	approveReadyCmd.Flags().StringVar(&proposalReviewNote, "review-note", "", "Reviewer note to record when batch-approving proposals")
	approveReadyCmd.Flags().StringVar(&proposalEnv, "env", "", "Only batch-approve proposals in one environment")
	approveReadyCmd.Flags().StringVar(&proposalQueueStatus, "status", "", "Only batch-approve proposals in one proposal status")
	approveReadyCmd.Flags().StringVar(&proposalQueueNextAction, "next-action", "", "Optional guard for the expected queue slice; only needs_approval is allowed here")
	approveReadyCmd.Flags().StringVar(&proposalQueueUrgency, "urgency", "", "Only batch-approve proposals in one urgency level: fresh, aging, or overdue")
	approveReadyCmd.Flags().IntVar(&proposalQueueLimit, "limit", 0, "Limit the number of proposals to approve")
	proposalCmd.AddCommand(approveReadyCmd)

	applyReadyCmd := &cobra.Command{
		Use:   "apply-ready",
		Short: "Apply ready proposals from the queue oldest-ready-first",
		RunE: func(cmd *cobra.Command, args []string) error {
			path := appendMutationOptions("/api/v1/proposals/queue/apply-ready", dryRun)
			path = appendProposalReviewOptions(path, proposalReviewer, proposalReviewNote)
			path = appendQueryParam(path, "environment", proposalEnv)
			path = appendQueryParam(path, "status", proposalQueueStatus)
			path = appendQueryParam(path, "next_action", proposalQueueNextAction)
			path = appendQueryParam(path, "urgency", proposalQueueUrgency)
			if proposalQueueLimit > 0 {
				path = appendQueryParam(path, "limit", fmt.Sprintf("%d", proposalQueueLimit))
			}
			resp, err := apiClient.Do("POST", path, nil)
			if err != nil {
				return err
			}
			printResponse(resp)
			return nil
		},
	}
	applyReadyCmd.Flags().StringVar(&proposalReviewer, "reviewer", "", "Reviewer identity to record when batch-applying ready proposals")
	applyReadyCmd.Flags().StringVar(&proposalReviewNote, "review-note", "", "Reviewer note to record when batch-applying ready proposals")
	applyReadyCmd.Flags().StringVar(&proposalEnv, "env", "", "Only batch-apply ready proposals in one environment")
	applyReadyCmd.Flags().StringVar(&proposalQueueStatus, "status", "", "Only batch-apply proposals in one proposal status")
	applyReadyCmd.Flags().StringVar(&proposalQueueNextAction, "next-action", "", "Optional guard for the expected queue slice; only apply is allowed here")
	applyReadyCmd.Flags().StringVar(&proposalQueueUrgency, "urgency", "", "Only batch-apply proposals in one urgency level: fresh, aging, or overdue")
	applyReadyCmd.Flags().IntVar(&proposalQueueLimit, "limit", 0, "Limit the number of ready proposals to apply")
	proposalCmd.AddCommand(applyReadyCmd)

	batchCmd := &cobra.Command{
		Use:   "batch",
		Short: "Preview and execute filtered proposal queue batches",
	}

	batchPreviewCmd := &cobra.Command{
		Use:   "preview",
		Short: "Preview a filtered batch action against the proposal queue",
		RunE: func(cmd *cobra.Command, args []string) error {
			path, err := buildProposalBatchMutationPath(true, proposalBatchAction, proposalReviewer, proposalReviewNote, proposalEnv, proposalQueueStatus, proposalQueueNextAction, proposalQueueUrgency, proposalQueueLimit)
			if err != nil {
				return err
			}
			resp, err := apiClient.Do("POST", path, nil)
			if err != nil {
				return err
			}
			printResponse(resp)
			return nil
		},
	}
	batchPreviewCmd.Flags().StringVar(&proposalBatchAction, "action", "", "Batch action to preview: approve or apply")
	batchPreviewCmd.Flags().StringVar(&proposalReviewer, "reviewer", "", "Optional reviewer identity to include in the preview request")
	batchPreviewCmd.Flags().StringVar(&proposalReviewNote, "review-note", "", "Optional reviewer note to include in the preview request")
	batchPreviewCmd.Flags().StringVar(&proposalEnv, "env", "", "Only include proposals in one environment")
	batchPreviewCmd.Flags().StringVar(&proposalQueueStatus, "status", "", "Only include proposals in one proposal status")
	batchPreviewCmd.Flags().StringVar(&proposalQueueNextAction, "next-action", "", "Optional guard for the expected queue slice")
	batchPreviewCmd.Flags().StringVar(&proposalQueueUrgency, "urgency", "", "Only include proposals in one urgency level: fresh, aging, or overdue")
	batchPreviewCmd.Flags().IntVar(&proposalQueueLimit, "limit", 0, "Limit the number of proposals in the batch preview")
	batchCmd.AddCommand(batchPreviewCmd)

	batchBlockedCmd := &cobra.Command{
		Use:   "blocked",
		Short: "Summarize blockers for the current filtered batch slice",
		RunE: func(cmd *cobra.Command, args []string) error {
			payload, label, err := loadProposalBatchView("blocked", proposalEnv, proposalQueueStatus, proposalQueueNextAction, proposalQueueUrgency, proposalQueueReadyOnly, proposalQueueBlockedOnly, proposalQueueLimit)
			if err != nil {
				return err
			}
			_ = label
			printResponse(payload)
			return nil
		},
	}
	batchBlockedCmd.Flags().StringVar(&proposalEnv, "env", "", "Only include proposals in one environment")
	batchBlockedCmd.Flags().StringVar(&proposalQueueStatus, "status", "", "Only include proposals in one proposal status")
	batchBlockedCmd.Flags().StringVar(&proposalQueueNextAction, "next-action", "", "Only include proposals in one next action such as apply, needs_approval, needs_schedule, or needs_verification")
	batchBlockedCmd.Flags().StringVar(&proposalQueueUrgency, "urgency", "", "Only include proposals in one urgency level: fresh, aging, or overdue")
	batchBlockedCmd.Flags().BoolVar(&proposalQueueReadyOnly, "ready-only", false, "Only include proposals ready to apply")
	batchBlockedCmd.Flags().BoolVar(&proposalQueueBlockedOnly, "blocked-only", false, "Only include proposals that still have blockers")
	batchBlockedCmd.Flags().IntVar(&proposalQueueLimit, "limit", 0, "Limit the number of proposals included in the blocked summary")
	batchCmd.AddCommand(batchBlockedCmd)

	batchExplainCmd := &cobra.Command{
		Use:   "explain",
		Short: "Explain the dominant blocker and next step for the current filtered batch slice",
		RunE: func(cmd *cobra.Command, args []string) error {
			payload, _, err := loadProposalBatchView("explain", proposalEnv, proposalQueueStatus, proposalQueueNextAction, proposalQueueUrgency, proposalQueueReadyOnly, proposalQueueBlockedOnly, proposalQueueLimit)
			if err != nil {
				return err
			}
			printResponse(payload)
			return nil
		},
	}
	batchExplainCmd.Flags().StringVar(&proposalEnv, "env", "", "Only include proposals in one environment")
	batchExplainCmd.Flags().StringVar(&proposalQueueStatus, "status", "", "Only include proposals in one proposal status")
	batchExplainCmd.Flags().StringVar(&proposalQueueNextAction, "next-action", "", "Only include proposals in one next action such as apply, needs_approval, needs_schedule, or needs_verification")
	batchExplainCmd.Flags().StringVar(&proposalQueueUrgency, "urgency", "", "Only include proposals in one urgency level: fresh, aging, or overdue")
	batchExplainCmd.Flags().BoolVar(&proposalQueueReadyOnly, "ready-only", false, "Only include proposals ready to apply")
	batchExplainCmd.Flags().BoolVar(&proposalQueueBlockedOnly, "blocked-only", false, "Only include proposals that still have blockers")
	batchExplainCmd.Flags().IntVar(&proposalQueueLimit, "limit", 0, "Limit the number of proposals included in the explanation")
	batchCmd.AddCommand(batchExplainCmd)

	batchExportCmd := &cobra.Command{
		Use:   "export [file]",
		Short: "Export a filtered batch queue or digest view to a JSON or YAML file",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			payload, label, err := loadProposalBatchView(proposalBatchView, proposalEnv, proposalQueueStatus, proposalQueueNextAction, proposalQueueUrgency, proposalQueueReadyOnly, proposalQueueBlockedOnly, proposalQueueLimit)
			if err != nil {
				return err
			}
			if err := writeStructuredOutputFile(args[0], payload, label); err != nil {
				return err
			}
			fmt.Printf("Exported %s to %s\n", label, args[0])
			return nil
		},
	}
	batchExportCmd.Flags().StringVar(&proposalBatchView, "view", "queue", "Batch view to export: queue, digest, blocked, or explain")
	batchExportCmd.Flags().StringVar(&proposalEnv, "env", "", "Only include proposals in one environment")
	batchExportCmd.Flags().StringVar(&proposalQueueStatus, "status", "", "Only include proposals in one proposal status")
	batchExportCmd.Flags().StringVar(&proposalQueueNextAction, "next-action", "", "Only include proposals in one next action such as apply, needs_approval, needs_schedule, or needs_verification")
	batchExportCmd.Flags().StringVar(&proposalQueueUrgency, "urgency", "", "Only include proposals in one urgency level: fresh, aging, or overdue")
	batchExportCmd.Flags().BoolVar(&proposalQueueReadyOnly, "ready-only", false, "Only include proposals ready to apply")
	batchExportCmd.Flags().BoolVar(&proposalQueueBlockedOnly, "blocked-only", false, "Only include proposals that still have blockers")
	batchExportCmd.Flags().IntVar(&proposalQueueLimit, "limit", 0, "Limit the number of proposals included in the export")
	batchCmd.AddCommand(batchExportCmd)

	batchApproveCmd := &cobra.Command{
		Use:   "approve",
		Short: "Approve a filtered batch of approval-blocked proposals",
		RunE: func(cmd *cobra.Command, args []string) error {
			path, err := buildProposalBatchMutationPath(dryRun, "approve", proposalReviewer, proposalReviewNote, proposalEnv, proposalQueueStatus, proposalQueueNextAction, proposalQueueUrgency, proposalQueueLimit)
			if err != nil {
				return err
			}
			resp, err := apiClient.Do("POST", path, nil)
			if err != nil {
				return err
			}
			printResponse(resp)
			return nil
		},
	}
	batchApproveCmd.Flags().StringVar(&proposalReviewer, "reviewer", "", "Reviewer identity to record when batch-approving proposals")
	batchApproveCmd.Flags().StringVar(&proposalReviewNote, "review-note", "", "Reviewer note to record when batch-approving proposals")
	batchApproveCmd.Flags().StringVar(&proposalEnv, "env", "", "Only batch-approve proposals in one environment")
	batchApproveCmd.Flags().StringVar(&proposalQueueStatus, "status", "", "Only batch-approve proposals in one proposal status")
	batchApproveCmd.Flags().StringVar(&proposalQueueNextAction, "next-action", "", "Optional guard for the expected queue slice; only needs_approval is allowed here")
	batchApproveCmd.Flags().StringVar(&proposalQueueUrgency, "urgency", "", "Only batch-approve proposals in one urgency level: fresh, aging, or overdue")
	batchApproveCmd.Flags().IntVar(&proposalQueueLimit, "limit", 0, "Limit the number of proposals to approve")
	batchCmd.AddCommand(batchApproveCmd)

	batchApplyCmd := &cobra.Command{
		Use:   "apply",
		Short: "Apply a filtered batch of ready proposals",
		RunE: func(cmd *cobra.Command, args []string) error {
			path, err := buildProposalBatchMutationPath(dryRun, "apply", proposalReviewer, proposalReviewNote, proposalEnv, proposalQueueStatus, proposalQueueNextAction, proposalQueueUrgency, proposalQueueLimit)
			if err != nil {
				return err
			}
			resp, err := apiClient.Do("POST", path, nil)
			if err != nil {
				return err
			}
			printResponse(resp)
			return nil
		},
	}
	batchApplyCmd.Flags().StringVar(&proposalReviewer, "reviewer", "", "Reviewer identity to record when batch-applying ready proposals")
	batchApplyCmd.Flags().StringVar(&proposalReviewNote, "review-note", "", "Reviewer note to record when batch-applying ready proposals")
	batchApplyCmd.Flags().StringVar(&proposalEnv, "env", "", "Only batch-apply ready proposals in one environment")
	batchApplyCmd.Flags().StringVar(&proposalQueueStatus, "status", "", "Only batch-apply proposals in one proposal status")
	batchApplyCmd.Flags().StringVar(&proposalQueueNextAction, "next-action", "", "Optional guard for the expected queue slice; only apply is allowed here")
	batchApplyCmd.Flags().StringVar(&proposalQueueUrgency, "urgency", "", "Only batch-apply proposals in one urgency level: fresh, aging, or overdue")
	batchApplyCmd.Flags().IntVar(&proposalQueueLimit, "limit", 0, "Limit the number of ready proposals to apply")
	batchCmd.AddCommand(batchApplyCmd)

	batchActCmd := &cobra.Command{
		Use:   "act",
		Short: "Run one batch action through a single shared selector-driven entrypoint",
		RunE: func(cmd *cobra.Command, args []string) error {
			return executeProposalBatchAction(
				proposalBatchAction,
				proposalBatchView,
				proposalBatchOutput,
				proposalReviewer,
				proposalReviewNote,
				proposalEnv,
				proposalQueueStatus,
				proposalQueueNextAction,
				proposalQueueUrgency,
				proposalQueueReadyOnly,
				proposalQueueBlockedOnly,
				proposalQueueLimit,
				dryRun,
			)
		},
	}
	batchActCmd.Flags().StringVar(&proposalBatchAction, "action", "", "Batch action to run: approve, apply, blocked, explain, or export")
	batchActCmd.Flags().StringVar(&proposalBatchView, "view", "queue", "Batch view used by export actions: queue, digest, blocked, or explain")
	batchActCmd.Flags().StringVar(&proposalBatchOutput, "output", "", "Output file path used by --action export")
	batchActCmd.Flags().StringVar(&proposalReviewer, "reviewer", "", "Reviewer identity to include for approve/apply actions")
	batchActCmd.Flags().StringVar(&proposalReviewNote, "review-note", "", "Reviewer note to include for approve/apply actions")
	batchActCmd.Flags().StringVar(&proposalEnv, "env", "", "Only include proposals in one environment")
	batchActCmd.Flags().StringVar(&proposalQueueStatus, "status", "", "Only include proposals in one proposal status")
	batchActCmd.Flags().StringVar(&proposalQueueNextAction, "next-action", "", "Only include proposals in one next action such as apply, needs_approval, needs_schedule, or needs_verification")
	batchActCmd.Flags().StringVar(&proposalQueueUrgency, "urgency", "", "Only include proposals in one urgency level: fresh, aging, or overdue")
	batchActCmd.Flags().BoolVar(&proposalQueueReadyOnly, "ready-only", false, "Only include proposals ready to apply")
	batchActCmd.Flags().BoolVar(&proposalQueueBlockedOnly, "blocked-only", false, "Only include proposals that still have blockers")
	batchActCmd.Flags().IntVar(&proposalQueueLimit, "limit", 0, "Limit the number of proposals included in the batch action")
	batchCmd.AddCommand(batchActCmd)

	proposalCmd.AddCommand(batchCmd)

	proposalCmd.AddCommand(&cobra.Command{
		Use:   "show [id]",
		Short: "Show a stored proposal",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			resp, err := apiClient.Do("GET", "/api/v1/proposals/"+url.PathEscape(args[0]), nil)
			if err != nil {
				return err
			}
			printResponse(resp)
			return nil
		},
	})

	proposalCmd.AddCommand(&cobra.Command{
		Use:   "verify [id]",
		Short: "Verify proposal integrity, source lineage, and live drift",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			resp, err := apiClient.Do("GET", "/api/v1/proposals/"+url.PathEscape(args[0])+"/verify", nil)
			if err != nil {
				return err
			}
			printResponse(resp)
			return nil
		},
	})

	proposalCmd.AddCommand(&cobra.Command{
		Use:   "readiness [id]",
		Short: "Explain whether a proposal is ready to apply and what blocks it",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			resp, err := apiClient.Do("GET", "/api/v1/proposals/"+url.PathEscape(args[0])+"/readiness", nil)
			if err != nil {
				return err
			}
			printResponse(resp)
			return nil
		},
	})

	proposalCmd.AddCommand(&cobra.Command{
		Use:   "explain-blocked [id]",
		Short: "Show a concise blocked diagnosis and next step for one proposal",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			resp, err := apiClient.Do("GET", "/api/v1/proposals/"+url.PathEscape(args[0])+"/explain-blocked", nil)
			if err != nil {
				return err
			}
			printResponse(resp)
			return nil
		},
	})

	canaryCmd := &cobra.Command{
		Use:   "canary",
		Short: "Inspect and progress canary proposal rollouts",
	}

	canaryCmd.AddCommand(&cobra.Command{
		Use:   "status [id]",
		Short: "Show current canary rollout status for a proposal",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			resp, err := apiClient.Do("GET", "/api/v1/proposals/"+url.PathEscape(args[0])+"/canary", nil)
			if err != nil {
				return err
			}
			printResponse(resp)
			return nil
		},
	})

	advanceCmd := &cobra.Command{
		Use:   "advance [id]",
		Short: "Advance an active percentage canary rollout to its next planned step",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			path := appendMutationOptions("/api/v1/proposals/"+url.PathEscape(args[0])+"/canary/advance", false)
			path = appendProposalReviewOptions(path, proposalReviewer, proposalReviewNote)
			resp, err := apiClient.Do("POST", path, nil)
			if err != nil {
				return err
			}
			printResponse(resp)
			return nil
		},
	}

	reconcileCmd := &cobra.Command{
		Use:   "reconcile [id]",
		Short: "Evaluate an active canary rollout and automatically advance, complete, or roll it back",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			path := appendMutationOptions("/api/v1/proposals/"+url.PathEscape(args[0])+"/canary/reconcile", false)
			path = appendProposalReviewOptions(path, proposalReviewer, proposalReviewNote)
			resp, err := apiClient.Do("POST", path, nil)
			if err != nil {
				return err
			}
			printResponse(resp)
			return nil
		},
	}

	canaryCmd.AddCommand(&cobra.Command{
		Use:   "evaluate [id]",
		Short: "Evaluate current canary rollout health against configured thresholds",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			resp, err := apiClient.Do("GET", "/api/v1/proposals/"+url.PathEscape(args[0])+"/canary/evaluate", nil)
			if err != nil {
				return err
			}
			printResponse(resp)
			return nil
		},
	})

	applyCmd := &cobra.Command{
		Use:   "apply [id]",
		Short: "Approve and apply a stored proposal",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			path := appendMutationOptions("/api/v1/proposals/"+url.PathEscape(args[0])+"/apply", false)
			path = appendProposalReviewOptions(path, proposalReviewer, proposalReviewNote)
			resp, err := apiClient.Do("POST", path, nil)
			if err != nil {
				return err
			}
			printResponse(resp)
			return nil
		},
	}

	expandCmd := &cobra.Command{
		Use:   "expand [id]",
		Short: "Expand a proposal canary plan or active canary rollout",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			path := appendMutationOptions("/api/v1/proposals/"+url.PathEscape(args[0])+"/canary/expand", false)
			path = appendProposalReviewOptions(path, proposalReviewer, proposalReviewNote)
			path = appendCanaryOptions(path, proposalCanaryServices, proposalCanaryRoutes)
			path = appendCanaryHeaderOptions(path, proposalCanaryHeaders)
			path = appendCanaryPercentOption(path, proposalCanaryPercent)
			path = appendCanaryStepOptions(path, proposalCanarySteps)
			path = appendCanaryGuardOptions(path, proposalCanaryMinRequests, proposalCanaryMaxErrorRate, proposalCanaryMaxP95Latency)
			path = appendCanaryAutoOptions(path, proposalCanaryAuto, proposalCanaryAutoInterval, proposalCanaryAutoReviewer)
			resp, err := apiClient.Do("POST", path, nil)
			if err != nil {
				return err
			}
			printResponse(resp)
			return nil
		},
	}

	completeCmd := &cobra.Command{
		Use:   "complete [id]",
		Short: "Complete an active proposal canary rollout and apply the full proposal",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			path := appendMutationOptions("/api/v1/proposals/"+url.PathEscape(args[0])+"/canary/complete", false)
			path = appendProposalReviewOptions(path, proposalReviewer, proposalReviewNote)
			resp, err := apiClient.Do("POST", path, nil)
			if err != nil {
				return err
			}
			printResponse(resp)
			return nil
		},
	}

	approveCmd := &cobra.Command{
		Use:   "approve [id]",
		Short: "Record an approval for a stored proposal without applying it",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			path := appendMutationOptions("/api/v1/proposals/"+url.PathEscape(args[0])+"/approve", false)
			path = appendProposalReviewOptions(path, proposalReviewer, proposalReviewNote)
			resp, err := apiClient.Do("POST", path, nil)
			if err != nil {
				return err
			}
			printResponse(resp)
			return nil
		},
	}

	promoteCmd := &cobra.Command{
		Use:   "promote [id]",
		Short: "Clone a stored proposal into the next environment with fresh approvals",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			path := appendMutationOptions("/api/v1/proposals/"+url.PathEscape(args[0])+"/promote", false)
			path = appendProposalPromoteOptions(path, proposalProposer, proposalEnv, proposalNotBefore)
			path = appendCanaryOptions(path, proposalCanaryServices, proposalCanaryRoutes)
			path = appendCanaryHeaderOptions(path, proposalCanaryHeaders)
			path = appendCanaryPercentOption(path, proposalCanaryPercent)
			path = appendCanaryStepOptions(path, proposalCanarySteps)
			path = appendCanaryGuardOptions(path, proposalCanaryMinRequests, proposalCanaryMaxErrorRate, proposalCanaryMaxP95Latency)
			path = appendCanaryAutoOptions(path, proposalCanaryAuto, proposalCanaryAutoInterval, proposalCanaryAutoReviewer)
			resp, err := apiClient.Do("POST", path, nil)
			if err != nil {
				return err
			}
			printResponse(resp)
			return nil
		},
	}

	rejectCmd := &cobra.Command{
		Use:   "reject [id]",
		Short: "Reject a stored proposal without applying it",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			path := appendMutationOptions("/api/v1/proposals/"+url.PathEscape(args[0])+"/reject", false)
			path = appendProposalReviewOptions(path, proposalReviewer, proposalReviewNote)
			resp, err := apiClient.Do("POST", path, nil)
			if err != nil {
				return err
			}
			printResponse(resp)
			return nil
		},
	}

	applyCmd.Flags().StringVar(&proposalReviewer, "reviewer", "", "Reviewer identity to record when approving or applying a proposal")
	applyCmd.Flags().StringVar(&proposalReviewNote, "review-note", "", "Reviewer note to record when approving or applying a proposal")
	approveCmd.Flags().StringVar(&proposalReviewer, "reviewer", "", "Reviewer identity to record when approving a proposal")
	approveCmd.Flags().StringVar(&proposalReviewNote, "review-note", "", "Reviewer note to record when approving a proposal")
	promoteCmd.Flags().StringVar(&proposalProposer, "proposer", "", "Identity to record as the creator of the promoted proposal")
	promoteCmd.Flags().StringVar(&proposalEnv, "env", "", "Environment name for the promoted proposal, such as staging or prod")
	promoteCmd.Flags().StringVar(&proposalNotBefore, "not-before", "", "Do not allow the promoted proposal to apply before this RFC3339 timestamp")
	promoteCmd.Flags().StringSliceVar(&proposalCanaryServices, "canary-service", nil, "Optional service names to include in the promoted canary rollout")
	promoteCmd.Flags().StringSliceVar(&proposalCanaryRoutes, "canary-route", nil, "Optional route selectors to include in the promoted canary rollout")
	promoteCmd.Flags().StringSliceVar(&proposalCanaryHeaders, "canary-header", nil, "Optional header matchers to include in the promoted canary rollout, for example X-Iket-Canary=identity-v2")
	promoteCmd.Flags().IntVar(&proposalCanaryPercent, "canary-percent", 0, "Optional percentage of traffic to shift to canary routes, between 1 and 99")
	promoteCmd.Flags().IntSliceVar(&proposalCanarySteps, "canary-step", nil, "Optional canary progression steps, for example --canary-step 10 --canary-step 25 --canary-step 50 --canary-step 100")
	promoteCmd.Flags().IntVar(&proposalCanaryMinRequests, "canary-min-requests", 0, "Optional minimum observed canary requests required before completing the canary")
	promoteCmd.Flags().Float64Var(&proposalCanaryMaxErrorRate, "canary-max-error-rate", 0, "Optional maximum 5xx error rate allowed for the canary, between 0 and 1")
	promoteCmd.Flags().StringVar(&proposalCanaryMaxP95Latency, "canary-max-p95-latency", "", "Optional maximum p95 latency allowed for the canary, for example 500ms or 2s")
	promoteCmd.Flags().BoolVar(&proposalCanaryAuto, "canary-auto", false, "Automatically reconcile active canary rollout steps in the background")
	promoteCmd.Flags().StringVar(&proposalCanaryAutoInterval, "canary-auto-interval", "", "Optional interval for automatic canary reconcile, for example 30s or 5m")
	promoteCmd.Flags().StringVar(&proposalCanaryAutoReviewer, "canary-auto-reviewer", "", "Reviewer identity to record for automatic canary reconcile actions")
	expandCmd.Flags().StringVar(&proposalReviewer, "reviewer", "", "Reviewer identity to record when expanding an active canary rollout")
	expandCmd.Flags().StringVar(&proposalReviewNote, "review-note", "", "Reviewer note to record when expanding an active canary rollout")
	expandCmd.Flags().StringSliceVar(&proposalCanaryServices, "canary-service", nil, "Additional service names to include in the canary rollout")
	expandCmd.Flags().StringSliceVar(&proposalCanaryRoutes, "canary-route", nil, "Additional route selectors to include in the canary rollout")
	expandCmd.Flags().StringSliceVar(&proposalCanaryHeaders, "canary-header", nil, "Additional header matchers to include in the canary rollout, for example X-Iket-Canary=identity-v2")
	expandCmd.Flags().IntVar(&proposalCanaryPercent, "canary-percent", 0, "Optional percentage of traffic to shift to canary routes, between 1 and 99")
	expandCmd.Flags().IntSliceVar(&proposalCanarySteps, "canary-step", nil, "Optional canary progression steps, for example --canary-step 10 --canary-step 25 --canary-step 50 --canary-step 100")
	expandCmd.Flags().IntVar(&proposalCanaryMinRequests, "canary-min-requests", 0, "Optional minimum observed canary requests required before completing the canary")
	expandCmd.Flags().Float64Var(&proposalCanaryMaxErrorRate, "canary-max-error-rate", 0, "Optional maximum 5xx error rate allowed for the canary, between 0 and 1")
	expandCmd.Flags().StringVar(&proposalCanaryMaxP95Latency, "canary-max-p95-latency", "", "Optional maximum p95 latency allowed for the canary, for example 500ms or 2s")
	expandCmd.Flags().BoolVar(&proposalCanaryAuto, "canary-auto", false, "Automatically reconcile active canary rollout steps in the background")
	expandCmd.Flags().StringVar(&proposalCanaryAutoInterval, "canary-auto-interval", "", "Optional interval for automatic canary reconcile, for example 30s or 5m")
	expandCmd.Flags().StringVar(&proposalCanaryAutoReviewer, "canary-auto-reviewer", "", "Reviewer identity to record for automatic canary reconcile actions")
	advanceCmd.Flags().StringVar(&proposalReviewer, "reviewer", "", "Reviewer identity to record when advancing an active canary rollout")
	advanceCmd.Flags().StringVar(&proposalReviewNote, "review-note", "", "Reviewer note to record when advancing an active canary rollout")
	reconcileCmd.Flags().StringVar(&proposalReviewer, "reviewer", "", "Reviewer identity to record when reconciling an active canary rollout")
	reconcileCmd.Flags().StringVar(&proposalReviewNote, "review-note", "", "Reviewer note to record when reconciling an active canary rollout")
	completeCmd.Flags().StringVar(&proposalReviewer, "reviewer", "", "Reviewer identity to record when completing an active canary rollout")
	completeCmd.Flags().StringVar(&proposalReviewNote, "review-note", "", "Reviewer note to record when completing an active canary rollout")
	rejectCmd.Flags().StringVar(&proposalReviewer, "reviewer", "", "Reviewer identity to record when rejecting a proposal")
	rejectCmd.Flags().StringVar(&proposalReviewNote, "review-note", "", "Reviewer note to record when rejecting a proposal")

	proposalCmd.AddCommand(approveCmd)
	proposalCmd.AddCommand(applyCmd)
	canaryCmd.AddCommand(advanceCmd)
	canaryCmd.AddCommand(reconcileCmd)
	canaryCmd.AddCommand(expandCmd)
	canaryCmd.AddCommand(completeCmd)
	proposalCmd.AddCommand(canaryCmd)
	proposalCmd.AddCommand(promoteCmd)
	proposalCmd.AddCommand(rejectCmd)

	rootCmd.AddCommand(proposalCmd)
}

func initNotificationCmd(rootCmd *cobra.Command) {
	var (
		notificationEvent    string
		notificationProposal string
		notificationWebhook  string
		notificationSuccess  string
		notificationLimit    int
	)
	notificationCmd := &cobra.Command{
		Use:   "notification",
		Short: "Notification delivery history and replay",
	}

	deliveriesCmd := &cobra.Command{
		Use:   "deliveries",
		Short: "List notification delivery history",
		RunE: func(cmd *cobra.Command, args []string) error {
			path := "/api/v1/notifications/deliveries"
			path = appendQueryParam(path, "event", notificationEvent)
			path = appendQueryParam(path, "proposal_id", notificationProposal)
			path = appendQueryParam(path, "webhook", notificationWebhook)
			path = appendQueryParam(path, "success", notificationSuccess)
			resp, err := apiClient.Do("GET", path, nil)
			if err != nil {
				return err
			}
			printResponse(resp)
			return nil
		},
	}
	deliveriesCmd.Flags().StringVar(&notificationEvent, "event", "", "Filter notification deliveries by event name")
	deliveriesCmd.Flags().StringVar(&notificationProposal, "proposal", "", "Filter notification deliveries by proposal id")
	deliveriesCmd.Flags().StringVar(&notificationWebhook, "webhook", "", "Filter notification deliveries by webhook name or URL")
	deliveriesCmd.Flags().StringVar(&notificationSuccess, "success", "", "Filter notification deliveries by success state: true or false")
	notificationCmd.AddCommand(deliveriesCmd)

	notificationCmd.AddCommand(&cobra.Command{
		Use:   "show [id]",
		Short: "Show a recorded notification delivery",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			resp, err := apiClient.Do("GET", "/api/v1/notifications/deliveries/"+url.PathEscape(args[0]), nil)
			if err != nil {
				return err
			}
			printResponse(resp)
			return nil
		},
	})

	notificationCmd.AddCommand(&cobra.Command{
		Use:   "replay [id]",
		Short: "Replay a recorded notification delivery",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			resp, err := apiClient.Do("POST", "/api/v1/notifications/deliveries/"+url.PathEscape(args[0])+"/replay", nil)
			if err != nil {
				return err
			}
			printResponse(resp)
			return nil
		},
	})

	replayFailedCmd := &cobra.Command{
		Use:   "replay-failed",
		Short: "Replay failed notification deliveries, optionally filtered",
		RunE: func(cmd *cobra.Command, args []string) error {
			path := "/api/v1/notifications/deliveries/replay-failed"
			path = appendQueryParam(path, "event", notificationEvent)
			path = appendQueryParam(path, "proposal_id", notificationProposal)
			path = appendQueryParam(path, "webhook", notificationWebhook)
			if notificationLimit > 0 {
				path = appendQueryParam(path, "limit", fmt.Sprintf("%d", notificationLimit))
			}
			resp, err := apiClient.Do("POST", path, nil)
			if err != nil {
				return err
			}
			printResponse(resp)
			return nil
		},
	}
	replayFailedCmd.Flags().StringVar(&notificationEvent, "event", "", "Replay only failed deliveries for this event")
	replayFailedCmd.Flags().StringVar(&notificationProposal, "proposal", "", "Replay only failed deliveries for this proposal id")
	replayFailedCmd.Flags().StringVar(&notificationWebhook, "webhook", "", "Replay only failed deliveries for this webhook name or URL")
	replayFailedCmd.Flags().IntVar(&notificationLimit, "limit", 0, "Replay at most this many failed deliveries")
	notificationCmd.AddCommand(replayFailedCmd)

	rootCmd.AddCommand(notificationCmd)
}
