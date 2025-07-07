package observability

import (
	"fmt"
	"sync"
	"time"
)

// Sampler decides whether a trace should be sampled
type Sampler interface {
	ShouldSample(params SamplingParameters) bool
	GetDescription() string
	GetStats() map[string]interface{}
}

// SamplingParameters contains parameters for sampling decision
type SamplingParameters struct {
	TraceID       string
	SpanID        string
	OperationName string
	Tags          map[string]interface{}
	ParentSampled *bool
}

// AlwaysSampler always samples
type AlwaysSampler struct{}

// NewAlwaysSampler creates a new always sampler
func NewAlwaysSampler() *AlwaysSampler {
	return &AlwaysSampler{}
}

// ShouldSample always returns true
func (s *AlwaysSampler) ShouldSample(params SamplingParameters) bool {
	return true
}

// GetDescription returns the sampler description
func (s *AlwaysSampler) GetDescription() string {
	return "AlwaysSampler"
}

// GetStats returns sampler statistics
func (s *AlwaysSampler) GetStats() map[string]interface{} {
	return map[string]interface{}{
		"type": "always",
	}
}

// NeverSampler never samples
type NeverSampler struct{}

// NewNeverSampler creates a new never sampler
func NewNeverSampler() *NeverSampler {
	return &NeverSampler{}
}

// ShouldSample always returns false
func (s *NeverSampler) ShouldSample(params SamplingParameters) bool {
	return false
}

// GetDescription returns the sampler description
func (s *NeverSampler) GetDescription() string {
	return "NeverSampler"
}

// GetStats returns sampler statistics
func (s *NeverSampler) GetStats() map[string]interface{} {
	return map[string]interface{}{
		"type": "never",
	}
}

// ProbabilisticSampler samples based on probability
type ProbabilisticSampler struct {
	rate      float64
	threshold uint64
	sampled   int64
	total     int64
	mutex     sync.RWMutex
}

// NewProbabilisticSampler creates a new probabilistic sampler
func NewProbabilisticSampler(rate float64) *ProbabilisticSampler {
	if rate < 0 {
		rate = 0
	}
	if rate > 1 {
		rate = 1
	}

	return &ProbabilisticSampler{
		rate:      rate,
		threshold: uint64(rate * float64(^uint64(0))),
	}
}

// ShouldSample returns true based on probability
func (s *ProbabilisticSampler) ShouldSample(params SamplingParameters) bool {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	s.total++

	// Use trace ID for deterministic sampling
	hash := hashString(params.TraceID)
	sampled := hash < s.threshold

	if sampled {
		s.sampled++
	}

	return sampled
}

// GetDescription returns the sampler description
func (s *ProbabilisticSampler) GetDescription() string {
	return "ProbabilisticSampler"
}

// GetStats returns sampler statistics
func (s *ProbabilisticSampler) GetStats() map[string]interface{} {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	var actualRate float64
	if s.total > 0 {
		actualRate = float64(s.sampled) / float64(s.total)
	}

	return map[string]interface{}{
		"type":        "probabilistic",
		"rate":        s.rate,
		"actual_rate": actualRate,
		"sampled":     s.sampled,
		"total":       s.total,
	}
}

// RateLimitingSampler limits the number of traces per second
type RateLimitingSampler struct {
	maxTracesPerSecond int
	traces             []time.Time
	mutex              sync.RWMutex
	sampled            int64
	total              int64
}

// NewRateLimitingSampler creates a new rate limiting sampler
func NewRateLimitingSampler(maxTracesPerSecond int) *RateLimitingSampler {
	return &RateLimitingSampler{
		maxTracesPerSecond: maxTracesPerSecond,
		traces:             make([]time.Time, 0),
	}
}

// ShouldSample returns true if under rate limit
func (s *RateLimitingSampler) ShouldSample(params SamplingParameters) bool {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	s.total++
	now := time.Now()

	// Clean up old traces (older than 1 second)
	cutoff := now.Add(-time.Second)
	newTraces := make([]time.Time, 0, len(s.traces))
	for _, t := range s.traces {
		if t.After(cutoff) {
			newTraces = append(newTraces, t)
		}
	}
	s.traces = newTraces

	// Check if we can sample
	if len(s.traces) < s.maxTracesPerSecond {
		s.traces = append(s.traces, now)
		s.sampled++
		return true
	}

	return false
}

// GetDescription returns the sampler description
func (s *RateLimitingSampler) GetDescription() string {
	return "RateLimitingSampler"
}

// GetStats returns sampler statistics
func (s *RateLimitingSampler) GetStats() map[string]interface{} {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	var actualRate float64
	if s.total > 0 {
		actualRate = float64(s.sampled) / float64(s.total)
	}

	return map[string]interface{}{
		"type":                  "rate_limiting",
		"max_traces_per_second": s.maxTracesPerSecond,
		"current_traces":        len(s.traces),
		"actual_rate":           actualRate,
		"sampled":               s.sampled,
		"total":                 s.total,
	}
}

// SamplingRule defines a sampling rule
type SamplingRule struct {
	Service   string            `json:"service" yaml:"service"`
	Operation string            `json:"operation" yaml:"operation"`
	Tags      map[string]string `json:"tags" yaml:"tags"`
	Rate      float64           `json:"rate" yaml:"rate"`
	MaxTraces int               `json:"max_traces" yaml:"max_traces"`
}

// RuleBasedSampler samples based on rules
type RuleBasedSampler struct {
	rules          []SamplingRule
	defaultRate    float64
	defaultSampler Sampler
	stats          map[string]*RuleStats
	mutex          sync.RWMutex
}

