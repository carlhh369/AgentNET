# Capability Matcher Module

## Overview

The Capability Matcher module provides a flexible and extensible system for matching worker capabilities with task requirements. It supports multiple matching strategies and allows for custom matcher implementations.

## Architecture

### Core Components

1. **CapabilityMatcher Interface**: Defines the contract for all matchers
2. **CapabilityMatcherRegistry**: Manages and coordinates multiple matchers
3. **TagBasedMatcher**: Built-in matcher using tag-based matching
4. **LLMBasedMatcher**: Built-in matcher using Large Language Models

## Features

### 1. Tag-Based Matching

The tag-based matcher performs exact and case-insensitive matching of required tags against worker capabilities.

**Characteristics:**
- Fast and deterministic
- No external dependencies
- Case-insensitive matching
- Whitespace handling
- Score calculation based on tag coverage

**Use Cases:**
- Simple capability matching
- High-throughput scenarios
- Offline environments

### 2. LLM-Based Matching

The LLM-based matcher uses AI to perform semantic matching, understanding relationships between capabilities.

**Characteristics:**
- Semantic understanding
- Handles synonyms and related concepts
- Considers context and descriptions
- Requires API key and internet connection
- Higher latency than tag-based matching

**Use Cases:**
- Complex capability requirements
- Semantic similarity matching
- When flexibility is more important than speed

### 3. Extensibility

The system supports custom matchers through the `CapabilityMatcher` interface.

## Usage

### Basic Setup

```go
import (
    "context"
    "github.com/decentralized-agent-scheduler/orchestrator/internal/service"
)

// Create registry
registry := service.NewCapabilityMatcherRegistry()

// Register tag-based matcher
tagMatcher := service.NewTagBasedMatcher()
registry.Register(tagMatcher)

// Register LLM-based matcher (optional)
llmConfig := &service.LLMMatcherConfig{
    APIURL:  "https://api.openai.com/v1/chat/completions",
    APIKey:  "your-api-key",
    Model:   "gpt-3.5-turbo",
    Timeout: 30 * time.Second,
}
llmMatcher := service.NewLLMBasedMatcher(llmConfig)
registry.Register(llmMatcher)
```

### Matching Workers

```go
// Define task requirements
taskRequirements := &service.TaskRequirements{
    RequiredTags: []string{"python", "machine-learning"},
    CustomCriteria: map[string]interface{}{
        "experience": "senior",
    },
}

// Define worker capabilities
workerCapabilities := &service.WorkerCapabilities{
    Tags:        []string{"python", "ml", "tensorflow"},
    Description: "Senior ML engineer",
}

// Perform matching
result, err := registry.Match(ctx, "tag-based", taskRequirements, workerCapabilities)
if err != nil {
    // Handle error
}

if result.Matched {
    fmt.Printf("Match found with score: %.2f\n", result.Score)
    fmt.Printf("Reason: %s\n", result.Reason)
}
```

### Matching with Database Workers

```go
// Worker from database
worker := &domain.Worker{
    ID:        "worker-123",
    AccountID: "account-456",
    Status:    domain.WorkerStatusIdle,
    Capabilities: []domain.WorkerCapability{
        {Tag: "python"},
        {Tag: "machine-learning"},
    },
}

// Match directly with worker
result, err := registry.MatchWithWorker(ctx, "tag-based", taskRequirements, worker)
```

## Match Result

The `MatchResult` structure contains:

```go
type MatchResult struct {
    Matched bool    // Whether the worker matches requirements
    Score   float64 // Match quality score (0.0 to 1.0)
    Reason  string  // Explanation of the match decision
}
```

### Score Interpretation

- **1.0**: Perfect match, all requirements clearly satisfied
- **0.7-0.9**: Good match, most requirements satisfied
- **0.4-0.6**: Partial match, some requirements satisfied
- **0.1-0.3**: Poor match, few requirements satisfied
- **0.0**: No match, requirements not satisfied

## Creating Custom Matchers

Implement the `CapabilityMatcher` interface:

