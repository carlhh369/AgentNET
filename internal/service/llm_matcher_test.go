package service

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLLMBasedMatcher_Name(t *testing.T) {
	config := &LLMMatcherConfig{
		APIURL: "http://localhost:8080",
		APIKey: "test-key",
	}
	matcher := NewLLMBasedMatcher(config)
	assert.Equal(t, "llm-based", matcher.Name())
}

func TestLLMBasedMatcher_Match(t *testing.T) {
	ctx := context.Background()

	tests := []struct {
		name               string
		taskRequirements   *TaskRequirements
		workerCapabilities *WorkerCapabilities
		mockResponse       string
		mockStatusCode     int
		expectedMatched    bool
		expectedScore      float64
		expectError        bool
	}{
		{
			name: "successful match",
			taskRequirements: &TaskRequirements{
				RequiredTags: []string{"python", "ml"},
			},
			workerCapabilities: &WorkerCapabilities{
				Tags:        []string{"python", "machine-learning", "tensorflow"},
				Description: "ML engineer with Python expertise",
			},
			mockResponse: `{
				"choices": [{
					"message": {
						"content": "{\"matched\": true, \"score\": 0.95, \"reason\": \"Worker has strong ML and Python capabilities\"}"
					}
				}]
			}`,
			mockStatusCode:  http.StatusOK,
			expectedMatched: true,
			expectedScore:   0.95,
			expectError:     false,
		},
		{
			name: "no match",
			taskRequirements: &TaskRequirements{
				RequiredTags: []string{"java", "spring"},
			},
			workerCapabilities: &WorkerCapabilities{
				Tags:        []string{"python", "django"},
				Description: "Python web developer",
			},
			mockResponse: `{
				"choices": [{
					"message": {
						"content": "{\"matched\": false, \"score\": 0.1, \"reason\": \"Worker specializes in Python, not Java\"}"
					}
				}]
			}`,
			mockStatusCode:  http.StatusOK,
			expectedMatched: false,
			expectedScore:   0.1,
			expectError:     false,
		},
		{
			name: "partial match",
			taskRequirements: &TaskRequirements{
				RequiredTags: []string{"python", "ml", "gpu"},
			},
			workerCapabilities: &WorkerCapabilities{
				Tags:        []string{"python", "ml"},
				Description: "ML developer without GPU experience",
			},
			mockResponse: `{
				"choices": [{
					"message": {
						"content": "{\"matched\": false, \"score\": 0.6, \"reason\": \"Has Python and ML but lacks GPU experience\"}"
					}
				}]
			}`,
			mockStatusCode:  http.StatusOK,
			expectedMatched: false,
			expectedScore:   0.6,
			expectError:     false,
		},
		{
			name: "API error",
			taskRequirements: &TaskRequirements{
				RequiredTags: []string{"python"},
			},
			workerCapabilities: &WorkerCapabilities{
				Tags: []string{"python"},
			},
			mockResponse: `{
				"error": {
					"message": "Invalid API key",
					"type": "authentication_error"
				}
			}`,
			mockStatusCode: http.StatusOK,
			expectError:    true,
		},
		{
			name: "HTTP error",
			taskRequirements: &TaskRequirements{
				RequiredTags: []string{"python"},
			},
			workerCapabilities: &WorkerCapabilities{
				Tags: []string{"python"},
			},
			mockResponse:   `{"error": "Internal server error"}`,
			mockStatusCode: http.StatusInternalServerError,
			expectError:    true,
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
			// Skip API call tests for nil parameter tests
			if tt.taskRequirements == nil || tt.workerCapabilities == nil {
				config := &LLMMatcherConfig{
					APIURL: "http://localhost:8080",
					APIKey: "test-key",
				}
				matcher := NewLLMBasedMatcher(config)
				_, err := matcher.Match(ctx, tt.taskRequirements, tt.workerCapabilities)
				assert.Error(t, err)
				return
			}

			// Create mock server
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				// Verify request headers
				assert.Equal(t, "application/json", r.Header.Get("Content-Type"))
				assert.Contains(t, r.Header.Get("Authorization"), "Bearer")

				// Verify request body
				var reqBody llmRequest
				err := json.NewDecoder(r.Body).Decode(&reqBody)
				require.NoError(t, err)
				assert.NotEmpty(t, reqBody.Model)
				assert.Len(t, reqBody.Messages, 2)

				// Send mock response
				w.WriteHeader(tt.mockStatusCode)
				w.Write([]byte(tt.mockResponse))
			}))
			defer server.Close()

			// Create matcher with mock server URL
			config := &LLMMatcherConfig{
				APIURL:  server.URL,
				APIKey:  "test-key",
				Model:   "gpt-3.5-turbo",
				Timeout: 5 * time.Second,
			}
			matcher := NewLLMBasedMatcher(config)

			// Execute match
			result, err := matcher.Match(ctx, tt.taskRequirements, tt.workerCapabilities)

			if tt.expectError {
				assert.Error(t, err)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tt.expectedMatched, result.Matched)
			assert.Equal(t, tt.expectedScore, result.Score)
			assert.NotEmpty(t, result.Reason)
		})
	}
}

