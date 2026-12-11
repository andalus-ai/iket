# Management API runtime contract

The management API is attached to the phase-based runtime in
`pkg/core/runtime`. It is not coupled to the legacy `pkg/core/gateway`
implementation. Management handlers read the active configuration through
`runtime.Gateway.GetConfig()` and perform runtime changes through the
phase-based gateway API.

## Unavailable configuration

A gateway can exist before a configuration manager is attached, or a
management handler can be constructed without a running gateway in a test or
embedded environment. `GetConfig()` therefore returns nil when the receiver
or its configuration manager is unavailable. Management handlers must map
that state to a stable managed error instead of panicking.

## Plugin registration contract

The runtime plugin registry accepts `engine.PhasePlugin`, not only the legacy
base plugin interface. Production plugins must implement phase, priority,
execution, failure-mode, initialization, and timeout behavior. Management
tests that use narrow doubles should adapt those doubles in test-only code;
do not weaken the production registry interface to accommodate fixtures.

A diagnostics-only test double can additionally expose `Diagnostics()`.
The test adapter forwards that optional capability while providing inert
phase behavior, keeping test-only behavior out of production packages.

The API-key plugin currently implements the legacy HTTP middleware contract
(`plugin.MiddlewarePlugin`), while the runtime registry requires
`engine.PhasePlugin`. Management tests that need both capabilities register a
test-only phase adapter which embeds the real API-key plugin and delegates its
`Middleware` method. Its phase execution method is intentionally inert in
these tests; it must not be registered in the production proxy pipeline as a
replacement for a real phase-aware authentication plugin. Tests should obtain
the middleware capability through the narrow `plugin.MiddlewarePlugin`
interface rather than asserting the registry value's concrete type.

Test constructors should apply `ManagementAPIOption` values to the
`ManagementAPI` after calling the current three-argument
`NewManagementAPI(gateway, logger, registry)` constructor. Do not restore a
variadic constructor solely to accommodate old fixtures.

## Proposal shadow verification

Promoted high-impact proposal verification is fail-closed when a proposal
contains shadow-evaluation policy but the phase-based runtime has no supported
shadow-route telemetry bridge. In that state, a missing evaluation is not
treated as healthy, does not increment the healthy-verification streak, and
cannot set the proposal's shadow-ready state.

This is intentional: synthetic test-only success hooks from the legacy gateway
must not be used to claim that the current runtime has measured healthy shadow
traffic. A future runtime telemetry bridge should publish bounded
`telemetry.KindShadow` and `telemetry.KindBackend` events (without raw
credentials or user identifiers), define freshness and route identity rules,
and add end-to-end tests before shadow verification can become healthy.

## Test commands

Run the focused management tests first, then the complete repository suite:

```sh
go test ./pkg/api
go test ./pkg/core/runtime ./pkg/core/telemetry ./pkg/plugin
go test ./...
go test -race ./pkg/api ./pkg/core/runtime ./pkg/core/telemetry ./pkg/plugin
```
