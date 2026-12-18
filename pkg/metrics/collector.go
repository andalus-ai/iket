package metrics

import (
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/bhangun/iket/pkg/core/admission"
	"github.com/bhangun/iket/pkg/core/engine"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// Collector handles metrics collection for the gateway
type Collector struct {
	registry *prometheus.Registry

	admissionMu sync.Mutex
	lastAdmissionAccepted uint64
	lastAdmissionCapacityRejected uint64
	lastAdmissionDrainRejected uint64
	admissionLimit prometheus.Gauge
	admissionInFlight prometheus.Gauge
	admissionAvailable prometheus.Gauge
	admissionDraining prometheus.Gauge
	admissionStatus *prometheus.GaugeVec
	admissionAccepted prometheus.Counter
	admissionCapacityRejected prometheus.Counter
	admissionDrainRejected prometheus.Counter

	// HTTP metrics
	httpRequestsTotal    *prometheus.CounterVec
	httpRequestDuration  *prometheus.HistogramVec
	httpRequestsInFlight *prometheus.GaugeVec

	// Engine metrics
	phaseDuration  *prometheus.HistogramVec
	pluginDuration *prometheus.HistogramVec

	// Gateway metrics
	activeConnections prometheus.Gauge
	configReloads     prometheus.Counter
	// Authentication dependency metrics; labels are bounded outcome classes only.
	introspectionTotal    *prometheus.CounterVec
	introspectionDuration *prometheus.HistogramVec
	bffStepTotal *prometheus.CounterVec
	bffStepDuration *prometheus.HistogramVec
}

// NewCollector creates a new metrics collector
func NewCollector() *Collector {
	registry := prometheus.NewRegistry()

	collector := &Collector{
		registry: registry,
		admissionLimit: prometheus.NewGauge(prometheus.GaugeOpts{Name: "gateway_admission_limit", Help: "Configured process-local proxy admission limit"}),
		admissionInFlight: prometheus.NewGauge(prometheus.GaugeOpts{Name: "gateway_admission_in_flight", Help: "Current process-local proxy requests holding admission leases"}),
		admissionAvailable: prometheus.NewGauge(prometheus.GaugeOpts{Name: "gateway_admission_available", Help: "Currently available process-local proxy admission slots"}),
		admissionDraining: prometheus.NewGauge(prometheus.GaugeOpts{Name: "gateway_admission_draining", Help: "Whether the process-local proxy admission gate is draining (1=true)"}),
		admissionStatus: prometheus.NewGaugeVec(prometheus.GaugeOpts{Name: "gateway_admission_status", Help: "One-hot process-local proxy admission status"}, []string{"status"}),
		admissionAccepted: prometheus.NewCounter(prometheus.CounterOpts{Name: "gateway_admission_accepted_total", Help: "Cumulative proxy requests admitted by the process-local gate"}),
		admissionCapacityRejected: prometheus.NewCounter(prometheus.CounterOpts{Name: "gateway_admission_rejected_capacity_total", Help: "Cumulative proxy requests rejected because the process-local gate was at capacity"}),
		admissionDrainRejected: prometheus.NewCounter(prometheus.CounterOpts{Name: "gateway_admission_rejected_draining_total", Help: "Cumulative proxy requests rejected because the process-local gate was draining"}),
		httpRequestsTotal: prometheus.NewCounterVec(
			prometheus.CounterOpts{
				Name: "gateway_http_requests_total",
				Help: "Total number of HTTP requests",
			},
			[]string{"method", "path", "status"},
		),
		httpRequestDuration: prometheus.NewHistogramVec(
			prometheus.HistogramOpts{
				Name:    "gateway_http_request_duration_seconds",
				Help:    "HTTP request duration in seconds",
				Buckets: prometheus.DefBuckets,
			},
			[]string{"method", "path"},
		),
		httpRequestsInFlight: prometheus.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "gateway_http_requests_in_flight",
				Help: "Current number of HTTP requests being processed",
			},
			[]string{"method", "path"},
		),
		activeConnections: prometheus.NewGauge(
			prometheus.GaugeOpts{
				Name: "gateway_active_connections",
				Help: "Current number of active connections",
			},
		),
		introspectionTotal: prometheus.NewCounterVec(prometheus.CounterOpts{Name: "gateway_numou_introspection_total", Help: "Numou token introspection outcomes"}, []string{"outcome"}),
		introspectionDuration: prometheus.NewHistogramVec(prometheus.HistogramOpts{Name: "gateway_numou_introspection_duration_seconds", Help: "Numou token introspection request duration", Buckets: prometheus.DefBuckets}, []string{"outcome"}),
		bffStepTotal: prometheus.NewCounterVec(prometheus.CounterOpts{Name: "gateway_bff_step_requests_total", Help: "BFF step execution outcomes"}, []string{"route", "step", "status", "required", "outcome"}),
		bffStepDuration: prometheus.NewHistogramVec(prometheus.HistogramOpts{Name: "gateway_bff_step_duration_seconds", Help: "BFF step execution duration", Buckets: prometheus.DefBuckets}, []string{"route", "step", "outcome"}),
		configReloads: prometheus.NewCounter(
			prometheus.CounterOpts{
				Name: "gateway_config_reloads_total",
				Help: "Total number of configuration reloads",
			},
		),
		phaseDuration: prometheus.NewHistogramVec(
			prometheus.HistogramOpts{
				Name:    "gateway_phase_duration_seconds",
				Help:    "Execution duration of each phase in seconds",
				Buckets: prometheus.DefBuckets,
			},
			[]string{"phase", "success"},
		),
		pluginDuration: prometheus.NewHistogramVec(
			prometheus.HistogramOpts{
				Name:    "gateway_plugin_duration_seconds",
				Help:    "Execution duration of each plugin in seconds",
				Buckets: prometheus.DefBuckets,
			},
			[]string{"plugin", "phase", "success"},
		),
	}

	// Register metrics
	registry.MustRegister(
		collector.httpRequestsTotal,
		collector.httpRequestDuration,
		collector.httpRequestsInFlight,
		collector.activeConnections,
		collector.configReloads,
		collector.introspectionTotal,
		collector.introspectionDuration,
		collector.bffStepTotal,
		collector.bffStepDuration,
		collector.phaseDuration,
		collector.pluginDuration,
		collector.admissionLimit,
		collector.admissionInFlight,
		collector.admissionAvailable,
		collector.admissionDraining,
		collector.admissionStatus,
		collector.admissionAccepted,
		collector.admissionCapacityRejected,
		collector.admissionDrainRejected,
	)

	return collector
}

