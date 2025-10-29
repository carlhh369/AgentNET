package service

import (
	"context"
	"testing"

	"github.com/decentralized-agent-scheduler/orchestrator/internal/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTagBasedMatcher_Match(t *testing.T) {
	ctx := context.Background()
	matcher := NewTagBasedMatcher()

	tests := []struct {
		name                string
		taskRequirements    *TaskRequirements
		workerCapabilities  *WorkerCapabilities
		expectedMatched     bool
		expectedScore       float64
		expectedReasonPart  string
		expectError         bool
	}{
		{
			name: "exact match - all tags present",
			taskRequirements: &TaskRequirements{
				RequiredTags: []string{"python", "data-processing"},
			},
			workerCapabilities: &WorkerCapabilities{
				Tags: []string{"python", "data-processing", "ml"},
			},
			expectedMatched:    true,
			expectedScore:      1.0,
			expectedReasonPart: "all 2 required tags matched",
		},
		{
			name: "partial match - some tags missing",
			taskRequirements: &TaskRequirements{
				RequiredTags: []string{"python", "data-processing", "gpu"},
			},
			workerCapabilities: &WorkerCapabilities{
				Tags: []string{"python", "data-processing"},
			},
			expectedMatched:    false,
			expectedScore:      0.666,
			expectedReasonPart: "missing tags: gpu",
		},
		{
			name: "no match - all tags missing",
			taskRequirements: &TaskRequirements{
				RequiredTags: []string{"java", "spring"},
			},
			workerCapabilities: &WorkerCapabilities{
				Tags: []string{"python", "django"},
			},
			expectedMatched:    false,
			expectedScore:      0.0,
			expectedReasonPart: "missing tags",
		},
		{
			name: "case insensitive matching",
			taskRequirements: &TaskRequirements{
				RequiredTags: []string{"Python", "DATA-PROCESSING"},
			},
			workerCapabilities: &WorkerCapabilities{
				Tags: []string{"python", "data-processing"},
			},
			expectedMatched:    true,
			expectedScore:      1.0,
			expectedReasonPart: "all 2 required tags matched",
		},
		{
			name: "no required tags - always match",
			taskRequirements: &TaskRequirements{
				RequiredTags: []string{},
			},
			workerCapabilities: &WorkerCapabilities{
				Tags: []string{"python"},
			},
			expectedMatched:    true,
			expectedScore:      1.0,
			expectedReasonPart: "no specific tags required",
		},
		{
			name: "whitespace handling",
			taskRequirements: &TaskRequirements{
				RequiredTags: []string{" python ", " ml "},
			},
			workerCapabilities: &WorkerCapabilities{
				Tags: []string{"python", "ml"},
			},
			expectedMatched:    true,
			expectedScore:      1.0,
			expectedReasonPart: "all 2 required tags matched",
		},
		{
			name:             "nil task requirements",
			taskRequirements: nil,
			workerCapabilities: &WorkerCapabilities{
				Tags: []string{"python"},
			},
			expectError: true,
		},
		{
			name: "nil worker capabilities",
			taskRequirements: &TaskRequirements{
				RequiredTags: []string{"python"},
			},
			workerCapabilities: nil,
			expectError:        true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := matcher.Match(ctx, tt.taskRequirements, tt.workerCapabilities)

			if tt.expectError {
				assert.Error(t, err)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tt.expectedMatched, result.Matched)
			assert.InDelta(t, tt.expectedScore, result.Score, 0.01)
			assert.Contains(t, result.Reason, tt.expectedReasonPart)
		})
	}
}

func TestTagBasedMatcher_Name(t *testing.T) {
	matcher := NewTagBasedMatcher()
	assert.Equal(t, "tag-based", matcher.Name())
}

func TestCapabilityMatcherRegistry_Register(t *testing.T) {
	registry := NewCapabilityMatcherRegistry()

	t.Run("register matcher successfully", func(t *testing.T) {
		matcher := NewTagBasedMatcher()
		err := registry.Register(matcher)
		assert.NoError(t, err)
	})

	t.Run("register duplicate matcher", func(t *testing.T) {
		matcher := NewTagBasedMatcher()
		err := registry.Register(matcher)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "already registered")
	})

	t.Run("register nil matcher", func(t *testing.T) {
		err := registry.Register(nil)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "cannot be nil")
	})
}

func TestCapabilityMatcherRegistry_Get(t *testing.T) {
	registry := NewCapabilityMatcherRegistry()
	matcher := NewTagBasedMatcher()
	_ = registry.Register(matcher)

	t.Run("get existing matcher", func(t *testing.T) {
		retrieved, err := registry.Get("tag-based")
		assert.NoError(t, err)
		assert.NotNil(t, retrieved)
		assert.Equal(t, "tag-based", retrieved.Name())
	})

	t.Run("get non-existing matcher", func(t *testing.T) {
		_, err := registry.Get("non-existing")
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "not found")
	})
}

func TestCapabilityMatcherRegistry_Match(t *testing.T) {
	ctx := context.Background()
	registry := NewCapabilityMatcherRegistry()
	matcher := NewTagBasedMatcher()
	_ = registry.Register(matcher)

	taskRequirements := &TaskRequirements{
		RequiredTags: []string{"python", "ml"},
	}
	workerCapabilities := &WorkerCapabilities{
		Tags: []string{"python", "ml", "data-processing"},
	}

	t.Run("match with registered matcher", func(t *testing.T) {
		result, err := registry.Match(ctx, "tag-based", taskRequirements, workerCapabilities)
		assert.NoError(t, err)
		assert.True(t, result.Matched)
		assert.Equal(t, 1.0, result.Score)
	})

	t.Run("match with non-existing matcher", func(t *testing.T) {
		_, err := registry.Match(ctx, "non-existing", taskRequirements, workerCapabilities)
		assert.Error(t, err)
	})
}

func TestCapabilityMatcherRegistry_MatchWithWorker(t *testing.T) {
	ctx := context.Background()
	registry := NewCapabilityMatcherRegistry()
	matcher := NewTagBasedMatcher()
	_ = registry.Register(matcher)

	worker := &domain.Worker{
		ID:        "worker-1",
		AccountID: "account-1",
		Status:    domain.WorkerStatusIdle,
		Capabilities: []domain.WorkerCapability{
			{
				WorkerID:    "worker-1",
				Tag:         "python",
				Description: "Python developer",
			},
			{
				WorkerID:    "worker-1",
				Tag:         "ml",
				Description: "Machine learning",
			},
		},
	}

	taskRequirements := &TaskRequirements{
		RequiredTags: []string{"python", "ml"},
	}

	t.Run("match with worker from database", func(t *testing.T) {
		result, err := registry.MatchWithWorker(ctx, "tag-based", taskRequirements, worker)
		assert.NoError(t, err)
		assert.True(t, result.Matched)
		assert.Equal(t, 1.0, result.Score)
	})

	t.Run("partial match with worker", func(t *testing.T) {
		taskRequirements := &TaskRequirements{
			RequiredTags: []string{"python", "ml", "gpu"},
		}
		result, err := registry.MatchWithWorker(ctx, "tag-based", taskRequirements, worker)
		assert.NoError(t, err)
		assert.False(t, result.Matched)
		assert.InDelta(t, 0.666, result.Score, 0.01)
	})
}