// RuleStats tracks statistics for a sampling rule
type RuleStats struct {
	Matched int64
	Sampled int64
}

// NewRuleBasedSampler creates a new rule-based sampler
func NewRuleBasedSampler(rules []SamplingRule, defaultRate float64) *RuleBasedSampler {
	return &RuleBasedSampler{
		rules:          rules,
		defaultRate:    defaultRate,
		defaultSampler: NewProbabilisticSampler(defaultRate),
		stats:          make(map[string]*RuleStats),
	}
}

// ShouldSample returns true based on matching rules
func (s *RuleBasedSampler) ShouldSample(params SamplingParameters) bool {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	// Check each rule
	for i, rule := range s.rules {
		if s.matchesRule(rule, params) {
			ruleKey := fmt.Sprintf("rule_%d", i)
			if s.stats[ruleKey] == nil {
				s.stats[ruleKey] = &RuleStats{}
			}
			s.stats[ruleKey].Matched++

			// Apply rule sampling
			var sampled bool
			if rule.MaxTraces > 0 {
				// Rate limiting for this rule
				sampled = s.stats[ruleKey].Sampled < int64(rule.MaxTraces)
			} else {
				// Probabilistic sampling for this rule
				hash := hashString(params.TraceID)
				threshold := uint64(rule.Rate * float64(^uint64(0)))
				sampled = hash < threshold
			}

			if sampled {
				s.stats[ruleKey].Sampled++
			}

			return sampled
		}
	}

	// Use default sampler
	return s.defaultSampler.ShouldSample(params)
}

// GetDescription returns the sampler description
func (s *RuleBasedSampler) GetDescription() string {
	return "RuleBasedSampler"
}

// GetStats returns sampler statistics
func (s *RuleBasedSampler) GetStats() map[string]interface{} {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	stats := map[string]interface{}{
		"type":         "rule_based",
		"rules_count":  len(s.rules),
		"default_rate": s.defaultRate,
		"rule_stats":   make(map[string]interface{}),
	}

	for key, ruleStats := range s.stats {
		var rate float64
		if ruleStats.Matched > 0 {
			rate = float64(ruleStats.Sampled) / float64(ruleStats.Matched)
		}

		stats["rule_stats"].(map[string]interface{})[key] = map[string]interface{}{
			"matched": ruleStats.Matched,
			"sampled": ruleStats.Sampled,
			"rate":    rate,
		}
	}

	return stats
}

func (s *RuleBasedSampler) matchesRule(rule SamplingRule, params SamplingParameters) bool {
	// Check service name
	if rule.Service != "" {
		if serviceName, exists := params.Tags["service.name"]; !exists || serviceName != rule.Service {
			return false
		}
	}

	// Check operation name
	if rule.Operation != "" && rule.Operation != params.OperationName {
		return false
	}

	// Check tags
	for key, expectedValue := range rule.Tags {
		if actualValue, exists := params.Tags[key]; !exists || fmt.Sprintf("%v", actualValue) != expectedValue {
			return false
		}
	}

	return true
}

// CompositeSampler combines multiple samplers
type CompositeSampler struct {
	samplers []Sampler
	strategy CompositeStrategy
	mutex    sync.RWMutex
}

// CompositeStrategy defines how multiple samplers are combined
type CompositeStrategy string

const (
	CompositeStrategyAnd CompositeStrategy = "and" // All samplers must agree
	CompositeStrategyOr  CompositeStrategy = "or"  // Any sampler can decide
)

// NewCompositeSampler creates a new composite sampler
func NewCompositeSampler(strategy CompositeStrategy, samplers ...Sampler) *CompositeSampler {
	return &CompositeSampler{
		samplers: samplers,
		strategy: strategy,
	}
}

// ShouldSample returns true based on composite strategy
func (s *CompositeSampler) ShouldSample(params SamplingParameters) bool {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	switch s.strategy {
	case CompositeStrategyAnd:
		for _, sampler := range s.samplers {
			if !sampler.ShouldSample(params) {
				return false
			}
		}
		return len(s.samplers) > 0

	case CompositeStrategyOr:
		for _, sampler := range s.samplers {
			if sampler.ShouldSample(params) {
				return true
			}
		}
		return false

	default:
		return false
	}
}

// GetDescription returns the sampler description
func (s *CompositeSampler) GetDescription() string {
	return "CompositeSampler"
}

// GetStats returns sampler statistics
func (s *CompositeSampler) GetStats() map[string]interface{} {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	stats := map[string]interface{}{
		"type":     "composite",
		"strategy": string(s.strategy),
		"samplers": make([]map[string]interface{}, len(s.samplers)),
	}

	for i, sampler := range s.samplers {
		stats["samplers"].([]map[string]interface{})[i] = sampler.GetStats()
	}

	return stats
}

// NewSampler creates a sampler based on configuration
func NewSampler(config SamplerConfig) (Sampler, error) {
	switch config.Type {
	case "always":
		return NewAlwaysSampler(), nil
	case "never":
		return NewNeverSampler(), nil
	case "probabilistic":
		return NewProbabilisticSampler(config.Rate), nil
	case "rate_limiting":
		return NewRateLimitingSampler(config.MaxTraces), nil
	case "rule_based":
		return NewRuleBasedSampler(config.Rules, config.Rate), nil
	default:
		return NewProbabilisticSampler(0.1), nil // Default to 10% sampling
	}
}

// Helper functions

func hashString(s string) uint64 {
	// Simple hash function for deterministic sampling
	var hash uint64 = 5381
	for _, c := range s {
		hash = ((hash << 5) + hash) + uint64(c)
	}
	return hash
}
