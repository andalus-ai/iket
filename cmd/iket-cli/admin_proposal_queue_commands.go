package main

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

// proposalQueueCommandOptions carries the shared flag state used by queue,
// export, and batch proposal commands.
type proposalQueueCommandOptions struct {
	environment *string
	status *string
	nextAction *string
	urgency *string
	readyOnly *bool
	blockedOnly *bool
	limit *int
	reviewer *string
	reviewNote *string
	batchAction *string
	batchView *string
	batchOutput *string
	dryRun *bool
}

func addProposalQueueAndBatchCommands(proposalCmd *cobra.Command, options proposalQueueCommandOptions) {
	addProposalQueueReadCommands(proposalCmd, options)
	addProposalReadyMutationCommands(proposalCmd, options)
	addProposalBatchCommands(proposalCmd, options)
}

func addProposalQueueReadCommands(proposalCmd *cobra.Command, options proposalQueueCommandOptions) {
	queueCmd := &cobra.Command{
		Use:   "queue",
		Short: "Show proposals with readiness summaries and current blockers",
	}
	queueCmd.Flags().StringVar(options.environment, "env", "", "Filter queue entries to one environment")
	queueCmd.Flags().StringVar(options.status, "status", "", "Filter queue entries to one proposal status")
	queueCmd.Flags().StringVar(options.nextAction, "next-action", "", "Filter queue entries to one next action such as apply, needs_approval, needs_schedule, or needs_verification")
	queueCmd.Flags().StringVar(options.urgency, "urgency", "", "Filter queue entries to one urgency level: fresh, aging, or overdue")
	queueCmd.Flags().BoolVar(options.readyOnly, "ready-only", false, "Only include proposals ready to apply")
	queueCmd.Flags().BoolVar(options.blockedOnly, "blocked-only", false, "Only include proposals that still have blockers")
	queueCmd.Flags().IntVar(options.limit, "limit", 0, "Limit the number of queue entries returned")
	queueCmd.RunE = func(cmd *cobra.Command, args []string) error {
		if *options.readyOnly && *options.blockedOnly {
			return fmt.Errorf("--ready-only and --blocked-only cannot be used together")
		}
		path := "/api/v1/proposals/queue"
		path = appendQueryParam(path, "environment", *options.environment)
		path = appendQueryParam(path, "status", *options.status)
		path = appendQueryParam(path, "next_action", *options.nextAction)
		path = appendQueryParam(path, "urgency", *options.urgency)
		if *options.readyOnly {
			path = appendQueryParam(path, "ready", "true")
		}
		if *options.blockedOnly {
			path = appendQueryParam(path, "ready", "false")
		}
		if *options.limit > 0 {
			path = appendQueryParam(path, "limit", fmt.Sprintf("%d", *options.limit))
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
			digest, err := loadProposalQueueDigest(*options.environment, *options.status, *options.nextAction, *options.urgency, *options.readyOnly, *options.blockedOnly, *options.limit)
			if err != nil {
				return err
			}
			printResponse(digest)
			return nil
		},
	}
	digestCmd.Flags().StringVar(options.environment, "env", "", "Only include proposals in one environment")
	digestCmd.Flags().StringVar(options.status, "status", "", "Only include proposals in one status")
	digestCmd.Flags().StringVar(options.nextAction, "next-action", "", "Only include proposals with one next action such as apply, needs_approval, needs_schedule, or needs_verification")
	digestCmd.Flags().StringVar(options.urgency, "urgency", "", "Only include proposals with one urgency level: fresh, aging, or overdue")
	digestCmd.Flags().BoolVar(options.readyOnly, "ready-only", false, "Only include proposals ready to apply")
	digestCmd.Flags().BoolVar(options.blockedOnly, "blocked-only", false, "Only include proposals that still have blockers")
	digestCmd.Flags().IntVar(options.limit, "limit", 0, "Limit the number of queue entries used for the digest")
	proposalCmd.AddCommand(digestCmd)

	exportDigestCmd := &cobra.Command{
		Use:   "export-digest [file]",
		Short: "Export the compact rollout digest to a JSON or YAML file",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			digest, err := loadProposalQueueDigest(*options.environment, *options.status, *options.nextAction, *options.urgency, *options.readyOnly, *options.blockedOnly, *options.limit)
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
	exportDigestCmd.Flags().StringVar(options.environment, "env", "", "Only include proposals in one environment")
	exportDigestCmd.Flags().StringVar(options.status, "status", "", "Only include proposals in one status")
	exportDigestCmd.Flags().StringVar(options.nextAction, "next-action", "", "Only include proposals with one next action such as apply, needs_approval, needs_schedule, or needs_verification")
	exportDigestCmd.Flags().StringVar(options.urgency, "urgency", "", "Only include proposals with one urgency level: fresh, aging, or overdue")
	exportDigestCmd.Flags().BoolVar(options.readyOnly, "ready-only", false, "Only include proposals ready to apply")
	exportDigestCmd.Flags().BoolVar(options.blockedOnly, "blocked-only", false, "Only include proposals that still have blockers")
	exportDigestCmd.Flags().IntVar(options.limit, "limit", 0, "Limit the number of queue entries used for the digest")
	proposalCmd.AddCommand(exportDigestCmd)

	notifyDigestCmd := &cobra.Command{
		Use:   "notify-digest",
		Short: "Emit proposal queue digest notifications through configured webhooks",
		RunE: func(cmd *cobra.Command, args []string) error {
			path, err := buildProposalQueuePath(*options.environment, *options.status, *options.nextAction, *options.urgency, *options.readyOnly, *options.blockedOnly, *options.limit)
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
	notifyDigestCmd.Flags().StringVar(options.environment, "env", "", "Only include proposals in one environment")
	notifyDigestCmd.Flags().StringVar(options.status, "status", "", "Only include proposals in one status")
	notifyDigestCmd.Flags().StringVar(options.nextAction, "next-action", "", "Only include proposals with one next action such as apply, needs_approval, needs_schedule, or needs_verification")
	notifyDigestCmd.Flags().StringVar(options.urgency, "urgency", "", "Only include proposals with one urgency level: fresh, aging, or overdue")
	notifyDigestCmd.Flags().BoolVar(options.readyOnly, "ready-only", false, "Only include proposals ready to apply")
	notifyDigestCmd.Flags().BoolVar(options.blockedOnly, "blocked-only", false, "Only include proposals that still have blockers")
	notifyDigestCmd.Flags().IntVar(options.limit, "limit", 0, "Limit the number of queue entries used for the digest notification")
	proposalCmd.AddCommand(notifyDigestCmd)

	blockedReportCmd := &cobra.Command{
		Use:   "blocked-report",
		Short: "Summarize blocked proposals by blocker reason",
		RunE: func(cmd *cobra.Command, args []string) error {
			path := "/api/v1/proposals/queue/blocked-report"
			path = appendQueryParam(path, "environment", *options.environment)
			path = appendQueryParam(path, "status", *options.status)
			resp, err := apiClient.Do("GET", path, nil)
			if err != nil {
				return err
			}
			printResponse(resp)
			return nil
		},
	}
	blockedReportCmd.Flags().StringVar(options.environment, "env", "", "Only include blocked proposals in one environment")
	blockedReportCmd.Flags().StringVar(options.status, "status", "", "Only include blocked proposals in one status")
	proposalCmd.AddCommand(blockedReportCmd)

	exportQueueCmd := &cobra.Command{
		Use:   "export-queue [file]",
		Short: "Export the proposal queue to a JSON or YAML file",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if *options.readyOnly && *options.blockedOnly {
				return fmt.Errorf("--ready-only and --blocked-only cannot be used together")
			}
			path := "/api/v1/proposals/queue"
			path = appendQueryParam(path, "environment", *options.environment)
			path = appendQueryParam(path, "status", *options.status)
			path = appendQueryParam(path, "next_action", *options.nextAction)
			path = appendQueryParam(path, "urgency", *options.urgency)
			if *options.readyOnly {
				path = appendQueryParam(path, "ready", "true")
			}
			if *options.blockedOnly {
				path = appendQueryParam(path, "ready", "false")
			}
			if *options.limit > 0 {
				path = appendQueryParam(path, "limit", fmt.Sprintf("%d", *options.limit))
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
	exportQueueCmd.Flags().StringVar(options.environment, "env", "", "Only include queue entries in one environment")
	exportQueueCmd.Flags().StringVar(options.status, "status", "", "Only include queue entries in one status")
	exportQueueCmd.Flags().StringVar(options.nextAction, "next-action", "", "Only include queue entries with one next action such as apply, needs_approval, needs_schedule, or needs_verification")
	exportQueueCmd.Flags().StringVar(options.urgency, "urgency", "", "Only include queue entries with one urgency level: fresh, aging, or overdue")
	exportQueueCmd.Flags().BoolVar(options.readyOnly, "ready-only", false, "Only export proposals ready to apply")
	exportQueueCmd.Flags().BoolVar(options.blockedOnly, "blocked-only", false, "Only export proposals that still have blockers")
	exportQueueCmd.Flags().IntVar(options.limit, "limit", 0, "Limit the number of queue entries exported")
	proposalCmd.AddCommand(exportQueueCmd)

	exportBlockedCmd := &cobra.Command{
		Use:   "export-blocked [file]",
		Short: "Export the blocked proposal report to a JSON or YAML file",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			path := "/api/v1/proposals/queue/blocked-report"
			path = appendQueryParam(path, "environment", *options.environment)
			path = appendQueryParam(path, "status", *options.status)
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
	exportBlockedCmd.Flags().StringVar(options.environment, "env", "", "Only include blocked proposals in one environment")
	exportBlockedCmd.Flags().StringVar(options.status, "status", "", "Only include blocked proposals in one status")
	proposalCmd.AddCommand(exportBlockedCmd)

}

func addProposalReadyMutationCommands(proposalCmd *cobra.Command, options proposalQueueCommandOptions) {
	approveReadyCmd := &cobra.Command{
		Use:   "approve-ready",
		Short: "Record approvals for approval-blocked proposals oldest-first",
		RunE: func(cmd *cobra.Command, args []string) error {
			path := appendMutationOptions("/api/v1/proposals/queue/approve-ready", *options.dryRun)
			path = appendProposalReviewOptions(path, *options.reviewer, *options.reviewNote)
			path = appendQueryParam(path, "environment", *options.environment)
			path = appendQueryParam(path, "status", *options.status)
			path = appendQueryParam(path, "next_action", *options.nextAction)
			path = appendQueryParam(path, "urgency", *options.urgency)
			if *options.limit > 0 {
				path = appendQueryParam(path, "limit", fmt.Sprintf("%d", *options.limit))
			}
			resp, err := apiClient.Do("POST", path, nil)
			if err != nil {
				return err
			}
			printResponse(resp)
			return nil
		},
	}
	approveReadyCmd.Flags().StringVar(options.reviewer, "reviewer", "", "Reviewer identity to record when batch-approving proposals")
	approveReadyCmd.Flags().StringVar(options.reviewNote, "review-note", "", "Reviewer note to record when batch-approving proposals")
	approveReadyCmd.Flags().StringVar(options.environment, "env", "", "Only batch-approve proposals in one environment")
	approveReadyCmd.Flags().StringVar(options.status, "status", "", "Only batch-approve proposals in one proposal status")
	approveReadyCmd.Flags().StringVar(options.nextAction, "next-action", "", "Optional guard for the expected queue slice; only needs_approval is allowed here")
	approveReadyCmd.Flags().StringVar(options.urgency, "urgency", "", "Only batch-approve proposals in one urgency level: fresh, aging, or overdue")
	approveReadyCmd.Flags().IntVar(options.limit, "limit", 0, "Limit the number of proposals to approve")
	proposalCmd.AddCommand(approveReadyCmd)

	applyReadyCmd := &cobra.Command{
		Use:   "apply-ready",
		Short: "Apply ready proposals from the queue oldest-ready-first",
		RunE: func(cmd *cobra.Command, args []string) error {
			path := appendMutationOptions("/api/v1/proposals/queue/apply-ready", *options.dryRun)
			path = appendProposalReviewOptions(path, *options.reviewer, *options.reviewNote)
			path = appendQueryParam(path, "environment", *options.environment)
			path = appendQueryParam(path, "status", *options.status)
			path = appendQueryParam(path, "next_action", *options.nextAction)
			path = appendQueryParam(path, "urgency", *options.urgency)
			if *options.limit > 0 {
				path = appendQueryParam(path, "limit", fmt.Sprintf("%d", *options.limit))
			}
			resp, err := apiClient.Do("POST", path, nil)
			if err != nil {
				return err
			}
			printResponse(resp)
			return nil
		},
	}
	applyReadyCmd.Flags().StringVar(options.reviewer, "reviewer", "", "Reviewer identity to record when batch-applying ready proposals")
	applyReadyCmd.Flags().StringVar(options.reviewNote, "review-note", "", "Reviewer note to record when batch-applying ready proposals")
	applyReadyCmd.Flags().StringVar(options.environment, "env", "", "Only batch-apply ready proposals in one environment")
	applyReadyCmd.Flags().StringVar(options.status, "status", "", "Only batch-apply proposals in one proposal status")
	applyReadyCmd.Flags().StringVar(options.nextAction, "next-action", "", "Optional guard for the expected queue slice; only apply is allowed here")
	applyReadyCmd.Flags().StringVar(options.urgency, "urgency", "", "Only batch-apply proposals in one urgency level: fresh, aging, or overdue")
	applyReadyCmd.Flags().IntVar(options.limit, "limit", 0, "Limit the number of ready proposals to apply")
	proposalCmd.AddCommand(applyReadyCmd)

}

func addProposalBatchCommands(proposalCmd *cobra.Command, options proposalQueueCommandOptions) {
	batchCmd := &cobra.Command{
		Use:   "batch",
		Short: "Preview and execute filtered proposal queue batches",
	}

	batchPreviewCmd := &cobra.Command{
		Use:   "preview",
		Short: "Preview a filtered batch action against the proposal queue",
		RunE: func(cmd *cobra.Command, args []string) error {
			path, err := buildProposalBatchMutationPath(true, *options.batchAction, *options.reviewer, *options.reviewNote, *options.environment, *options.status, *options.nextAction, *options.urgency, *options.limit)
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
	batchPreviewCmd.Flags().StringVar(options.batchAction, "action", "", "Batch action to preview: approve or apply")
	batchPreviewCmd.Flags().StringVar(options.reviewer, "reviewer", "", "Optional reviewer identity to include in the preview request")
	batchPreviewCmd.Flags().StringVar(options.reviewNote, "review-note", "", "Optional reviewer note to include in the preview request")
	batchPreviewCmd.Flags().StringVar(options.environment, "env", "", "Only include proposals in one environment")
	batchPreviewCmd.Flags().StringVar(options.status, "status", "", "Only include proposals in one proposal status")
	batchPreviewCmd.Flags().StringVar(options.nextAction, "next-action", "", "Optional guard for the expected queue slice")
	batchPreviewCmd.Flags().StringVar(options.urgency, "urgency", "", "Only include proposals in one urgency level: fresh, aging, or overdue")
	batchPreviewCmd.Flags().IntVar(options.limit, "limit", 0, "Limit the number of proposals in the batch preview")
	batchCmd.AddCommand(batchPreviewCmd)

	batchBlockedCmd := &cobra.Command{
		Use:   "blocked",
		Short: "Summarize blockers for the current filtered batch slice",
		RunE: func(cmd *cobra.Command, args []string) error {
			payload, label, err := loadProposalBatchView("blocked", *options.environment, *options.status, *options.nextAction, *options.urgency, *options.readyOnly, *options.blockedOnly, *options.limit)
			if err != nil {
				return err
			}
			_ = label
			printResponse(payload)
			return nil
		},
	}
	batchBlockedCmd.Flags().StringVar(options.environment, "env", "", "Only include proposals in one environment")
	batchBlockedCmd.Flags().StringVar(options.status, "status", "", "Only include proposals in one proposal status")
	batchBlockedCmd.Flags().StringVar(options.nextAction, "next-action", "", "Only include proposals in one next action such as apply, needs_approval, needs_schedule, or needs_verification")
	batchBlockedCmd.Flags().StringVar(options.urgency, "urgency", "", "Only include proposals in one urgency level: fresh, aging, or overdue")
	batchBlockedCmd.Flags().BoolVar(options.readyOnly, "ready-only", false, "Only include proposals ready to apply")
	batchBlockedCmd.Flags().BoolVar(options.blockedOnly, "blocked-only", false, "Only include proposals that still have blockers")
	batchBlockedCmd.Flags().IntVar(options.limit, "limit", 0, "Limit the number of proposals included in the blocked summary")
	batchCmd.AddCommand(batchBlockedCmd)

	batchExplainCmd := &cobra.Command{
		Use:   "explain",
		Short: "Explain the dominant blocker and next step for the current filtered batch slice",
		RunE: func(cmd *cobra.Command, args []string) error {
			payload, _, err := loadProposalBatchView("explain", *options.environment, *options.status, *options.nextAction, *options.urgency, *options.readyOnly, *options.blockedOnly, *options.limit)
			if err != nil {
				return err
			}
			printResponse(payload)
			return nil
		},
	}
	batchExplainCmd.Flags().StringVar(options.environment, "env", "", "Only include proposals in one environment")
	batchExplainCmd.Flags().StringVar(options.status, "status", "", "Only include proposals in one proposal status")
	batchExplainCmd.Flags().StringVar(options.nextAction, "next-action", "", "Only include proposals in one next action such as apply, needs_approval, needs_schedule, or needs_verification")
	batchExplainCmd.Flags().StringVar(options.urgency, "urgency", "", "Only include proposals in one urgency level: fresh, aging, or overdue")
	batchExplainCmd.Flags().BoolVar(options.readyOnly, "ready-only", false, "Only include proposals ready to apply")
	batchExplainCmd.Flags().BoolVar(options.blockedOnly, "blocked-only", false, "Only include proposals that still have blockers")
	batchExplainCmd.Flags().IntVar(options.limit, "limit", 0, "Limit the number of proposals included in the explanation")
	batchCmd.AddCommand(batchExplainCmd)

	batchExportCmd := &cobra.Command{
		Use:   "export [file]",
		Short: "Export a filtered batch queue or digest view to a JSON or YAML file",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			payload, label, err := loadProposalBatchView(*options.batchView, *options.environment, *options.status, *options.nextAction, *options.urgency, *options.readyOnly, *options.blockedOnly, *options.limit)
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
	batchExportCmd.Flags().StringVar(options.batchView, "view", "queue", "Batch view to export: queue, digest, blocked, or explain")
	batchExportCmd.Flags().StringVar(options.environment, "env", "", "Only include proposals in one environment")
	batchExportCmd.Flags().StringVar(options.status, "status", "", "Only include proposals in one proposal status")
	batchExportCmd.Flags().StringVar(options.nextAction, "next-action", "", "Only include proposals in one next action such as apply, needs_approval, needs_schedule, or needs_verification")
	batchExportCmd.Flags().StringVar(options.urgency, "urgency", "", "Only include proposals in one urgency level: fresh, aging, or overdue")
	batchExportCmd.Flags().BoolVar(options.readyOnly, "ready-only", false, "Only include proposals ready to apply")
	batchExportCmd.Flags().BoolVar(options.blockedOnly, "blocked-only", false, "Only include proposals that still have blockers")
	batchExportCmd.Flags().IntVar(options.limit, "limit", 0, "Limit the number of proposals included in the export")
	batchCmd.AddCommand(batchExportCmd)

	batchApproveCmd := &cobra.Command{
		Use:   "approve",
		Short: "Approve a filtered batch of approval-blocked proposals",
		RunE: func(cmd *cobra.Command, args []string) error {
			path, err := buildProposalBatchMutationPath(*options.dryRun, "approve", *options.reviewer, *options.reviewNote, *options.environment, *options.status, *options.nextAction, *options.urgency, *options.limit)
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
	batchApproveCmd.Flags().StringVar(options.reviewer, "reviewer", "", "Reviewer identity to record when batch-approving proposals")
	batchApproveCmd.Flags().StringVar(options.reviewNote, "review-note", "", "Reviewer note to record when batch-approving proposals")
	batchApproveCmd.Flags().StringVar(options.environment, "env", "", "Only batch-approve proposals in one environment")
	batchApproveCmd.Flags().StringVar(options.status, "status", "", "Only batch-approve proposals in one proposal status")
	batchApproveCmd.Flags().StringVar(options.nextAction, "next-action", "", "Optional guard for the expected queue slice; only needs_approval is allowed here")
	batchApproveCmd.Flags().StringVar(options.urgency, "urgency", "", "Only batch-approve proposals in one urgency level: fresh, aging, or overdue")
	batchApproveCmd.Flags().IntVar(options.limit, "limit", 0, "Limit the number of proposals to approve")
	batchCmd.AddCommand(batchApproveCmd)

	batchApplyCmd := &cobra.Command{
		Use:   "apply",
		Short: "Apply a filtered batch of ready proposals",
		RunE: func(cmd *cobra.Command, args []string) error {
			path, err := buildProposalBatchMutationPath(*options.dryRun, "apply", *options.reviewer, *options.reviewNote, *options.environment, *options.status, *options.nextAction, *options.urgency, *options.limit)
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
	batchApplyCmd.Flags().StringVar(options.reviewer, "reviewer", "", "Reviewer identity to record when batch-applying ready proposals")
	batchApplyCmd.Flags().StringVar(options.reviewNote, "review-note", "", "Reviewer note to record when batch-applying ready proposals")
	batchApplyCmd.Flags().StringVar(options.environment, "env", "", "Only batch-apply ready proposals in one environment")
	batchApplyCmd.Flags().StringVar(options.status, "status", "", "Only batch-apply proposals in one proposal status")
	batchApplyCmd.Flags().StringVar(options.nextAction, "next-action", "", "Optional guard for the expected queue slice; only apply is allowed here")
	batchApplyCmd.Flags().StringVar(options.urgency, "urgency", "", "Only batch-apply proposals in one urgency level: fresh, aging, or overdue")
	batchApplyCmd.Flags().IntVar(options.limit, "limit", 0, "Limit the number of ready proposals to apply")
	batchCmd.AddCommand(batchApplyCmd)

	batchActCmd := &cobra.Command{
		Use:   "act",
		Short: "Run one batch action through a single shared selector-driven entrypoint",
		RunE: func(cmd *cobra.Command, args []string) error {
			return executeProposalBatchAction(
				*options.batchAction,
				*options.batchView,
				*options.batchOutput,
				*options.reviewer,
				*options.reviewNote,
				*options.environment,
				*options.status,
				*options.nextAction,
				*options.urgency,
				*options.readyOnly,
				*options.blockedOnly,
				*options.limit,
				*options.dryRun,
			)
		},
	}
	batchActCmd.Flags().StringVar(options.batchAction, "action", "", "Batch action to run: approve, apply, blocked, explain, or export")
	batchActCmd.Flags().StringVar(options.batchView, "view", "queue", "Batch view used by export actions: queue, digest, blocked, or explain")
	batchActCmd.Flags().StringVar(options.batchOutput, "output", "", "Output file path used by --action export")
	batchActCmd.Flags().StringVar(options.reviewer, "reviewer", "", "Reviewer identity to include for approve/apply actions")
	batchActCmd.Flags().StringVar(options.reviewNote, "review-note", "", "Reviewer note to include for approve/apply actions")
	batchActCmd.Flags().StringVar(options.environment, "env", "", "Only include proposals in one environment")
	batchActCmd.Flags().StringVar(options.status, "status", "", "Only include proposals in one proposal status")
	batchActCmd.Flags().StringVar(options.nextAction, "next-action", "", "Only include proposals in one next action such as apply, needs_approval, needs_schedule, or needs_verification")
	batchActCmd.Flags().StringVar(options.urgency, "urgency", "", "Only include proposals in one urgency level: fresh, aging, or overdue")
	batchActCmd.Flags().BoolVar(options.readyOnly, "ready-only", false, "Only include proposals ready to apply")
	batchActCmd.Flags().BoolVar(options.blockedOnly, "blocked-only", false, "Only include proposals that still have blockers")
	batchActCmd.Flags().IntVar(options.limit, "limit", 0, "Limit the number of proposals included in the batch action")
	batchCmd.AddCommand(batchActCmd)

	proposalCmd.AddCommand(batchCmd)
}
}