```go
type CustomMatcher struct {
    // Your custom fields
}

func (m *CustomMatcher) Name() string {
    return "custom-matcher"
}

func (m *CustomMatcher) Match(
    ctx context.Context,
    taskRequirements *TaskRequirements,
    workerCapabilities *WorkerCapabilities,
) (*MatchResult, error) {
    // Your custom matching logic
    return &MatchResult{
        Matched: true,
        Score:   0.85,
        Reason:  "Custom matching logic applied",
    }, nil
}

// Register your custom matcher
registry.Register(&CustomMatcher{})
```

## Configuration

### Tag-Based Matcher

No configuration required. Works out of the box.

### LLM-Based Matcher

Configure via `LLMMatcherConfig`:

```go
type LLMMatcherConfig struct {
    APIURL  string        // API endpoint URL
    APIKey  string        // API authentication key
    Model   string        // Model name (e.g., "gpt-3.5-turbo")
    Timeout time.Duration // Request timeout
}
```

Environment variables (via config):
```yaml
llm:
  apiurl: "https://api.openai.com/v1/chat/completions"
  apikey: "your-api-key"
  model: "gpt-3.5-turbo"
  timeout: 30
```

## Best Practices

### 1. Matcher Selection

- Use **tag-based** for:
  - Simple, well-defined requirements
  - High-throughput scenarios
  - Deterministic matching

- Use **LLM-based** for:
  - Complex, nuanced requirements
  - Semantic understanding needed
  - Flexibility over speed

### 2. Error Handling

Always handle errors from matching operations:

```go
result, err := registry.Match(ctx, matcherName, requirements, capabilities)
if err != nil {
    // Log error
    // Fall back to alternative matcher
    // Or return error to caller
}
```

### 3. Performance Optimization

- Cache match results for frequently matched workers
- Use tag-based matching as primary, LLM as fallback
- Batch worker matching when possible
- Set appropriate timeouts for LLM calls

### 4. Testing

Test your matching logic with various scenarios:

```go
func TestMatching(t *testing.T) {
    tests := []struct {
        name         string
        requirements *TaskRequirements
        capabilities *WorkerCapabilities
        expectMatch  bool
        minScore     float64
    }{
        // Test cases
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            result, err := matcher.Match(ctx, tt.requirements, tt.capabilities)
            assert.NoError(t, err)
            assert.Equal(t, tt.expectMatch, result.Matched)
            assert.GreaterOrEqual(t, result.Score, tt.minScore)
        })
    }
}
```

## Integration with Task Scheduler

The capability matcher integrates with the task scheduler to filter workers:

```go
// In scheduler
func (s *scheduler) findEligibleWorkers(
    ctx context.Context,
    task *Task,
    availableWorkers []*Worker,
) ([]*Worker, error) {
    eligible := make([]*Worker, 0)
    
    for _, worker := range availableWorkers {
        result, err := s.matcherRegistry.MatchWithWorker(
            ctx,
            s.matcherName,
            task.Requirements,
            worker,
        )
        if err != nil {
            continue
        }
        
        if result.Matched && result.Score >= s.minScore {
            eligible = append(eligible, worker)
        }
    }
    
    return eligible, nil
}
```

## Troubleshooting

### LLM Matcher Issues

**Problem**: LLM matcher returns errors

**Solutions**:
- Verify API key is correct
- Check API endpoint URL
- Ensure network connectivity
- Verify API quota/rate limits
- Check timeout settings

**Problem**: Inconsistent LLM results

**Solutions**:
- Lower temperature setting (already set to 0.3)
- Use more specific prompts
- Consider caching results
- Use tag-based matcher for consistency

### Performance Issues

**Problem**: Matching is slow

**Solutions**:
- Use tag-based matcher for initial filtering
- Implement result caching
- Reduce LLM timeout
- Batch matching operations
- Use goroutines for parallel matching

## Examples

See `capability_matcher_example.go` for complete usage examples including:
- Basic matching
- Finding matching workers
- Comparing matchers
- Custom matcher implementation

## Requirements Mapping

This module satisfies the following requirements:
- **2.4**: Capability matcher extension interface
- **2.5**: LLM-based capability matching
- **6.1**: Worker capability matching for task assignment
- **14.1**: Capability matcher standard interface
- **14.2**: Multiple matcher registration
- **14.3**: Tag-based default implementation
- **14.4**: LLM-based matcher implementation
- **14.5**: Configurable matcher selection
