package telemetry

import (
	"sort"
	"time"
)

// CountByDimension is a deterministic count for a single event dimension.
type CountByDimension struct {
	Value string `json:"value"`
	Count uint64 `json:"count"`
}

// RouteAggregate groups observations by stable service and route identifiers.
type RouteAggregate struct {
	Service       string `json:"service,omitempty"`
	Route         string `json:"route,omitempty"`
	Count         uint64 `json:"count"`
	QueueWaitTotal time.Duration `json:"-"`
	QueueWaitSamples uint64 `json:"-"`
	AverageQueueWait time.Duration `json:"average_queue_wait,omitempty"`
	MaxQueueWait time.Duration `json:"max_queue_wait,omitempty"`
}

// BucketAggregate groups rate-limit events by their non-reversible bucket ID.
type BucketAggregate struct {
	Service     string `json:"service,omitempty"`
	Route       string `json:"route,omitempty"`
	LimitType   string `json:"limit_type,omitempty"`
	KeyType     string `json:"key_type,omitempty"`
	BucketID    string `json:"bucket_id,omitempty"`
	BucketClass string `json:"bucket_class,omitempty"`
	Count       uint64 `json:"count"`
}

// RateLimitSummary is derived from retained rate-limit events only. Counts
// describe the retained window, not lifetime totals, because overwritten
// history cannot be reconstructed from the event ring.
type RateLimitSummary struct {
	Since   time.Time `json:"since,omitempty"`
	Total   uint64 `json:"total"`
	Types   []CountByDimension `json:"types,omitempty"`
	Routes  []RouteAggregate `json:"routes,omitempty"`
	Buckets []BucketAggregate `json:"buckets,omitempty"`
}

// PolicySummary is derived from retained policy events only.
type PolicySummary struct {
	Since   time.Time `json:"since,omitempty"`
	Total   uint64 `json:"total"`
	Reasons []CountByDimension `json:"reasons,omitempty"`
	Routes  []RouteAggregate `json:"routes,omitempty"`
}

type routeKey struct{ service, route string }
type bucketKey struct{ service, route, limitType, keyType, bucketID, bucketClass string }

// AggregateRateLimits groups rate-limit events into stable, sorted summaries.
// An optional since timestamp excludes older retained events.
func AggregateRateLimits(events []Event, since time.Time) RateLimitSummary {
	result := RateLimitSummary{Since: since.UTC(), Types: []CountByDimension{}, Routes: []RouteAggregate{}, Buckets: []BucketAggregate{}}
	types := make(map[string]uint64)
	routes := make(map[routeKey]*RouteAggregate)
	buckets := make(map[bucketKey]*BucketAggregate)

	for _, event := range events {
		if event.Kind != KindRateLimit || (!since.IsZero() && event.At.Before(since)) {
			continue
		}
		result.Total++
		types[event.LimitType]++
		rk := routeKey{event.Service, event.Route}
		route := routes[rk]
		if route == nil {
			route = &RouteAggregate{Service: event.Service, Route: event.Route}
			routes[rk] = route
		}
		route.Count++
		if event.QueueWait > 0 {
			route.QueueWaitTotal += event.QueueWait
			route.QueueWaitSamples++
			if event.QueueWait > route.MaxQueueWait {
				route.MaxQueueWait = event.QueueWait
			}
		}
		if event.BucketID == "" {
			continue
		}
		bk := bucketKey{event.Service, event.Route, event.LimitType, event.KeyType, event.BucketID, event.BucketClass}
		bucket := buckets[bk]
		if bucket == nil {
			bucket = &BucketAggregate{
				Service: event.Service, Route: event.Route, LimitType: event.LimitType,
				KeyType: event.KeyType, BucketID: event.BucketID, BucketClass: event.BucketClass,
			}
			buckets[bk] = bucket
		}
		bucket.Count++
	}

	for value, count := range types {
		result.Types = append(result.Types, CountByDimension{Value: value, Count: count})
	}
	sort.Slice(result.Types, func(i, j int) bool {
		if result.Types[i].Count == result.Types[j].Count { return result.Types[i].Value < result.Types[j].Value }
		return result.Types[i].Count > result.Types[j].Count
	})
	for _, route := range routes {
		if route.Count > 0 && route.QueueWaitTotal > 0 {
			route.AverageQueueWait = route.QueueWaitTotal / time.Duration(route.QueueWaitSamples)
		}
		result.Routes = append(result.Routes, *route)
	}
	sort.Slice(result.Routes, func(i, j int) bool {
		if result.Routes[i].Count == result.Routes[j].Count {
			if result.Routes[i].Service == result.Routes[j].Service { return result.Routes[i].Route < result.Routes[j].Route }
			return result.Routes[i].Service < result.Routes[j].Service
		}
		return result.Routes[i].Count > result.Routes[j].Count
	})
	for _, bucket := range buckets { result.Buckets = append(result.Buckets, *bucket) }
	sort.Slice(result.Buckets, func(i, j int) bool {
		a, b := result.Buckets[i], result.Buckets[j]
		if a.Count != b.Count { return a.Count > b.Count }
		if a.Service != b.Service { return a.Service < b.Service }
		if a.Route != b.Route { return a.Route < b.Route }
		if a.LimitType != b.LimitType { return a.LimitType < b.LimitType }
		if a.KeyType != b.KeyType { return a.KeyType < b.KeyType }
		if a.BucketClass != b.BucketClass { return a.BucketClass < b.BucketClass }
		return a.BucketID < b.BucketID
	})
	return result
}

// AggregatePolicies groups policy events into stable, sorted summaries.
func AggregatePolicies(events []Event, since time.Time) PolicySummary {
	result := PolicySummary{Since: since.UTC(), Reasons: []CountByDimension{}, Routes: []RouteAggregate{}}
	reasons := make(map[string]uint64)
	routes := make(map[routeKey]*RouteAggregate)
	for _, event := range events {
		if event.Kind != KindPolicy || (!since.IsZero() && event.At.Before(since)) { continue }
		result.Total++
		reasons[event.Reason]++
		key := routeKey{event.Service, event.Route}
		route := routes[key]
		if route == nil {
			route = &RouteAggregate{Service: event.Service, Route: event.Route}
			routes[key] = route
		}
		route.Count++
	}
	for value, count := range reasons {
		result.Reasons = append(result.Reasons, CountByDimension{Value: value, Count: count})
	}
	sort.Slice(result.Reasons, func(i, j int) bool {
		if result.Reasons[i].Count == result.Reasons[j].Count { return result.Reasons[i].Value < result.Reasons[j].Value }
		return result.Reasons[i].Count > result.Reasons[j].Count
	})
	for _, route := range routes { result.Routes = append(result.Routes, *route) }
	sort.Slice(result.Routes, func(i, j int) bool {
		if result.Routes[i].Count == result.Routes[j].Count {
			if result.Routes[i].Service == result.Routes[j].Service { return result.Routes[i].Route < result.Routes[j].Route }
			return result.Routes[i].Service < result.Routes[j].Service
		}
		return result.Routes[i].Count > result.Routes[j].Count
	})
	return result
}