func TestLLMBasedMatcher_ParseResponse(t *testing.T) {
	config := &LLMMatcherConfig{
		APIURL: "http://localhost:8080",
		APIKey: "test-key",
	}
	matcher := NewLLMBasedMatcher(config).(*LLMBasedMatcher)

	tests := []struct {
		name            string
		response        string
		expectedMatched bool
		expectedScore   float64
		expectError     bool
	}{
		{
			name:            "valid JSON",
			response:        `{"matched": true, "score": 0.85, "reason": "Good match"}`,
			expectedMatched: true,
			expectedScore:   0.85,
			expectError:     false,
		},
		{
			name:            "JSON with extra text",
			response:        `Here is the result: {"matched": false, "score": 0.3, "reason": "Poor match"} Hope this helps!`,
			expectedMatched: false,
			expectedScore:   0.3,
			expectError:     false,
		},
		{
			name:        "invalid JSON",
			response:    `This is not JSON`,
			expectError: true,
		},
		{
			name:        "no JSON in response",
			response:    `No braces here`,
			expectError: true,
		},
		{
			name:            "score out of range - too high",
			response:        `{"matched": true, "score": 1.5, "reason": "Test"}`,
			expectedMatched: true,
			expectedScore:   1.0, // Should be clamped to 1.0
			expectError:     false,
		},
		{
			name:            "score out of range - too low",
			response:        `{"matched": false, "score": -0.5, "reason": "Test"}`,
			expectedMatched: false,
			expectedScore:   0.0, // Should be clamped to 0.0
			expectError:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := matcher.parseResponse(tt.response)

			if tt.expectError {
				assert.Error(t, err)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tt.expectedMatched, result.Matched)
			assert.Equal(t, tt.expectedScore, result.Score)
		})
	}
}

func TestLLMBasedMatcher_BuildPrompt(t *testing.T) {
	config := &LLMMatcherConfig{
		APIURL: "http://localhost:8080",
		APIKey: "test-key",
	}
	matcher := NewLLMBasedMatcher(config).(*LLMBasedMatcher)

	taskRequirements := &TaskRequirements{
		RequiredTags: []string{"python", "ml"},
		CustomCriteria: map[string]interface{}{
			"experience": "senior",
		},
	}

	workerCapabilities := &WorkerCapabilities{
		Tags:        []string{"python", "tensorflow"},
		Description: "Senior ML engineer",
		CustomAttributes: map[string]interface{}{
			"years": 5,
		},
	}

	prompt := matcher.buildPrompt(taskRequirements, workerCapabilities)

	// Verify prompt contains key information
	assert.Contains(t, prompt, "python")
	assert.Contains(t, prompt, "ml")
	assert.Contains(t, prompt, "tensorflow")
	assert.Contains(t, prompt, "Senior ML engineer")
	assert.Contains(t, prompt, "matched")
	assert.Contains(t, prompt, "score")
	assert.Contains(t, prompt, "reason")
}

func TestLLMBasedMatcher_Integration(t *testing.T) {
	ctx := context.Background()

	// Create mock server that simulates OpenAI API
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var reqBody llmRequest
		json.NewDecoder(r.Body).Decode(&reqBody)

		// Simulate LLM decision based on prompt content
		prompt := reqBody.Messages[1].Content
		var matched bool
		var score float64
		var reason string

		if contains(prompt, "python") && contains(prompt, "python") {
			matched = true
			score = 0.9
			reason = "Strong match on Python capabilities"
		} else {
			matched = false
			score = 0.2
			reason = "Capabilities do not match requirements"
		}

		response := llmResponse{
			Choices: []struct {
				Message struct {
					Content string `json:"content"`
				} `json:"message"`
			}{
				{
					Message: struct {
						Content string `json:"content"`
					}{
						Content: formatJSON(matched, score, reason),
					},
				},
			},
		}

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	config := &LLMMatcherConfig{
		APIURL:  server.URL,
		APIKey:  "test-key",
		Model:   "gpt-3.5-turbo",
		Timeout: 5 * time.Second,
	}
	matcher := NewLLMBasedMatcher(config)

	taskRequirements := &TaskRequirements{
		RequiredTags: []string{"python", "ml"},
	}

	workerCapabilities := &WorkerCapabilities{
		Tags:        []string{"python", "tensorflow", "scikit-learn"},
		Description: "Experienced ML engineer",
	}

	result, err := matcher.Match(ctx, taskRequirements, workerCapabilities)

	require.NoError(t, err)
	assert.True(t, result.Matched)
	assert.Greater(t, result.Score, 0.7)
	assert.NotEmpty(t, result.Reason)
}

// Helper functions
func contains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

func formatJSON(matched bool, score float64, reason string) string {
	result := llmMatchResult{
		Matched: matched,
		Score:   score,
		Reason:  reason,
	}
	data, _ := json.Marshal(result)
	return string(data)
}
