package service

import (
	"context"
	"fmt"
	"time"

	"github.com/decentralized-agent-scheduler/orchestrator/internal/domain"
)

// ExampleCapabilityMatcherUsage demonstrates how to use the capability matcher system
func ExampleCapabilityMatcherUsage() {
	ctx := context.Background()

	// 1. Create a capability matcher registry
	registry := NewCapabilityMatcherRegistry()

	// 2. Register tag-based matcher
	tagMatcher := NewTagBasedMatcher()
	if err := registry.Register(tagMatcher); err != nil {
		fmt.Printf("Failed to register tag matcher: %v\n", err)
		return
	}

	// 3. Register LLM-based matcher (optional, requires API key)
	llmConfig := &LLMMatcherConfig{
		APIURL:  "https://api.openai.com/v1/chat/completions",
		APIKey:  "your-api-key-here", // Replace with actual API key
		Model:   "gpt-3.5-turbo",
		Timeout: 30 * time.Second,
	}
	llmMatcher := NewLLMBasedMatcher(llmConfig)
	if err := registry.Register(llmMatcher); err != nil {
		fmt.Printf("Failed to register LLM matcher: %v\n", err)
		return
	}

	// 4. Define task requirements
	taskRequirements := &TaskRequirements{
		RequiredTags: []string{"python", "machine-learning", "data-processing"},
		CustomCriteria: map[string]interface{}{
			"experience_level": "senior",
			"min_years":        3,
		},
	}

	// 5. Define worker capabilities
	workerCapabilities := &WorkerCapabilities{
		Tags:        []string{"python", "machine-learning", "tensorflow", "pandas"},
		Description: "Senior ML engineer with 5 years of experience in data processing and model training",
		CustomAttributes: map[string]interface{}{
			"years_experience": 5,
			"certifications":   []string{"AWS ML Specialty", "TensorFlow Developer"},
		},
	}

	// 6. Match using tag-based matcher
	fmt.Println("=== Tag-Based Matching ===")
	tagResult, err := registry.Match(ctx, "tag-based", taskRequirements, workerCapabilities)
	if err != nil {
		fmt.Printf("Tag matching failed: %v\n", err)
	} else {
		fmt.Printf("Matched: %v\n", tagResult.Matched)
		fmt.Printf("Score: %.2f\n", tagResult.Score)
		fmt.Printf("Reason: %s\n", tagResult.Reason)
	}

	// 7. Match using LLM-based matcher (if API key is configured)
	fmt.Println("\n=== LLM-Based Matching ===")
	llmResult, err := registry.Match(ctx, "llm-based", taskRequirements, workerCapabilities)
	if err != nil {
		fmt.Printf("LLM matching failed: %v\n", err)
	} else {
		fmt.Printf("Matched: %v\n", llmResult.Matched)
		fmt.Printf("Score: %.2f\n", llmResult.Score)
		fmt.Printf("Reason: %s\n", llmResult.Reason)
	}

	// 8. Match with worker from database
	worker := &domain.Worker{
		ID:        "worker-123",
		AccountID: "account-456",
		Status:    domain.WorkerStatusIdle,
		Capabilities: []domain.WorkerCapability{
			{
				WorkerID:    "worker-123",
				Tag:         "python",
				Description: "Python programming",
			},
			{
				WorkerID:    "worker-123",
				Tag:         "machine-learning",
				Description: "ML model development",
			},
			{
				WorkerID:    "worker-123",
				Tag:         "data-processing",
				Description: "Data pipeline development",
			},
		},
	}

	fmt.Println("\n=== Matching with Database Worker ===")
	workerResult, err := registry.MatchWithWorker(ctx, "tag-based", taskRequirements, worker)
	if err != nil {
		fmt.Printf("Worker matching failed: %v\n", err)
	} else {
		fmt.Printf("Matched: %v\n", workerResult.Matched)
		fmt.Printf("Score: %.2f\n", workerResult.Score)
		fmt.Printf("Reason: %s\n", workerResult.Reason)
	}
}