// ServeHTTP implements http.Handler for metrics endpoint
func (c *Collector) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	promhttp.HandlerFor(c.registry, promhttp.HandlerOpts{}).ServeHTTP(w, r)
}

// RecordRequest records an HTTP request
func (c *Collector) RecordRequest(method, path string, status int, duration float64) {
	c.httpRequestsTotal.WithLabelValues(method, path, fmt.Sprintf("%d", status)).Inc()
	c.httpRequestDuration.WithLabelValues(method, path).Observe(duration)
}

// RecordPhaseExecution records engine phase metrics
func (c *Collector) RecordPhaseExecution(phase engine.Phase, duration time.Duration, success bool) {
	c.phaseDuration.WithLabelValues(string(phase), fmt.Sprintf("%t", success)).Observe(duration.Seconds())
}

// RecordPluginExecution records engine plugin metrics
func (c *Collector) RecordPluginExecution(plugin string, phase engine.Phase, duration time.Duration, success bool) {
	c.pluginDuration.WithLabelValues(plugin, string(phase), fmt.Sprintf("%t", success)).Observe(duration.Seconds())
}

// TrackRequestInFlight tracks a request in flight
func (c *Collector) TrackRequestInFlight(method, path string, inFlight bool) {
	if inFlight {
		c.httpRequestsInFlight.WithLabelValues(method, path).Inc()
	} else {
		c.httpRequestsInFlight.WithLabelValues(method, path).Dec()
	}
}

// SetActiveConnections sets the number of active connections
func (c *Collector) SetActiveConnections(count float64) {
	c.activeConnections.Set(count)
}

// IncrementConfigReloads increments the config reload counter
func (c *Collector) IncrementConfigReloads() {
	c.configReloads.Inc()
}

// RecordBFFStep records bounded BFF step execution telemetry.
func (c *Collector) RecordBFFStep(route, step string, status int, required bool, outcome string, durationSeconds float64) {
	if outcome == "" { outcome = "unknown" }
	if len(route) > 128 { route = route[:128] }
	if len(step) > 64 { step = step[:64] }
	c.bffStepTotal.WithLabelValues(route, step, fmt.Sprintf("%d", status), fmt.Sprintf("%t", required), outcome).Inc()
	c.bffStepDuration.WithLabelValues(route, step, outcome).Observe(durationSeconds)
}


// RecordNumouIntrospection records the outcome and latency of an online
// Numou token introspection request. Only bounded outcome values are accepted
// as labels; token, client, tenant, application and endpoint data are excluded.
func (c *Collector) RecordNumouIntrospection(outcome string, duration time.Duration) {
	switch outcome {
	case "active", "inactive", "error":
	default:
		outcome = "error"
	}
	if duration < 0 {
		duration = 0
	}
	c.introspectionTotal.WithLabelValues(outcome).Inc()
	c.introspectionDuration.WithLabelValues(outcome).Observe(duration.Seconds())
}


// SetAdmissionDiagnostics publishes the latest process-local admission snapshot.
// Cumulative limiter counters are translated into Prometheus counter deltas so
// repeated scrapes do not increment them more than once.
func (c *Collector) SetAdmissionDiagnostics(snapshot admission.DiagnosticsSnapshot) {
	if c == nil {
		return
	}
	c.admissionMu.Lock()
	defer c.admissionMu.Unlock()

	c.admissionLimit.Set(float64(snapshot.Limit))
	c.admissionInFlight.Set(float64(snapshot.InFlight))
	c.admissionAvailable.Set(float64(snapshot.Available))
	if snapshot.Draining {
		c.admissionDraining.Set(1)
	} else {
		c.admissionDraining.Set(0)
	}

	for _, status := range []string{"healthy", "saturated", "draining", "unavailable"} {
		value := 0.0
		if snapshot.Status == status {
			value = 1
		}
		c.admissionStatus.WithLabelValues(status).Set(value)
	}

	if snapshot.AcceptedTotal >= c.lastAdmissionAccepted {
		c.admissionAccepted.Add(float64(snapshot.AcceptedTotal - c.lastAdmissionAccepted))
	}
	if snapshot.RejectedCapacityTotal >= c.lastAdmissionCapacityRejected {
		c.admissionCapacityRejected.Add(float64(snapshot.RejectedCapacityTotal - c.lastAdmissionCapacityRejected))
	}
	if snapshot.RejectedDrainingTotal >= c.lastAdmissionDrainRejected {
		c.admissionDrainRejected.Add(float64(snapshot.RejectedDrainingTotal - c.lastAdmissionDrainRejected))
	}
	c.lastAdmissionAccepted = snapshot.AcceptedTotal
	c.lastAdmissionCapacityRejected = snapshot.RejectedCapacityTotal
	c.lastAdmissionDrainRejected = snapshot.RejectedDrainingTotal
}
