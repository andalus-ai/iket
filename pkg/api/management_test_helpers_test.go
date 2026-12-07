package api

import (
	"context"
	"testing"
	"time"

	"github.com/bhangun/iket/pkg/config"
	"github.com/bhangun/iket/pkg/core/provider"
	gatewayruntime "github.com/bhangun/iket/pkg/core/runtime"
	"github.com/bhangun/iket/pkg/logging"
	"github.com/bhangun/iket/pkg/plugin"
)

type managementTestConfigProvider struct {
	snapshot *provider.ConfigSnapshot
}

func (p *managementTestConfigProvider) Name() string { return "management-test" }
func (p *managementTestConfigProvider) Role() provider.ProviderRole { return provider.RoleBootstrap }
func (p *managementTestConfigProvider) Load(context.Context) (*provider.ConfigSnapshot, error) {
	return p.snapshot, nil
}
func (p *managementTestConfigProvider) Watch(context.Context, func(*provider.ConfigSnapshot) error) error {
	return nil
}
func (p *managementTestConfigProvider) Close() error { return nil }

// newRuntimeManagementTestGateway builds the phase-based runtime used by the
// management API. The fixture avoids coupling API tests to the retired
// core/gateway constructor.
func newRuntimeManagementTestGateway(t *testing.T, cfg *config.Config) *gatewayruntime.Gateway {
	t.Helper()
	if cfg == nil {
		t.Fatal("management test config is required")
	}

	logger := logging.NewLogger(false)
	services := cfg.Services
	if len(services) == 0 {
		// ConfigSnapshot requires at least one service group; an empty group is
		// valid for management tests that exercise gateway-wide configuration.
		services = []config.ServiceConfig{{Services: []config.Service{}}}
	}
	snapshot := &provider.ConfigSnapshot{
		Version:   "management-test",
		Timestamp: time.Now().Unix(),
		Source:    "management-test",
		Role:      provider.RoleBootstrap,
		Services:  services,
		Plugins:   cfg.Plugins,
		Security:  cfg.Security,
		Server:    cfg.Server,
	}

	manager := provider.NewConfigManager(logger, nil)
	if err := manager.RegisterProvider(&managementTestConfigProvider{snapshot: snapshot}); err != nil {
		t.Fatalf("register management test config provider: %v", err)
	}

	gateway, err := gatewayruntime.NewGateway(gatewayruntime.Dependencies{
		ConfigManager: manager,
		Logger:        logger,
		Registry:      plugin.NewRegistry(logger),
	}, "test")
	if err != nil {
		t.Fatalf("create runtime management test gateway: %v", err)
	}
	return gateway
}