// ExampleFindMatchingWorkers demonstrates how to find workers that match task requirements
func ExampleFindMatchingWorkers(
	ctx context.Context,
	registry CapabilityMatcherRegistry,
	matcherName string,
	taskRequirements *TaskRequirements,
	workers []*domain.Worker,
	minScore float64,
) ([]*domain.Worker, error) {
	matchingWorkers := make([]*domain.Worker, 0)

	for _, worker := range workers {
		result, err := registry.MatchWithWorker(ctx, matcherName, taskRequirements, worker)
		if err != nil {
			fmt.Printf("Failed to match worker %s: %v\n", worker.ID, err)
			continue
		}

		// Only include workers that match and meet minimum score
		if result.Matched && result.Score >= minScore {
			matchingWorkers = append(matchingWorkers, worker)
			fmt.Printf("Worker %s matched with score %.2f: %s\n", worker.ID, result.Score, result.Reason)
		}
	}

	return matchingWorkers, nil
}

// ExampleCompareMatchers demonstrates comparing results from different matchers
func ExampleCompareMatchers(
	ctx context.Context,
	registry CapabilityMatcherRegistry,
	taskRequirements *TaskRequirements,
	workerCapabilities *WorkerCapabilities,
) {
	matchers := []string{"tag-based", "llm-based"}

	fmt.Println("=== Comparing Matchers ===")
	for _, matcherName := range matchers {
		result, err := registry.Match(ctx, matcherName, taskRequirements, workerCapabilities)
		if err != nil {
			fmt.Printf("%s: Error - %v\n", matcherName, err)
			continue
		}

		fmt.Printf("%s:\n", matcherName)
		fmt.Printf("  Matched: %v\n", result.Matched)
		fmt.Printf("  Score: %.2f\n", result.Score)
		fmt.Printf("  Reason: %s\n\n", result.Reason)
	}
}

// ExampleCustomMatcher demonstrates how to create a custom matcher
type CustomMatcher struct{}

func NewCustomMatcher() CapabilityMatcher {
	return &CustomMatcher{}
}

func (m *CustomMatcher) Name() string {
	return "custom-matcher"
}

func (m *CustomMatcher) Match(
	ctx context.Context,
	taskRequirements *TaskRequirements,
	workerCapabilities *WorkerCapabilities,
) (*MatchResult, error) {
	// Custom matching logic here
	// For example: check custom attributes, perform complex scoring, etc.

	// Simple example: check if worker has at least 50% of required tags
	if len(taskRequirements.RequiredTags) == 0 {
		return &MatchResult{
			Matched: true,
			Score:   1.0,
			Reason:  "No specific requirements",
		}, nil
	}

	workerTagSet := make(map[string]bool)
	for _, tag := range workerCapabilities.Tags {
		workerTagSet[tag] = true
	}

	matchCount := 0
	for _, requiredTag := range taskRequirements.RequiredTags {
		if workerTagSet[requiredTag] {
			matchCount++
		}
	}

	score := float64(matchCount) / float64(len(taskRequirements.RequiredTags))
	matched := score >= 0.5 // Custom threshold

	return &MatchResult{
		Matched: matched,
		Score:   score,
		Reason:  fmt.Sprintf("Custom matcher: %d/%d tags matched", matchCount, len(taskRequirements.RequiredTags)),
	}, nil
}

// ExampleRegisterCustomMatcher shows how to register a custom matcher
func ExampleRegisterCustomMatcher() {
	registry := NewCapabilityMatcherRegistry()

	// Register custom matcher
	customMatcher := NewCustomMatcher()
	if err := registry.Register(customMatcher); err != nil {
		fmt.Printf("Failed to register custom matcher: %v\n", err)
		return
	}

	fmt.Println("Custom matcher registered successfully")

	// Use custom matcher
	ctx := context.Background()
	taskRequirements := &TaskRequirements{
		RequiredTags: []string{"python", "ml"},
	}
	workerCapabilities := &WorkerCapabilities{
		Tags: []string{"python"},
	}

	result, err := registry.Match(ctx, "custom-matcher", taskRequirements, workerCapabilities)
	if err != nil {
		fmt.Printf("Matching failed: %v\n", err)
		return
	}

	fmt.Printf("Matched: %v, Score: %.2f, Reason: %s\n", result.Matched, result.Score, result.Reason)
}
