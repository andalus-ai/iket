package main

import (
	"fmt"
	"github.com/spf13/cobra"
	"net/url"
	"strings"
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

	addProposalQueueAndBatchCommands(proposalCmd, proposalQueueCommandOptions{
		environment: &proposalEnv,
		status: &proposalQueueStatus,
		nextAction: &proposalQueueNextAction,
		urgency: &proposalQueueUrgency,
		readyOnly: &proposalQueueReadyOnly,
		blockedOnly: &proposalQueueBlockedOnly,
		limit: &proposalQueueLimit,
		reviewer: &proposalReviewer,
		reviewNote: &proposalReviewNote,
		batchAction: &proposalBatchAction,
		batchView: &proposalBatchView,
		batchOutput: &proposalBatchOutput,
		dryRun: &dryRun,
	})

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

	addProposalMutationCommands(proposalCmd, proposalMutationOptions{
		reviewer: &proposalReviewer,
		reviewNote: &proposalReviewNote,
		proposer: &proposalProposer,
		environment: &proposalEnv,
		notBefore: &proposalNotBefore,
		canaryServices: &proposalCanaryServices,
		canaryRoutes: &proposalCanaryRoutes,
		canaryHeaders: &proposalCanaryHeaders,
		canaryPercent: &proposalCanaryPercent,
		canarySteps: &proposalCanarySteps,
		canaryMinRequests: &proposalCanaryMinRequests,
		canaryMaxErrorRate: &proposalCanaryMaxErrorRate,
		canaryMaxP95Latency: &proposalCanaryMaxP95Latency,
		canaryAuto: &proposalCanaryAuto,
		canaryAutoInterval: &proposalCanaryAutoInterval,
		canaryAutoReviewer: &proposalCanaryAutoReviewer,
	})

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
