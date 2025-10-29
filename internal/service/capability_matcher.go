package service

import (
	"context"
	"fmt"
	"strings"

	"github.com/decentralized-agent-scheduler/orchestrator/internal/domain"
)

// CapabilityMatcher defines the interface for matching worker capabilities with task requirements
type CapabilityMatcher interface {
	// Match checks if worker capabilities satisfy task requirements
	Match(ctx context.Context, taskRequirements *TaskRequirements, workerCapabilities *WorkerCapabilities) (*MatchResult, error)
	// Name returns the name of the matcher
	Name() string
}

// TaskRequirements represents the requirements for a task
type TaskRequirements struct {
	RequiredTags   []string               `json:"required_tags"`
	CustomCriteria map[string]interface{} `json:"custom_criteria,omitempty"`
}

// MatchResult represents the result of a capability match
type MatchResult struct {
	Matched bool    `json:"matched"`
	Score   float64 `json:"score"` // 0.0 to 1.0
	Reason  string  `json:"reason,omitempty"`
}

// CapabilityMatcherRegistry manages capability matchers
type CapabilityMatcherRegistry interface {
	// Register registers a capability matcher
	Register(matcher CapabilityMatcher) error
	// Get retrieves a capability matcher by name
	Get(name string) (CapabilityMatcher, error)
	// Match performs matching using the specified matcher
	Match(ctx context.Context, matcherName string, taskRequirements *TaskRequirements, workerCapabilities *WorkerCapabilities) (*MatchResult, error)
	// MatchWithWorker performs matching using worker from database
	MatchWithWorker(ctx context.Context, matcherName string, taskRequirements *TaskRequirements, worker *domain.Worker) (*MatchResult, error)
}

type capabilityMatcherRegistry struct {
	matchers map[string]CapabilityMatcher
}

// NewCapabilityMatcherRegistry creates a new capability matcher registry
func NewCapabilityMatcherRegistry() CapabilityMatcherRegistry {
	return &capabilityMatcherRegistry{
		matchers: make(map[string]CapabilityMatcher),
	}
}

// Register registers a capability matcher
func (r *capabilityMatcherRegistry) Register(matcher CapabilityMatcher) error {
	if matcher == nil {
		return fmt.Errorf("matcher cannot be nil")
	}

	name := matcher.Name()
	if name == "" {
		return fmt.Errorf("matcher name cannot be empty")
	}

	if _, exists := r.matchers[name]; exists {
		return fmt.Errorf("matcher with name %s already registered", name)
	}

	r.matchers[name] = matcher
	return nil
}

// Get retrieves a capability matcher by name
func (r *capabilityMatcherRegistry) Get(name string) (CapabilityMatcher, error) {
	matcher, exists := r.matchers[name]
	if !exists {
		return nil, fmt.Errorf("matcher with name %s not found", name)
	}
	return matcher, nil
}

// Match performs matching using the specified matcher
func (r *capabilityMatcherRegistry) Match(
	ctx context.Context,
	matcherName string,
	taskRequirements *TaskRequirements,
	workerCapabilities *WorkerCapabilities,
) (*MatchResult, error) {
	matcher, err := r.Get(matcherName)
	if err != nil {
		return nil, err
	}

	return matcher.Match(ctx, taskRequirements, workerCapabilities)
}

// MatchWithWorker performs matching using worker from database
func (r *capabilityMatcherRegistry) MatchWithWorker(
	ctx context.Context,
	matcherName string,
	taskRequirements *TaskRequirements,
	worker *domain.Worker,
) (*MatchResult, error) {
	// Convert worker capabilities to service model
	tags := make([]string, 0, len(worker.Capabilities))
	var description string
	var customAttributes map[string]interface{}

	for _, cap := range worker.Capabilities {
		tags = append(tags, cap.Tag)
		if description == "" {
			description = cap.Description
		}
		if customAttributes == nil && cap.CustomAttributes != nil {
			customAttributes = cap.CustomAttributes
		}
	}

	workerCapabilities := &WorkerCapabilities{
		Tags:             tags,
		Description:      description,
		CustomAttributes: customAttributes,
	}

	return r.Match(ctx, matcherName, taskRequirements, workerCapabilities)
}

// TagBasedMatcher implements tag-based capability matching
type TagBasedMatcher struct{}

// NewTagBasedMatcher creates a new tag-based matcher
func NewTagBasedMatcher() CapabilityMatcher {
	return &TagBasedMatcher{}
}

// Name returns the name of the matcher
func (m *TagBasedMatcher) Name() string {
	return "tag-based"
}

// Match checks if worker capabilities satisfy task requirements using tag matching
func (m *TagBasedMatcher) Match(
	ctx context.Context,
	taskRequirements *TaskRequirements,
	workerCapabilities *WorkerCapabilities,
) (*MatchResult, error) {
	if taskRequirements == nil {
		return nil, fmt.Errorf("task requirements cannot be nil")
	}
	if workerCapabilities == nil {
		return nil, fmt.Errorf("worker capabilities cannot be nil")
	}

	// If no required tags, consider it a match
	if len(taskRequirements.RequiredTags) == 0 {
		return &MatchResult{
			Matched: true,
			Score:   1.0,
			Reason:  "no specific tags required",
		}, nil
	}

	// Convert worker tags to a set for efficient lookup
	workerTagSet := make(map[string]bool)
	for _, tag := range workerCapabilities.Tags {
		workerTagSet[strings.ToLower(strings.TrimSpace(tag))] = true
	}

	// Check if all required tags are present
	matchedTags := 0
	missingTags := make([]string, 0)

	for _, requiredTag := range taskRequirements.RequiredTags {
		normalizedTag := strings.ToLower(strings.TrimSpace(requiredTag))
		if workerTagSet[normalizedTag] {
			matchedTags++
		} else {
			missingTags = append(missingTags, requiredTag)
		}
	}

	// Calculate match score
	totalRequired := len(taskRequirements.RequiredTags)
	score := float64(matchedTags) / float64(totalRequired)

	// Determine if it's a match (all required tags must be present)
	matched := matchedTags == totalRequired

	result := &MatchResult{
		Matched: matched,
		Score:   score,
	}

	if matched {
		result.Reason = fmt.Sprintf("all %d required tags matched", totalRequired)
	} else {
		result.Reason = fmt.Sprintf("missing tags: %s", strings.Join(missingTags, ", "))
	}

	return result, nil
}
