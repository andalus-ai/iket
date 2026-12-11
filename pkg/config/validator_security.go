package config

import (
	"fmt"
	"github.com/bhangun/iket/pkg/core/errors"
	"net/url"
	"strings"
	"time"
)

// SecurityConfigRule validates security configuration
type SecurityConfigRule struct{}

func (r *SecurityConfigRule) Validate(cfg *Config) error {
	if err := validateSecurityCORS(cfg.Security); err != nil {
		return err
	}
	if cfg.Security.Jwt.Introspection.Enabled {
		ic := cfg.Security.Jwt.Introspection
		if !cfg.Security.Jwt.NumouAccessTokens {
			return errors.NewValidationError("security.jwt.introspection", "online introspection requires Numou access-token validation")
		}
		u, err := url.Parse(strings.TrimSpace(ic.URL))
		if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil {
			return errors.NewValidationError("security.jwt.introspection.url", "a valid HTTPS introspection URL is required")
		}
		tokenURL, tokenErr := url.Parse(strings.TrimSpace(ic.TokenURL))
		if tokenErr != nil || tokenURL.Scheme != "https" || tokenURL.Host == "" || tokenURL.User != nil || !strings.EqualFold(tokenURL.Host, u.Host) {
			return errors.NewValidationError("security.jwt.introspection.tokenUrl", "a valid HTTPS token URL on the same trusted Identity host is required")
		}
		if strings.TrimSpace(ic.ClientID) == "" || strings.TrimSpace(ic.ClientSecretFile) == "" {
			return errors.NewValidationError("security.jwt.introspection", "dedicated workload clientId and clientSecretFile are required")
		}
		if strings.TrimSpace(ic.WorkloadScope) != "oauth-introspect" {
			return errors.NewValidationError("security.jwt.introspection.workloadScope", "workload scope must be exactly oauth-introspect")
		}
		if strings.TrimSpace(ic.CAFile) == "" || strings.TrimSpace(ic.ClientCertFile) == "" || strings.TrimSpace(ic.ClientKeyFile) == "" {
			return errors.NewValidationError("security.jwt.introspection", "CA, client certificate and client key files are required for mTLS")
		}
		for field, raw := range map[string]string{"timeout": ic.Timeout, "positiveCacheTTL": ic.PositiveCacheTTL, "negativeCacheTTL": ic.NegativeCacheTTL} {
			if strings.TrimSpace(raw) == "" { return errors.NewValidationError("security.jwt.introspection."+field, "duration is required") }
			d, parseErr := time.ParseDuration(raw)
			if parseErr != nil || d <= 0 || (field == "timeout" && d > 10*time.Second) { return errors.NewValidationError("security.jwt.introspection."+field, "duration must be positive; timeout must not exceed 10s") }
		}
		positive, _ := time.ParseDuration(ic.PositiveCacheTTL)
		negative, _ := time.ParseDuration(ic.NegativeCacheTTL)
		if positive > 5*time.Second || negative > time.Second {
			return errors.NewValidationError("security.jwt.introspection", "positive cache TTL must be <= 5s and negative cache TTL <= 1s")
		}
		if ic.CacheMaxEntries < 1 || ic.CacheMaxEntries > 100000 {
			return errors.NewValidationError("security.jwt.introspection.cacheMaxEntries", "cache max entries must be between 1 and 100000")
		}
	}
	if cfg.Security.Jwt.NumouAccessTokens {
		if !cfg.Security.Jwt.Enabled {
			return errors.NewValidationError("security.jwt.enabled", "JWT must be enabled for Numou access tokens")
		}
		jwtCfg := cfg.Security.Jwt
		hasJWKS := strings.TrimSpace(jwtCfg.JWKSURL) != ""
		hasStaticKey := strings.TrimSpace(jwtCfg.PublicKeyFile) != ""
		if hasJWKS == hasStaticKey {
			return errors.NewValidationError("security.jwt", "configure exactly one of publicKeyFile or jwksUrl for Numou access tokens")
		}
		if strings.TrimSpace(jwtCfg.Issuer) == "" || strings.TrimSpace(jwtCfg.Audience) == "" {
			return errors.NewValidationError("security.jwt.issuer/audience", "issuer and audience are required for Numou access tokens")
		}
		if hasJWKS {
			issuerURL, issuerErr := url.Parse(strings.TrimSpace(jwtCfg.Issuer))
			jwksURL, jwksErr := url.Parse(strings.TrimSpace(jwtCfg.JWKSURL))
			if issuerErr != nil || issuerURL.Scheme != "https" || issuerURL.Host == "" ||
				jwksErr != nil || jwksURL.Scheme != "https" || jwksURL.Host == "" ||
				jwksURL.User != nil || jwksURL.Fragment != "" || !strings.EqualFold(issuerURL.Host, jwksURL.Host) {
				return errors.NewValidationError("security.jwt.jwksUrl", "JWKS URL must be HTTPS on the configured Identity issuer host")
			}
			cacheTTL, cacheErr := time.ParseDuration(jwtCfg.JWKSCacheTTL)
			staleTTL, staleErr := time.ParseDuration(jwtCfg.JWKSStaleTTL)
			refreshTimeout, timeoutErr := time.ParseDuration(jwtCfg.JWKSRefreshTimeout)
			if cacheErr != nil || cacheTTL < 30*time.Second || cacheTTL > time.Hour {
				return errors.NewValidationError("security.jwt.jwksCacheTTL", "JWKS cache TTL must be between 30s and 1h")
			}
			if staleErr != nil || staleTTL < cacheTTL || staleTTL > time.Hour {
				return errors.NewValidationError("security.jwt.jwksStaleTTL", "JWKS stale TTL must be at least the cache TTL and no more than 1h")
			}
			if timeoutErr != nil || refreshTimeout <= 0 || refreshTimeout > 10*time.Second {
				return errors.NewValidationError("security.jwt.jwksRefreshTimeout", "JWKS refresh timeout must be positive and no more than 10s")
			}
			if jwtCfg.JWKSMaxKeys < 1 || jwtCfg.JWKSMaxKeys > 32 {
				return errors.NewValidationError("security.jwt.jwksMaxKeys", "JWKS max keys must be between 1 and 32")
			}
		}
		if len(cfg.Security.Jwt.Algorithms) != 1 || cfg.Security.Jwt.Algorithms[0] != "RS256" {
			return errors.NewValidationError("security.jwt.algorithms", "Numou access tokens require RS256 only")
		}
	}
	if cfg.Security.TLS.Enabled {
		if cfg.Security.TLS.CertFile == "" {
			return errors.NewValidationError("security.tls.certFile", "certificate file is required when TLS is enabled")
		}
		if cfg.Security.TLS.KeyFile == "" {
			return errors.NewValidationError("security.tls.keyFile", "private key file is required when TLS is enabled")
		}
		if cfg.Security.TLS.Port < 0 || cfg.Security.TLS.Port > 65535 {
			return errors.NewValidationError("security.tls.port", "TLS port must be between 0 and 65535")
		}
		if cfg.Security.TLS.HTTP3Port < 0 || cfg.Security.TLS.HTTP3Port > 65535 {
			return errors.NewValidationError("security.tls.http3Port", "HTTP/3 port must be between 0 and 65535")
		}
		if cfg.Security.TLS.EnrollmentPort < 0 || cfg.Security.TLS.EnrollmentPort > 65535 {
			return errors.NewValidationError("security.tls.enrollmentPort", "enrollment TLS port must be between 0 and 65535")
		}
		if cfg.Security.TLS.EnrollmentMaxActive < 0 {
			return errors.NewValidationError("security.tls.enrollmentMaxActive", "enrollment max active must be zero or greater")
		}
	}
	if cfg.Security.TLS.HTTP3Enabled && !cfg.Security.TLS.Enabled {
		return errors.NewValidationError("security.tls.http3Enabled", "HTTP/3 requires TLS to be enabled")
	}

	if cfg.Security.EnableBasicAuth {
		if len(cfg.Security.BasicAuthUsers) == 0 {
			return errors.NewValidationError("security.basicAuthUsers", "at least one user is required when basic auth is enabled")
		}
	}

	// Validate clients map if present
	if cfg.Security.Clients != nil {
		if len(cfg.Security.Clients) == 0 {
			return errors.NewValidationError("security.clients", "at least one client must be configured if clients map is present")
		}
		for k, v := range cfg.Security.Clients {
			if k == "" || v == "" {
				return errors.NewValidationError("security.clients", "client ID and secret must not be empty")
			}
		}
	}

	if cfg.Security.MutationPolicy.RequireNoteForHighImpact && !cfg.Security.MutationPolicy.Enabled {
		return errors.NewValidationError("security.mutationPolicy.enabled", "mutation policy must be enabled before requiring notes for high-impact actions")
	}
	if cfg.Security.MutationPolicy.RequireChangeRefForHighImpact && !cfg.Security.MutationPolicy.Enabled {
		return errors.NewValidationError("security.mutationPolicy.enabled", "mutation policy must be enabled before requiring change references for high-impact actions")
	}
	if cfg.Security.MutationPolicy.RequireDifferentReviewerForProposals && !cfg.Security.MutationPolicy.Enabled {
		return errors.NewValidationError("security.mutationPolicy.enabled", "mutation policy must be enabled before requiring different proposal reviewers")
	}
	if cfg.Security.MutationPolicy.RequireNotBeforeForHighImpactProposals && !cfg.Security.MutationPolicy.Enabled {
		return errors.NewValidationError("security.mutationPolicy.enabled", "mutation policy must be enabled before requiring proposal schedule windows")
	}
	if cfg.Security.MutationPolicy.RequireVerificationForPromotedHighImpactProposals && !cfg.Security.MutationPolicy.Enabled {
		return errors.NewValidationError("security.mutationPolicy.enabled", "mutation policy must be enabled before requiring promoted proposal verification")
	}
	if cfg.Security.MutationPolicy.RequireShadowEvaluationForPromotedHighImpactProposals && !cfg.Security.MutationPolicy.Enabled {
		return errors.NewValidationError("security.mutationPolicy.enabled", "mutation policy must be enabled before requiring promoted proposal shadow evaluation")
	}
	if cfg.Security.MutationPolicy.MinShadowHealthyVerificationsForPromotedHighImpactProposals < 0 {
		return errors.NewValidationError("security.mutationPolicy.minShadowHealthyVerificationsForPromotedHighImpactProposals", "minimum shadow healthy verifications must be zero or greater")
	}
	if cfg.Security.MutationPolicy.MinShadowHealthyVerificationsForPromotedHighImpactProposals > 0 && !cfg.Security.MutationPolicy.Enabled {
		return errors.NewValidationError("security.mutationPolicy.enabled", "mutation policy must be enabled before requiring a shadow verification streak")
	}
	if strings.TrimSpace(cfg.Security.MutationPolicy.MaxProposalAge) != "" && !cfg.Security.MutationPolicy.Enabled {
		return errors.NewValidationError("security.mutationPolicy.enabled", "mutation policy must be enabled before limiting proposal age")
	}
	if strings.TrimSpace(cfg.Security.MutationPolicy.MaxApprovalAge) != "" && !cfg.Security.MutationPolicy.Enabled {
		return errors.NewValidationError("security.mutationPolicy.enabled", "mutation policy must be enabled before limiting approval age")
	}
	if len(cfg.Security.MutationPolicy.BlockedApplyWindows) > 0 && !cfg.Security.MutationPolicy.Enabled {
		return errors.NewValidationError("security.mutationPolicy.enabled", "mutation policy must be enabled before configuring blocked apply windows")
	}
	if cfg.Security.MutationPolicy.MinApproversForHighImpactProposals < 0 {
		return errors.NewValidationError("security.mutationPolicy.minApproversForHighImpactProposals", "minimum approvers must be zero or greater")
	}
	if cfg.Security.MutationPolicy.MinApproversForHighImpactProposals > 0 && !cfg.Security.MutationPolicy.Enabled {
		return errors.NewValidationError("security.mutationPolicy.enabled", "mutation policy must be enabled before requiring proposal approvers")
	}
	if strings.TrimSpace(cfg.Security.MutationPolicy.MaxProposalAge) != "" {
		if _, err := time.ParseDuration(strings.TrimSpace(cfg.Security.MutationPolicy.MaxProposalAge)); err != nil {
			return errors.NewValidationError("security.mutationPolicy.maxProposalAge", "max proposal age must use a valid duration format")
		}
	}
	if strings.TrimSpace(cfg.Security.MutationPolicy.MaxApprovalAge) != "" {
		if _, err := time.ParseDuration(strings.TrimSpace(cfg.Security.MutationPolicy.MaxApprovalAge)); err != nil {
			return errors.NewValidationError("security.mutationPolicy.maxApprovalAge", "max approval age must use a valid duration format")
		}
	}
	for _, scope := range cfg.Security.MutationPolicy.EnforcedScopes {
		switch strings.ToLower(strings.TrimSpace(scope)) {
		case "", "all", "config", "services", "routes", "plugins", "clients", "revisions", "high_impact":
		default:
			return errors.NewValidationError("security.mutationPolicy.enforcedScopes", "mutation policy scope must be one of all, config, services, routes, plugins, clients, revisions, or high_impact")
		}
	}
	for i, window := range cfg.Security.MutationPolicy.BlockedApplyWindows {
		if strings.TrimSpace(window.Start) == "" || strings.TrimSpace(window.End) == "" {
			return errors.NewValidationError(fmt.Sprintf("security.mutationPolicy.blockedApplyWindows[%d]", i), "blocked apply windows require both start and end times")
		}
		if _, err := time.Parse("15:04", strings.TrimSpace(window.Start)); err != nil {
			return errors.NewValidationError(fmt.Sprintf("security.mutationPolicy.blockedApplyWindows[%d].start", i), "start must use HH:MM 24-hour format")
		}
		if _, err := time.Parse("15:04", strings.TrimSpace(window.End)); err != nil {
			return errors.NewValidationError(fmt.Sprintf("security.mutationPolicy.blockedApplyWindows[%d].end", i), "end must use HH:MM 24-hour format")
		}
		if strings.TrimSpace(window.Start) == strings.TrimSpace(window.End) {
			return errors.NewValidationError(fmt.Sprintf("security.mutationPolicy.blockedApplyWindows[%d]", i), "blocked apply window start and end must differ")
		}
		if tz := strings.TrimSpace(window.Timezone); tz != "" {
			if _, err := time.LoadLocation(tz); err != nil {
				return errors.NewValidationError(fmt.Sprintf("security.mutationPolicy.blockedApplyWindows[%d].timezone", i), "timezone must be a valid IANA timezone")
			}
		}
		for _, day := range window.Days {
			if !isKnownPolicyWeekday(day) {
				return errors.NewValidationError(fmt.Sprintf("security.mutationPolicy.blockedApplyWindows[%d].days", i), "days must use weekday names such as mon, tue, wed, thu, fri, sat, or sun")
			}
		}
		for _, scope := range window.Scopes {
			switch strings.ToLower(strings.TrimSpace(scope)) {
			case "", "all", "config", "services", "routes", "plugins", "clients", "revisions", "high_impact":
			default:
				return errors.NewValidationError(fmt.Sprintf("security.mutationPolicy.blockedApplyWindows[%d].scopes", i), "blocked apply window scope must be one of all, config, services, routes, plugins, clients, revisions, or high_impact")
			}
		}
	}
	if err := validateProposalQueueUrgencyThresholds("security.mutationPolicy.proposalQueue.defaultUrgency", cfg.Security.MutationPolicy.ProposalQueue.DefaultUrgency); err != nil {
		return err
	}
	for environment, thresholds := range cfg.Security.MutationPolicy.ProposalQueue.EnvironmentUrgency {
		envName := strings.TrimSpace(environment)
		if envName == "" {
			return errors.NewValidationError("security.mutationPolicy.proposalQueue.environmentUrgency", "environment urgency overrides require a non-empty environment key")
		}
		if err := validateProposalQueueUrgencyThresholds(fmt.Sprintf("security.mutationPolicy.proposalQueue.environmentUrgency.%s", envName), thresholds); err != nil {
			return err
		}
	}
	if err := validateProposalQueueNotificationPolicy("security.mutationPolicy.proposalQueue.notifications", cfg.Security.MutationPolicy.ProposalQueue.Notifications); err != nil {
		return err
	}
	if err := validatePolicyAlertNotificationPolicy("security.mutationPolicy.policyAlertNotifications", cfg.Security.MutationPolicy.PolicyAlertNotifications); err != nil {
		return err
	}
	if err := validatePolicyAlertNotificationPolicy("security.mutationPolicy.limitAlertNotifications", cfg.Security.MutationPolicy.LimitAlertNotifications); err != nil {
		return err
	}
	if err := validatePolicyAlertNotificationPolicy("security.mutationPolicy.limitClassAlertNotifications", cfg.Security.MutationPolicy.LimitClassAlertNotifications); err != nil {
		return err
	}
	if err := validatePolicyAlertNotificationPolicy("security.mutationPolicy.limitClassSnoozeNotifications", cfg.Security.MutationPolicy.LimitClassSnoozeNotifications); err != nil {
		return err
	}
	for name, classConfig := range cfg.Security.LimitAlertBucketClasses {
		className := strings.TrimSpace(name)
		if className == "" {
			return errors.NewValidationError("security.limitAlertBucketClasses", "limit alert bucket classes require a non-empty name")
		}
		if err := validateLimitAlertBucketClassConfig("security.limitAlertBucketClasses."+className, classConfig); err != nil {
			return err
		}
	}
	for name, preset := range cfg.Security.LimiterClassPresets {
		presetName := strings.TrimSpace(name)
		if presetName == "" {
			return errors.NewValidationError("security.limiterClassPresets", "limiter class presets require a non-empty name")
		}
		if err := validateLimiterClassPolicyPreset("security.limiterClassPresets."+presetName, preset, cfg.Security.LimitAlertBucketClasses); err != nil {
			return err
		}
	}
	for name, preset := range cfg.Security.LimitClassDigestHiddenStrategyPolicyPresets {
		presetName := strings.TrimSpace(name)
		if presetName == "" {
			return errors.NewValidationError("security.limitClassDigestHiddenStrategyPolicyPresets", "limit class digest hidden strategy policy presets require a non-empty name")
		}
		if err := validateLimitClassDigestHiddenStrategyPolicy("security.limitClassDigestHiddenStrategyPolicyPresets."+presetName, &preset); err != nil {
			return err
		}
	}
	for name, profile := range cfg.Security.LimitClassDigestProfiles {
		profileName := strings.TrimSpace(name)
		if profileName == "" {
			return errors.NewValidationError("security.limitClassDigestProfiles", "limit class digest profiles require a non-empty name")
		}
		if err := validateNotificationWebhookLimitAlertFilters("security.limitClassDigestProfiles."+profileName, NotificationWebhook{
			MinLimitAlertSeverity:                                               profile.MinLimitAlertSeverity,
			MinLimitAlertBucketClassPriority:                                    profile.MinLimitAlertBucketClassPriority,
			LimitClassDigestTypes:                                               profile.LimitClassDigestTypes,
			LimitClassDigestSummaryOnlyTypes:                                    profile.LimitClassDigestSummaryOnlyTypes,
			LimitClassDigestMinSeverity:                                         profile.LimitClassDigestMinSeverity,
			LimitClassDigestSeverities:                                          profile.LimitClassDigestSeverities,
			LimitClassDigestMinBucketClassPriority:                              profile.LimitClassDigestMinBucketClassPriority,
			LimitClassDigestMaxBucketClasses:                                    profile.LimitClassDigestMaxBucketClasses,
			LimitClassDigestMinSummarySeverity:                                  profile.LimitClassDigestMinSummarySeverity,
			LimitClassDigestMinSummaryBucketClassPriority:                       profile.LimitClassDigestMinSummaryBucketClassPriority,
			LimitClassDigestSummarySortMode:                                     profile.LimitClassDigestSummarySortMode,
			LimitClassDigestMinSummaryCount:                                     profile.LimitClassDigestMinSummaryCount,
			LimitClassDigestOtherBucketLabel:                                    profile.LimitClassDigestOtherBucketLabel,
			LimitClassDigestOverflowReasons:                                     profile.LimitClassDigestOverflowReasons,
			LimitClassDigestOverflowReasonLabels:                                profile.LimitClassDigestOverflowReasonLabels,
			LimitClassDigestOverflowReasonGroups:                                profile.LimitClassDigestOverflowReasonGroups,
			LimitClassDigestOverflowReasonOrder:                                 profile.LimitClassDigestOverflowReasonOrder,
			LimitClassDigestMaxOverflowReasons:                                  profile.LimitClassDigestMaxOverflowReasons,
			LimitClassDigestTruncatedReasonBucketLabel:                          profile.LimitClassDigestTruncatedReasonBucketLabel,
			LimitClassDigestTruncatedReasonBucketMode:                           profile.LimitClassDigestTruncatedReasonBucketMode,
			LimitClassDigestTruncatedReasonBucketMaxReasons:                     profile.LimitClassDigestTruncatedReasonBucketMaxReasons,
			LimitClassDigestTruncatedReasonBucketReasonOrder:                    profile.LimitClassDigestTruncatedReasonBucketReasonOrder,
			LimitClassDigestTruncatedReasonBucketMinSeverity:                    profile.LimitClassDigestTruncatedReasonBucketMinSeverity,
			LimitClassDigestTruncatedReasonBucketSeverities:                     profile.LimitClassDigestTruncatedReasonBucketSeverities,
			LimitClassDigestTruncatedReasonBucketSortMode:                       profile.LimitClassDigestTruncatedReasonBucketSortMode,
			LimitClassDigestTruncatedReasonBucketDominantReasonStrategy:         profile.LimitClassDigestTruncatedReasonBucketDominantReasonStrategy,
			LimitClassDigestTruncatedReasonBucketHiddenStrategyOrder:            profile.LimitClassDigestTruncatedReasonBucketHiddenStrategyOrder,
			LimitClassDigestTruncatedReasonBucketHiddenStrategyDominantMode:     profile.LimitClassDigestTruncatedReasonBucketHiddenStrategyDominantMode,
			LimitClassDigestTruncatedReasonBucketHiddenStrategyPriorityWeight:   profile.LimitClassDigestTruncatedReasonBucketHiddenStrategyPriorityWeight,
			LimitClassDigestTruncatedReasonBucketHiddenStrategyReasonWeight:     profile.LimitClassDigestTruncatedReasonBucketHiddenStrategyReasonWeight,
			LimitClassDigestTruncatedReasonBucketHiddenStrategyItemWeight:       profile.LimitClassDigestTruncatedReasonBucketHiddenStrategyItemWeight,
			LimitClassDigestTruncatedReasonBucketHiddenStrategyPriorityCap:      profile.LimitClassDigestTruncatedReasonBucketHiddenStrategyPriorityCap,
			LimitClassDigestTruncatedReasonBucketHiddenStrategyReasonCap:        profile.LimitClassDigestTruncatedReasonBucketHiddenStrategyReasonCap,
			LimitClassDigestTruncatedReasonBucketHiddenStrategyItemCap:          profile.LimitClassDigestTruncatedReasonBucketHiddenStrategyItemCap,
			LimitClassDigestTruncatedReasonBucketHiddenStrategyMinReasons:       profile.LimitClassDigestTruncatedReasonBucketHiddenStrategyMinReasons,
			LimitClassDigestTruncatedReasonBucketHiddenStrategyMinItems:         profile.LimitClassDigestTruncatedReasonBucketHiddenStrategyMinItems,
			LimitClassDigestTruncatedReasonBucketExactSeverityPolicyPresetChain: profile.LimitClassDigestTruncatedReasonBucketExactSeverityPolicyPresetChain,
			LimitClassDigestTruncatedReasonBucketExactSeverityPolicyPreset:      profile.LimitClassDigestTruncatedReasonBucketExactSeverityPolicyPreset,
			LimitClassDigestTruncatedReasonBucketExactSeverityPolicy:            profile.LimitClassDigestTruncatedReasonBucketExactSeverityPolicy,
			LimitClassDigestTruncatedReasonBucketExactSeverityPriorityCap:       profile.LimitClassDigestTruncatedReasonBucketExactSeverityPriorityCap,
			LimitClassDigestTruncatedReasonBucketExactSeverityReasonCap:         profile.LimitClassDigestTruncatedReasonBucketExactSeverityReasonCap,
			LimitClassDigestTruncatedReasonBucketExactSeverityItemCap:           profile.LimitClassDigestTruncatedReasonBucketExactSeverityItemCap,
			LimitClassDigestTruncatedReasonBucketExactSeverityPriorityWeight:    profile.LimitClassDigestTruncatedReasonBucketExactSeverityPriorityWeight,
			LimitClassDigestTruncatedReasonBucketExactSeverityReasonWeight:      profile.LimitClassDigestTruncatedReasonBucketExactSeverityReasonWeight,
			LimitClassDigestTruncatedReasonBucketExactSeverityItemWeight:        profile.LimitClassDigestTruncatedReasonBucketExactSeverityItemWeight,
			LimitClassDigestTruncatedReasonBucketExactSeverityDominantMode:      profile.LimitClassDigestTruncatedReasonBucketExactSeverityDominantMode,
			LimitClassDigestTruncatedReasonBucketExactSeverityMinReasons:        profile.LimitClassDigestTruncatedReasonBucketExactSeverityMinReasons,
			LimitClassDigestTruncatedReasonBucketExactSeverityMinItems:          profile.LimitClassDigestTruncatedReasonBucketExactSeverityMinItems,
			LimitClassDigestTruncatedReasonBucketMinSeverityPolicyPresetChain:   profile.LimitClassDigestTruncatedReasonBucketMinSeverityPolicyPresetChain,
			LimitClassDigestTruncatedReasonBucketMinSeverityPolicyPreset:        profile.LimitClassDigestTruncatedReasonBucketMinSeverityPolicyPreset,
			LimitClassDigestTruncatedReasonBucketMinSeverityPolicy:              profile.LimitClassDigestTruncatedReasonBucketMinSeverityPolicy,
			LimitClassDigestTruncatedReasonBucketMinSeverityPriorityCap:         profile.LimitClassDigestTruncatedReasonBucketMinSeverityPriorityCap,
			LimitClassDigestTruncatedReasonBucketMinSeverityReasonCap:           profile.LimitClassDigestTruncatedReasonBucketMinSeverityReasonCap,
			LimitClassDigestTruncatedReasonBucketMinSeverityItemCap:             profile.LimitClassDigestTruncatedReasonBucketMinSeverityItemCap,
			LimitClassDigestTruncatedReasonBucketMinSeverityPriorityWeight:      profile.LimitClassDigestTruncatedReasonBucketMinSeverityPriorityWeight,
			LimitClassDigestTruncatedReasonBucketMinSeverityReasonWeight:        profile.LimitClassDigestTruncatedReasonBucketMinSeverityReasonWeight,
			LimitClassDigestTruncatedReasonBucketMinSeverityItemWeight:          profile.LimitClassDigestTruncatedReasonBucketMinSeverityItemWeight,
			LimitClassDigestTruncatedReasonBucketMinSeverityDominantMode:        profile.LimitClassDigestTruncatedReasonBucketMinSeverityDominantMode,
			LimitClassDigestTruncatedReasonBucketMinSeverityMinReasons:          profile.LimitClassDigestTruncatedReasonBucketMinSeverityMinReasons,
			LimitClassDigestTruncatedReasonBucketMinSeverityMinItems:            profile.LimitClassDigestTruncatedReasonBucketMinSeverityMinItems,
			LimitClassDigestTruncatedReasonBucketMaxReasonsPolicyPresetChain:    profile.LimitClassDigestTruncatedReasonBucketMaxReasonsPolicyPresetChain,
			LimitClassDigestTruncatedReasonBucketMaxReasonsPolicyPreset:         profile.LimitClassDigestTruncatedReasonBucketMaxReasonsPolicyPreset,
			LimitClassDigestTruncatedReasonBucketMaxReasonsPolicy:               profile.LimitClassDigestTruncatedReasonBucketMaxReasonsPolicy,
			LimitClassDigestTruncatedReasonBucketMaxReasonsPriorityCap:          profile.LimitClassDigestTruncatedReasonBucketMaxReasonsPriorityCap,
			LimitClassDigestTruncatedReasonBucketMaxReasonsReasonCap:            profile.LimitClassDigestTruncatedReasonBucketMaxReasonsReasonCap,
			LimitClassDigestTruncatedReasonBucketMaxReasonsItemCap:              profile.LimitClassDigestTruncatedReasonBucketMaxReasonsItemCap,
			LimitClassDigestTruncatedReasonBucketMaxReasonsPriorityWeight:       profile.LimitClassDigestTruncatedReasonBucketMaxReasonsPriorityWeight,
			LimitClassDigestTruncatedReasonBucketMaxReasonsReasonWeight:         profile.LimitClassDigestTruncatedReasonBucketMaxReasonsReasonWeight,
			LimitClassDigestTruncatedReasonBucketMaxReasonsItemWeight:           profile.LimitClassDigestTruncatedReasonBucketMaxReasonsItemWeight,
			LimitClassDigestTruncatedReasonBucketMaxReasonsDominantMode:         profile.LimitClassDigestTruncatedReasonBucketMaxReasonsDominantMode,
			LimitClassDigestTruncatedReasonBucketMaxReasonsMinReasons:           profile.LimitClassDigestTruncatedReasonBucketMaxReasonsMinReasons,
			LimitClassDigestTruncatedReasonBucketMaxReasonsMinItems:             profile.LimitClassDigestTruncatedReasonBucketMaxReasonsMinItems,
			LimitClassDigestMaxSummaryBucketClasses:                             profile.LimitClassDigestMaxSummaryBucketClasses,
			LimitAlertTypes:                                                     profile.LimitAlertTypes,
			LimitAlertKeyTypes:                                                  profile.LimitAlertKeyTypes,
			LimitAlertBucketClasses:                                             profile.LimitAlertBucketClasses,
			LimitAlertBucketIDRegex:                                             profile.LimitAlertBucketIDRegex,
			LimitAlertCooldown:                                                  profile.LimitAlertCooldown,
			LimitClassSnoozeExpiryCooldown:                                      profile.LimitClassSnoozeExpiryCooldown,
			LimitClassSnoozeExpiryWithin:                                        profile.LimitClassSnoozeExpiryWithin,
			LimitClassSnoozeExpiryStages:                                        profile.LimitClassSnoozeExpiryStages,
			LimitClassSnoozeEventTypes:                                          profile.LimitClassSnoozeEventTypes,
		}, cfg.Security.LimitAlertBucketClasses, cfg.Security.LimitClassDigestHiddenStrategyPolicyPresets); err != nil {
			return err
		}
	}
	for name, profile := range cfg.Security.LimitAlertProfiles {
		profileName := strings.TrimSpace(name)
		if profileName == "" {
			return errors.NewValidationError("security.limitAlertProfiles", "limit alert profiles require a non-empty name")
		}
		if err := validateNotificationWebhookLimitAlertFilters("security.limitAlertProfiles."+profileName, NotificationWebhook{
			MinLimitAlertSeverity:                                               profile.MinLimitAlertSeverity,
			MinLimitAlertBucketClassPriority:                                    profile.MinLimitAlertBucketClassPriority,
			LimitClassDigestTypes:                                               profile.LimitClassDigestTypes,
			LimitClassDigestSummaryOnlyTypes:                                    profile.LimitClassDigestSummaryOnlyTypes,
			LimitClassDigestMinSeverity:                                         profile.LimitClassDigestMinSeverity,
			LimitClassDigestSeverities:                                          profile.LimitClassDigestSeverities,
			LimitClassDigestMinBucketClassPriority:                              profile.LimitClassDigestMinBucketClassPriority,
			LimitClassDigestMaxBucketClasses:                                    profile.LimitClassDigestMaxBucketClasses,
			LimitClassDigestMinSummarySeverity:                                  profile.LimitClassDigestMinSummarySeverity,
			LimitClassDigestMinSummaryBucketClassPriority:                       profile.LimitClassDigestMinSummaryBucketClassPriority,
			LimitClassDigestSummarySortMode:                                     profile.LimitClassDigestSummarySortMode,
			LimitClassDigestMinSummaryCount:                                     profile.LimitClassDigestMinSummaryCount,
			LimitClassDigestOtherBucketLabel:                                    profile.LimitClassDigestOtherBucketLabel,
			LimitClassDigestOverflowReasons:                                     profile.LimitClassDigestOverflowReasons,
			LimitClassDigestOverflowReasonLabels:                                profile.LimitClassDigestOverflowReasonLabels,
			LimitClassDigestOverflowReasonGroups:                                profile.LimitClassDigestOverflowReasonGroups,
			LimitClassDigestOverflowReasonOrder:                                 profile.LimitClassDigestOverflowReasonOrder,
			LimitClassDigestMaxOverflowReasons:                                  profile.LimitClassDigestMaxOverflowReasons,
			LimitClassDigestTruncatedReasonBucketLabel:                          profile.LimitClassDigestTruncatedReasonBucketLabel,
			LimitClassDigestTruncatedReasonBucketMode:                           profile.LimitClassDigestTruncatedReasonBucketMode,
			LimitClassDigestTruncatedReasonBucketMaxReasons:                     profile.LimitClassDigestTruncatedReasonBucketMaxReasons,
			LimitClassDigestTruncatedReasonBucketReasonOrder:                    profile.LimitClassDigestTruncatedReasonBucketReasonOrder,
			LimitClassDigestTruncatedReasonBucketMinSeverity:                    profile.LimitClassDigestTruncatedReasonBucketMinSeverity,
			LimitClassDigestTruncatedReasonBucketSeverities:                     profile.LimitClassDigestTruncatedReasonBucketSeverities,
			LimitClassDigestTruncatedReasonBucketSortMode:                       profile.LimitClassDigestTruncatedReasonBucketSortMode,
			LimitClassDigestTruncatedReasonBucketDominantReasonStrategy:         profile.LimitClassDigestTruncatedReasonBucketDominantReasonStrategy,
			LimitClassDigestTruncatedReasonBucketHiddenStrategyOrder:            profile.LimitClassDigestTruncatedReasonBucketHiddenStrategyOrder,
			LimitClassDigestTruncatedReasonBucketHiddenStrategyDominantMode:     profile.LimitClassDigestTruncatedReasonBucketHiddenStrategyDominantMode,
			LimitClassDigestTruncatedReasonBucketHiddenStrategyPriorityWeight:   profile.LimitClassDigestTruncatedReasonBucketHiddenStrategyPriorityWeight,
			LimitClassDigestTruncatedReasonBucketHiddenStrategyReasonWeight:     profile.LimitClassDigestTruncatedReasonBucketHiddenStrategyReasonWeight,
			LimitClassDigestTruncatedReasonBucketHiddenStrategyItemWeight:       profile.LimitClassDigestTruncatedReasonBucketHiddenStrategyItemWeight,
			LimitClassDigestTruncatedReasonBucketHiddenStrategyPriorityCap:      profile.LimitClassDigestTruncatedReasonBucketHiddenStrategyPriorityCap,
			LimitClassDigestTruncatedReasonBucketHiddenStrategyReasonCap:        profile.LimitClassDigestTruncatedReasonBucketHiddenStrategyReasonCap,
			LimitClassDigestTruncatedReasonBucketHiddenStrategyItemCap:          profile.LimitClassDigestTruncatedReasonBucketHiddenStrategyItemCap,
			LimitClassDigestTruncatedReasonBucketHiddenStrategyMinReasons:       profile.LimitClassDigestTruncatedReasonBucketHiddenStrategyMinReasons,
			LimitClassDigestTruncatedReasonBucketHiddenStrategyMinItems:         profile.LimitClassDigestTruncatedReasonBucketHiddenStrategyMinItems,
			LimitClassDigestTruncatedReasonBucketExactSeverityPolicyPresetChain: profile.LimitClassDigestTruncatedReasonBucketExactSeverityPolicyPresetChain,
			LimitClassDigestTruncatedReasonBucketExactSeverityPolicyPreset:      profile.LimitClassDigestTruncatedReasonBucketExactSeverityPolicyPreset,
			LimitClassDigestTruncatedReasonBucketExactSeverityPolicy:            profile.LimitClassDigestTruncatedReasonBucketExactSeverityPolicy,
			LimitClassDigestTruncatedReasonBucketExactSeverityPriorityCap:       profile.LimitClassDigestTruncatedReasonBucketExactSeverityPriorityCap,
			LimitClassDigestTruncatedReasonBucketExactSeverityReasonCap:         profile.LimitClassDigestTruncatedReasonBucketExactSeverityReasonCap,
			LimitClassDigestTruncatedReasonBucketExactSeverityItemCap:           profile.LimitClassDigestTruncatedReasonBucketExactSeverityItemCap,
			LimitClassDigestTruncatedReasonBucketExactSeverityPriorityWeight:    profile.LimitClassDigestTruncatedReasonBucketExactSeverityPriorityWeight,
			LimitClassDigestTruncatedReasonBucketExactSeverityReasonWeight:      profile.LimitClassDigestTruncatedReasonBucketExactSeverityReasonWeight,
			LimitClassDigestTruncatedReasonBucketExactSeverityItemWeight:        profile.LimitClassDigestTruncatedReasonBucketExactSeverityItemWeight,
			LimitClassDigestTruncatedReasonBucketExactSeverityDominantMode:      profile.LimitClassDigestTruncatedReasonBucketExactSeverityDominantMode,
			LimitClassDigestTruncatedReasonBucketExactSeverityMinReasons:        profile.LimitClassDigestTruncatedReasonBucketExactSeverityMinReasons,
			LimitClassDigestTruncatedReasonBucketExactSeverityMinItems:          profile.LimitClassDigestTruncatedReasonBucketExactSeverityMinItems,
			LimitClassDigestTruncatedReasonBucketMinSeverityPolicyPresetChain:   profile.LimitClassDigestTruncatedReasonBucketMinSeverityPolicyPresetChain,
			LimitClassDigestTruncatedReasonBucketMinSeverityPolicyPreset:        profile.LimitClassDigestTruncatedReasonBucketMinSeverityPolicyPreset,
			LimitClassDigestTruncatedReasonBucketMinSeverityPolicy:              profile.LimitClassDigestTruncatedReasonBucketMinSeverityPolicy,
			LimitClassDigestTruncatedReasonBucketMinSeverityPriorityCap:         profile.LimitClassDigestTruncatedReasonBucketMinSeverityPriorityCap,
			LimitClassDigestTruncatedReasonBucketMinSeverityReasonCap:           profile.LimitClassDigestTruncatedReasonBucketMinSeverityReasonCap,
			LimitClassDigestTruncatedReasonBucketMinSeverityItemCap:             profile.LimitClassDigestTruncatedReasonBucketMinSeverityItemCap,
			LimitClassDigestTruncatedReasonBucketMinSeverityPriorityWeight:      profile.LimitClassDigestTruncatedReasonBucketMinSeverityPriorityWeight,
			LimitClassDigestTruncatedReasonBucketMinSeverityReasonWeight:        profile.LimitClassDigestTruncatedReasonBucketMinSeverityReasonWeight,
			LimitClassDigestTruncatedReasonBucketMinSeverityItemWeight:          profile.LimitClassDigestTruncatedReasonBucketMinSeverityItemWeight,
			LimitClassDigestTruncatedReasonBucketMinSeverityDominantMode:        profile.LimitClassDigestTruncatedReasonBucketMinSeverityDominantMode,
			LimitClassDigestTruncatedReasonBucketMinSeverityMinReasons:          profile.LimitClassDigestTruncatedReasonBucketMinSeverityMinReasons,
			LimitClassDigestTruncatedReasonBucketMinSeverityMinItems:            profile.LimitClassDigestTruncatedReasonBucketMinSeverityMinItems,
			LimitClassDigestTruncatedReasonBucketMaxReasonsPolicyPresetChain:    profile.LimitClassDigestTruncatedReasonBucketMaxReasonsPolicyPresetChain,
			LimitClassDigestTruncatedReasonBucketMaxReasonsPolicyPreset:         profile.LimitClassDigestTruncatedReasonBucketMaxReasonsPolicyPreset,
			LimitClassDigestTruncatedReasonBucketMaxReasonsPolicy:               profile.LimitClassDigestTruncatedReasonBucketMaxReasonsPolicy,
			LimitClassDigestTruncatedReasonBucketMaxReasonsPriorityCap:          profile.LimitClassDigestTruncatedReasonBucketMaxReasonsPriorityCap,
			LimitClassDigestTruncatedReasonBucketMaxReasonsReasonCap:            profile.LimitClassDigestTruncatedReasonBucketMaxReasonsReasonCap,
			LimitClassDigestTruncatedReasonBucketMaxReasonsItemCap:              profile.LimitClassDigestTruncatedReasonBucketMaxReasonsItemCap,
			LimitClassDigestTruncatedReasonBucketMaxReasonsPriorityWeight:       profile.LimitClassDigestTruncatedReasonBucketMaxReasonsPriorityWeight,
			LimitClassDigestTruncatedReasonBucketMaxReasonsReasonWeight:         profile.LimitClassDigestTruncatedReasonBucketMaxReasonsReasonWeight,
			LimitClassDigestTruncatedReasonBucketMaxReasonsItemWeight:           profile.LimitClassDigestTruncatedReasonBucketMaxReasonsItemWeight,
			LimitClassDigestTruncatedReasonBucketMaxReasonsDominantMode:         profile.LimitClassDigestTruncatedReasonBucketMaxReasonsDominantMode,
			LimitClassDigestTruncatedReasonBucketMaxReasonsMinReasons:           profile.LimitClassDigestTruncatedReasonBucketMaxReasonsMinReasons,
			LimitClassDigestTruncatedReasonBucketMaxReasonsMinItems:             profile.LimitClassDigestTruncatedReasonBucketMaxReasonsMinItems,
			LimitClassDigestMaxSummaryBucketClasses:                             profile.LimitClassDigestMaxSummaryBucketClasses,
			LimitAlertTypes:                                                     profile.LimitAlertTypes,
			LimitAlertKeyTypes:                                                  profile.LimitAlertKeyTypes,
			LimitAlertBucketClasses:                                             profile.LimitAlertBucketClasses,
			LimitAlertBucketIDRegex:                                             profile.LimitAlertBucketIDRegex,
			LimitAlertCooldown:                                                  profile.LimitAlertCooldown,
			LimitClassSnoozeExpiryCooldown:                                      profile.LimitClassSnoozeExpiryCooldown,
			LimitClassSnoozeExpiryWithin:                                        profile.LimitClassSnoozeExpiryWithin,
			LimitClassSnoozeExpiryStages:                                        profile.LimitClassSnoozeExpiryStages,
			LimitClassSnoozeEventTypes:                                          profile.LimitClassSnoozeEventTypes,
		}, cfg.Security.LimitAlertBucketClasses, cfg.Security.LimitClassDigestHiddenStrategyPolicyPresets); err != nil {
			return err
		}
	}
	for name, bundle := range cfg.Security.LimitClassDigestExplainBundles {
		bundleName := strings.TrimSpace(name)
		if bundleName == "" {
			return errors.NewValidationError("security.limitClassDigestExplainBundles", "limit class digest explain bundles require a non-empty name")
		}
		if len(bundle.Fields) == 0 {
			return errors.NewValidationError("security.limitClassDigestExplainBundles."+bundleName+".fields", "limit class digest explain bundles require at least one field")
		}
		for _, field := range bundle.Fields {
			if strings.TrimSpace(field) == "" {
				return errors.NewValidationError("security.limitClassDigestExplainBundles."+bundleName+".fields", "limit class digest explain bundle fields must not be empty")
			}
		}
	}
	for name, bundle := range cfg.Security.LimitClassDigestAssertionExplainBundles {
		bundleName := strings.TrimSpace(name)
		if bundleName == "" {
			return errors.NewValidationError("security.limitClassDigestAssertionExplainBundles", "limit class digest assertion explain bundles require a non-empty name")
		}
		if len(bundle.Kinds) == 0 {
			return errors.NewValidationError("security.limitClassDigestAssertionExplainBundles."+bundleName+".kinds", "limit class digest assertion explain bundles require at least one kind")
		}
		for _, kind := range bundle.Kinds {
			resolvedKind := strings.ToLower(strings.TrimSpace(kind))
			if resolvedKind == "" {
				return errors.NewValidationError("security.limitClassDigestAssertionExplainBundles."+bundleName+".kinds", "limit class digest assertion explain bundle kinds must not be empty")
			}
			if resolvedKind != "rules" && resolvedKind != "groups" {
				return errors.NewValidationError("security.limitClassDigestAssertionExplainBundles."+bundleName+".kinds", "limit class digest assertion explain bundle kinds must be rules or groups")
			}
		}
	}
	for name, bundle := range cfg.Security.LimitClassDigestAssertionGroupPresetExplainBundles {
		bundleName := strings.TrimSpace(name)
		if bundleName == "" {
			return errors.NewValidationError("security.limitClassDigestAssertionGroupPresetExplainBundles", "limit class digest assertion group preset explain bundles require a non-empty name")
		}
		if len(bundle.Presets) == 0 {
			return errors.NewValidationError("security.limitClassDigestAssertionGroupPresetExplainBundles."+bundleName+".presets", "limit class digest assertion group preset explain bundles require at least one preset")
		}
		for _, presetName := range bundle.Presets {
			resolvedName := strings.TrimSpace(presetName)
			if resolvedName == "" {
				return errors.NewValidationError("security.limitClassDigestAssertionGroupPresetExplainBundles."+bundleName+".presets", "limit class digest assertion group preset explain bundle presets must not be empty")
			}
			if _, ok := cfg.Security.LimitClassDigestAssertionGroupPresets[resolvedName]; !ok {
				return errors.NewValidationError("security.limitClassDigestAssertionGroupPresetExplainBundles."+bundleName+".presets", "limit class digest assertion group preset explain bundle presets must reference defined security.limitClassDigestAssertionGroupPresets entries")
			}
		}
	}
	for name, preset := range cfg.Security.LimitClassDigestAssertionGroupPresets {
		presetName := strings.TrimSpace(name)
		if presetName == "" {
			return errors.NewValidationError("security.limitClassDigestAssertionGroupPresets", "limit class digest assertion group presets require a non-empty name")
		}
		if err := validateLimitClassDigestAssertionGroupPreset("security.limitClassDigestAssertionGroupPresets."+presetName, preset, cfg.Security.LimitClassDigestAssertionGroupPresets); err != nil {
			return err
		}
	}
	for name, profile := range cfg.Security.LimitClassDigestAssertionExplainDiffProfiles {
		profileName := strings.TrimSpace(name)
		if profileName == "" {
			return errors.NewValidationError("security.limitClassDigestAssertionExplainDiffProfiles", "limit class digest assertion explain diff profiles require a non-empty name")
		}
		for _, bundleName := range profile.Bundles {
			resolvedName := strings.TrimSpace(bundleName)
			if resolvedName == "" {
				return errors.NewValidationError("security.limitClassDigestAssertionExplainDiffProfiles."+profileName+".bundles", "limit class digest assertion explain diff profile bundles must not contain empty values")
			}
			if _, ok := cfg.Security.LimitClassDigestAssertionExplainBundles[resolvedName]; !ok {
				return errors.NewValidationError("security.limitClassDigestAssertionExplainDiffProfiles."+profileName+".bundles", "limit class digest assertion explain diff profile bundles must reference defined security.limitClassDigestAssertionExplainBundles entries")
			}
		}
		for _, kind := range profile.Kinds {
			resolvedKind := strings.ToLower(strings.TrimSpace(kind))
			if resolvedKind == "" {
				return errors.NewValidationError("security.limitClassDigestAssertionExplainDiffProfiles."+profileName+".kinds", "limit class digest assertion explain diff profile kinds must not contain empty values")
			}
			if resolvedKind != "rules" && resolvedKind != "groups" {
				return errors.NewValidationError("security.limitClassDigestAssertionExplainDiffProfiles."+profileName+".kinds", "limit class digest assertion explain diff profile kinds must be rules or groups")
			}
		}
		for _, kind := range profile.AllowedChangedKinds {
			resolvedKind := strings.ToLower(strings.TrimSpace(kind))
			if resolvedKind == "" {
				return errors.NewValidationError("security.limitClassDigestAssertionExplainDiffProfiles."+profileName+".allowedChangedKinds", "limit class digest assertion explain diff profile allowedChangedKinds must not contain empty values")
			}
			if resolvedKind != "rules" && resolvedKind != "groups" {
				return errors.NewValidationError("security.limitClassDigestAssertionExplainDiffProfiles."+profileName+".allowedChangedKinds", "limit class digest assertion explain diff profile allowedChangedKinds must be rules or groups")
			}
		}
		for field := range profile.ExpectedFromValues {
			resolvedField := strings.ToLower(strings.TrimSpace(field))
			if resolvedField == "" {
				return errors.NewValidationError("security.limitClassDigestAssertionExplainDiffProfiles."+profileName+".expectedFromValues", "limit class digest assertion explain diff profile expectedFromValues must not contain empty kind names")
			}
			if resolvedField != "rules" && resolvedField != "groups" {
				return errors.NewValidationError("security.limitClassDigestAssertionExplainDiffProfiles."+profileName+".expectedFromValues", "limit class digest assertion explain diff profile expectedFromValues must use rules or groups as keys")
			}
		}
		for field := range profile.ExpectedToValues {
			resolvedField := strings.ToLower(strings.TrimSpace(field))
			if resolvedField == "" {
				return errors.NewValidationError("security.limitClassDigestAssertionExplainDiffProfiles."+profileName+".expectedToValues", "limit class digest assertion explain diff profile expectedToValues must not contain empty kind names")
			}
			if resolvedField != "rules" && resolvedField != "groups" {
				return errors.NewValidationError("security.limitClassDigestAssertionExplainDiffProfiles."+profileName+".expectedToValues", "limit class digest assertion explain diff profile expectedToValues must use rules or groups as keys")
			}
		}
		for field := range profile.AssertFromRules {
			resolvedField := strings.ToLower(strings.TrimSpace(field))
			if resolvedField == "" {
				return errors.NewValidationError("security.limitClassDigestAssertionExplainDiffProfiles."+profileName+".assertFromRules", "limit class digest assertion explain diff profile assertFromRules must not contain empty kind names")
			}
			if resolvedField != "rules" && resolvedField != "groups" {
				return errors.NewValidationError("security.limitClassDigestAssertionExplainDiffProfiles."+profileName+".assertFromRules", "limit class digest assertion explain diff profile assertFromRules must use rules or groups as keys")
			}
		}
		for field := range profile.AssertToRules {
			resolvedField := strings.ToLower(strings.TrimSpace(field))
			if resolvedField == "" {
				return errors.NewValidationError("security.limitClassDigestAssertionExplainDiffProfiles."+profileName+".assertToRules", "limit class digest assertion explain diff profile assertToRules must not contain empty kind names")
			}
			if resolvedField != "rules" && resolvedField != "groups" {
				return errors.NewValidationError("security.limitClassDigestAssertionExplainDiffProfiles."+profileName+".assertToRules", "limit class digest assertion explain diff profile assertToRules must use rules or groups as keys")
			}
		}
		for field := range profile.AssertFromGroups {
			resolvedField := strings.ToLower(strings.TrimSpace(field))
			if resolvedField == "" {
				return errors.NewValidationError("security.limitClassDigestAssertionExplainDiffProfiles."+profileName+".assertFromGroups", "limit class digest assertion explain diff profile assertFromGroups must not contain empty kind names")
			}
			if resolvedField != "rules" && resolvedField != "groups" {
				return errors.NewValidationError("security.limitClassDigestAssertionExplainDiffProfiles."+profileName+".assertFromGroups", "limit class digest assertion explain diff profile assertFromGroups must use rules or groups as keys")
			}
		}
		for field := range profile.AssertToGroups {
			resolvedField := strings.ToLower(strings.TrimSpace(field))
			if resolvedField == "" {
				return errors.NewValidationError("security.limitClassDigestAssertionExplainDiffProfiles."+profileName+".assertToGroups", "limit class digest assertion explain diff profile assertToGroups must not contain empty kind names")
			}
			if resolvedField != "rules" && resolvedField != "groups" {
				return errors.NewValidationError("security.limitClassDigestAssertionExplainDiffProfiles."+profileName+".assertToGroups", "limit class digest assertion explain diff profile assertToGroups must use rules or groups as keys")
			}
		}
		for field := range profile.AssertFromGroupPresets {
			resolvedField := strings.ToLower(strings.TrimSpace(field))
			if resolvedField == "" {
				return errors.NewValidationError("security.limitClassDigestAssertionExplainDiffProfiles."+profileName+".assertFromGroupPresets", "limit class digest assertion explain diff profile assertFromGroupPresets must not contain empty kind names")
			}
			if resolvedField != "rules" && resolvedField != "groups" {
				return errors.NewValidationError("security.limitClassDigestAssertionExplainDiffProfiles."+profileName+".assertFromGroupPresets", "limit class digest assertion explain diff profile assertFromGroupPresets must use rules or groups as keys")
			}
		}
		for field := range profile.AssertToGroupPresets {
			resolvedField := strings.ToLower(strings.TrimSpace(field))
			if resolvedField == "" {
				return errors.NewValidationError("security.limitClassDigestAssertionExplainDiffProfiles."+profileName+".assertToGroupPresets", "limit class digest assertion explain diff profile assertToGroupPresets must not contain empty kind names")
			}
			if resolvedField != "rules" && resolvedField != "groups" {
				return errors.NewValidationError("security.limitClassDigestAssertionExplainDiffProfiles."+profileName+".assertToGroupPresets", "limit class digest assertion explain diff profile assertToGroupPresets must use rules or groups as keys")
			}
		}
		if err := validateLimitClassDigestAssertionGroupPresetRefs("security.limitClassDigestAssertionExplainDiffProfiles."+profileName+".assertFromGroupPresets", profile.AssertFromGroupPresets, cfg.Security.LimitClassDigestAssertionGroupPresets); err != nil {
			return err
		}
		if err := validateLimitClassDigestAssertionGroupPresetRefs("security.limitClassDigestAssertionExplainDiffProfiles."+profileName+".assertToGroupPresets", profile.AssertToGroupPresets, cfg.Security.LimitClassDigestAssertionGroupPresets); err != nil {
			return err
		}
		if err := validateLimitClassDigestExplainAssertionRules("security.limitClassDigestAssertionExplainDiffProfiles."+profileName+".assertFromRules", profile.AssertFromRules); err != nil {
			return err
		}
		if err := validateLimitClassDigestExplainAssertionRules("security.limitClassDigestAssertionExplainDiffProfiles."+profileName+".assertToRules", profile.AssertToRules); err != nil {
			return err
		}
		if err := validateLimitClassDigestExplainAssertionGroups("security.limitClassDigestAssertionExplainDiffProfiles."+profileName+".assertFromGroups", profile.AssertFromGroups); err != nil {
			return err
		}
		if err := validateLimitClassDigestExplainAssertionGroups("security.limitClassDigestAssertionExplainDiffProfiles."+profileName+".assertToGroups", profile.AssertToGroups); err != nil {
			return err
		}
	}
	for name, profile := range cfg.Security.LimitClassDigestExplainDiffProfiles {
		profileName := strings.TrimSpace(name)
		if profileName == "" {
			return errors.NewValidationError("security.limitClassDigestExplainDiffProfiles", "limit class digest explain diff profiles require a non-empty name")
		}
		if strings.TrimSpace(profile.FromRole) == "" != (strings.TrimSpace(profile.ToRole) == "") {
			return errors.NewValidationError("security.limitClassDigestExplainDiffProfiles."+profileName, "limit class digest explain diff profiles must define both fromRole and toRole together")
		}
		for _, bundleName := range profile.Bundles {
			resolvedName := strings.TrimSpace(bundleName)
			if resolvedName == "" {
				return errors.NewValidationError("security.limitClassDigestExplainDiffProfiles."+profileName+".bundles", "limit class digest explain diff profile bundles must not contain empty values")
			}
			if _, ok := cfg.Security.LimitClassDigestExplainBundles[resolvedName]; !ok {
				return errors.NewValidationError("security.limitClassDigestExplainDiffProfiles."+profileName+".bundles", "limit class digest explain diff profile bundles must reference defined security.limitClassDigestExplainBundles entries")
			}
		}
		for _, field := range profile.Fields {
			if strings.TrimSpace(field) == "" {
				return errors.NewValidationError("security.limitClassDigestExplainDiffProfiles."+profileName+".fields", "limit class digest explain diff profile fields must not contain empty values")
			}
		}
		for _, field := range profile.AllowedChangedFields {
			if strings.TrimSpace(field) == "" {
				return errors.NewValidationError("security.limitClassDigestExplainDiffProfiles."+profileName+".allowedChangedFields", "limit class digest explain diff profile allowedChangedFields must not contain empty values")
			}
		}
		for field := range profile.ExpectedFromValues {
			if strings.TrimSpace(field) == "" {
				return errors.NewValidationError("security.limitClassDigestExplainDiffProfiles."+profileName+".expectedFromValues", "limit class digest explain diff profile expectedFromValues must not contain empty field names")
			}
		}
		for field := range profile.ExpectedToValues {
			if strings.TrimSpace(field) == "" {
				return errors.NewValidationError("security.limitClassDigestExplainDiffProfiles."+profileName+".expectedToValues", "limit class digest explain diff profile expectedToValues must not contain empty field names")
			}
		}
		if err := validateLimitClassDigestAssertionPresetRefs("security.limitClassDigestExplainDiffProfiles."+profileName+".assertFromPresets", profile.AssertFromPresets, cfg.Security.LimitClassDigestAssertionPresets); err != nil {
			return err
		}
		if err := validateLimitClassDigestAssertionPresetRefs("security.limitClassDigestExplainDiffProfiles."+profileName+".assertToPresets", profile.AssertToPresets, cfg.Security.LimitClassDigestAssertionPresets); err != nil {
			return err
		}
		if err := validateLimitClassDigestExplainAssertionRules("security.limitClassDigestExplainDiffProfiles."+profileName+".assertFromRules", profile.AssertFromRules); err != nil {
			return err
		}
		if err := validateLimitClassDigestExplainAssertionRules("security.limitClassDigestExplainDiffProfiles."+profileName+".assertToRules", profile.AssertToRules); err != nil {
			return err
		}
		if err := validateLimitClassDigestExplainAssertionGroups("security.limitClassDigestExplainDiffProfiles."+profileName+".assertFromGroups", profile.AssertFromGroups); err != nil {
			return err
		}
		if err := validateLimitClassDigestExplainAssertionGroups("security.limitClassDigestExplainDiffProfiles."+profileName+".assertToGroups", profile.AssertToGroups); err != nil {
			return err
		}
	}
	for name, preset := range cfg.Security.LimitClassDigestAssertionPresets {
		presetName := strings.TrimSpace(name)
		if presetName == "" {
			return errors.NewValidationError("security.limitClassDigestAssertionPresets", "limit class digest assertion presets require a non-empty name")
		}
		if err := validateLimitClassDigestAssertionPreset("security.limitClassDigestAssertionPresets."+presetName, preset, cfg.Security.LimitClassDigestAssertionPresets); err != nil {
			return err
		}
	}
	for i, webhook := range cfg.Security.NotificationWebhooks {
		if strings.TrimSpace(webhook.URL) == "" {
			return errors.NewValidationError(fmt.Sprintf("security.notificationWebhooks[%d].url", i), "notification webhook url is required")
		}
		parsed, err := url.Parse(strings.TrimSpace(webhook.URL))
		if err != nil || parsed.Scheme == "" || parsed.Host == "" {
			return errors.NewValidationError(fmt.Sprintf("security.notificationWebhooks[%d].url", i), "notification webhook url must be a valid absolute http or https URL")
		}
		scheme := strings.ToLower(strings.TrimSpace(parsed.Scheme))
		if scheme != "http" && scheme != "https" {
			return errors.NewValidationError(fmt.Sprintf("security.notificationWebhooks[%d].url", i), "notification webhook url must use http or https")
		}
		switch strings.ToLower(strings.TrimSpace(webhook.Format)) {
		case "", "generic", "slack", "teams":
		default:
			return errors.NewValidationError(fmt.Sprintf("security.notificationWebhooks[%d].format", i), "notification webhook format must be generic, slack, or teams")
		}
		if strings.TrimSpace(webhook.Timeout) != "" {
			if _, err := time.ParseDuration(strings.TrimSpace(webhook.Timeout)); err != nil {
				return errors.NewValidationError(fmt.Sprintf("security.notificationWebhooks[%d].timeout", i), "notification webhook timeout must use a valid duration format")
			}
		}
		if webhook.RetryCount < 0 {
			return errors.NewValidationError(fmt.Sprintf("security.notificationWebhooks[%d].retryCount", i), "notification webhook retryCount must be zero or greater")
		}
		if webhook.MinSLABreachCount < 0 {
			return errors.NewValidationError(fmt.Sprintf("security.notificationWebhooks[%d].minSLABreachCount", i), "notification webhook minSLABreachCount must be zero or greater")
		}
		if webhook.MinConsecutiveSLABreaches < 0 {
			return errors.NewValidationError(fmt.Sprintf("security.notificationWebhooks[%d].minConsecutiveSLABreaches", i), "notification webhook minConsecutiveSLABreaches must be zero or greater")
		}
		for _, environment := range webhook.Environments {
			if strings.TrimSpace(environment) == "" {
				return errors.NewValidationError(fmt.Sprintf("security.notificationWebhooks[%d].environments", i), "notification webhook environments must not contain empty values")
			}
		}
		if strings.TrimSpace(webhook.MinSLABreachDuration) != "" {
			if _, err := time.ParseDuration(strings.TrimSpace(webhook.MinSLABreachDuration)); err != nil {
				return errors.NewValidationError(fmt.Sprintf("security.notificationWebhooks[%d].minSLABreachDuration", i), "notification webhook minSLABreachDuration must use a valid duration format")
			}
		}
		switch strings.ToLower(strings.TrimSpace(webhook.MinSLABreachTier)) {
		case "", "warning", "elevated", "critical":
		default:
			return errors.NewValidationError(fmt.Sprintf("security.notificationWebhooks[%d].minSLABreachTier", i), "notification webhook minSLABreachTier must be warning, elevated, or critical")
		}
		if strings.TrimSpace(webhook.SLABreachCooldown) != "" {
			if _, err := time.ParseDuration(strings.TrimSpace(webhook.SLABreachCooldown)); err != nil {
				return errors.NewValidationError(fmt.Sprintf("security.notificationWebhooks[%d].slaBreachCooldown", i), "notification webhook slaBreachCooldown must use a valid duration format")
			}
		}
		if strings.TrimSpace(webhook.LimitAlertProfile) != "" {
			if _, ok := cfg.Security.LimitAlertProfiles[strings.TrimSpace(webhook.LimitAlertProfile)]; !ok {
				return errors.NewValidationError(fmt.Sprintf("security.notificationWebhooks[%d].limitAlertProfile", i), "notification webhook limitAlertProfile must reference a defined security.limitAlertProfiles entry")
			}
		}
		for _, profileName := range webhook.LimitClassDigestProfileChain {
			resolvedName := strings.TrimSpace(profileName)
			if resolvedName == "" {
				return errors.NewValidationError(fmt.Sprintf("security.notificationWebhooks[%d].limitClassDigestProfileChain", i), "notification webhook limitClassDigestProfileChain must not contain empty profile names")
			}
			if _, ok := cfg.Security.LimitClassDigestProfiles[resolvedName]; !ok {
				return errors.NewValidationError(fmt.Sprintf("security.notificationWebhooks[%d].limitClassDigestProfileChain", i), "notification webhook limitClassDigestProfileChain must reference defined security.limitClassDigestProfiles entries")
			}
		}
		if strings.TrimSpace(webhook.LimitClassDigestProfile) != "" {
			if _, ok := cfg.Security.LimitClassDigestProfiles[strings.TrimSpace(webhook.LimitClassDigestProfile)]; !ok {
				return errors.NewValidationError(fmt.Sprintf("security.notificationWebhooks[%d].limitClassDigestProfile", i), "notification webhook limitClassDigestProfile must reference a defined security.limitClassDigestProfiles entry")
			}
		}
		if err := validateNotificationWebhookLimitAlertFilters(fmt.Sprintf("security.notificationWebhooks[%d]", i), webhook, cfg.Security.LimitAlertBucketClasses, cfg.Security.LimitClassDigestHiddenStrategyPolicyPresets); err != nil {
			return err
		}
		if strings.TrimSpace(webhook.RetryBackoff) != "" {
			if _, err := time.ParseDuration(strings.TrimSpace(webhook.RetryBackoff)); err != nil {
				return errors.NewValidationError(fmt.Sprintf("security.notificationWebhooks[%d].retryBackoff", i), "notification webhook retryBackoff must use a valid duration format")
			}
		}
		if strings.TrimSpace(webhook.SignatureHeader) != "" && strings.TrimSpace(webhook.SigningSecret) == "" {
			return errors.NewValidationError(fmt.Sprintf("security.notificationWebhooks[%d].signingSecret", i), "signingSecret is required when signatureHeader is configured")
		}
		if strings.TrimSpace(webhook.TimestampHeader) != "" && strings.TrimSpace(webhook.SigningSecret) == "" {
			return errors.NewValidationError(fmt.Sprintf("security.notificationWebhooks[%d].signingSecret", i), "signingSecret is required when timestampHeader is configured")
		}
		for _, event := range webhook.Events {
			if strings.TrimSpace(event) == "" {
				return errors.NewValidationError(fmt.Sprintf("security.notificationWebhooks[%d].events", i), "notification webhook events must not be empty")
			}
		}
	}

	for _, serviceConfig := range cfg.Services {
		for _, service := range serviceConfig.Services {
			for _, route := range service.Routes {
				if route.LimitAlertPolicy == nil {
					continue
				}
				for _, bucketPolicy := range route.LimitAlertPolicy.BucketPolicies {
					if bucketClass := strings.TrimSpace(bucketPolicy.BucketClass); bucketClass != "" {
						if _, ok := cfg.Security.LimitAlertBucketClasses[bucketClass]; !ok {
							return errors.NewValidationError("services.routes.limitAlertPolicy.bucketPolicies.bucketClass", "route limit alert bucketClass must reference a defined security.limitAlertBucketClasses entry")
						}
					}
					if presetName := strings.TrimSpace(bucketPolicy.Preset); presetName != "" {
						if _, ok := cfg.Security.LimiterClassPresets[presetName]; !ok {
							return errors.NewValidationError("services.routes.limitAlertPolicy.bucketPolicies.preset", "route limit alert preset must reference a defined security.limiterClassPresets entry")
						}
					}
				}
			}
		}
	}

	return nil
}

