package service

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
)

func TestWorkerStateManager_hasRequiredCapabilities(t *testing.T) {
	logger := zap.NewNop()
	manager := &workerStateManager{
		logger: logger,
	}

	tests := []struct {
		name         string
		workerCaps   *WorkerCapabilities
		requiredTags []string
		expected     bool
	}{
		{
			name: "Worker has all required capabilities",
			workerCaps: &WorkerCapabilities{
				Tags: []string{"python", "data-processing", "ml"},
			},
			requiredTags: []string{"python", "data-processing"},
			expected:     true,
		},
		{
			name: "Worker missing required capability",
			workerCaps: &WorkerCapabilities{
				Tags: []string{"python", "data-processing"},
			},
			requiredTags: []string{"python", "ml"},
			expected:     false,
		},
		{
			name:         "Worker has no capabilities",
			workerCaps:   nil,
			requiredTags: []string{"python"},
			expected:     false,
		},
		{
			name: "No required tags",
			workerCaps: &WorkerCapabilities{
				Tags: []string{"python"},
			},
			requiredTags: []string{},
			expected:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := manager.hasRequiredCapabilities(tt.workerCaps, tt.requiredTags)
			assert.Equal(t, tt.expected, result)
		})
	}
}
