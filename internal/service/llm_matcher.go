package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// LLMBasedMatcher implements LLM-based capability matching
type LLMBasedMatcher struct {
	apiURL     string
	apiKey     string
	model      string
	httpClient *http.Client
}

// LLMMatcherConfig holds configuration for LLM-based matcher
type LLMMatcherConfig struct {
	APIURL  string
	APIKey  string
	Model   string
	Timeout time.Duration
}

// NewLLMBasedMatcher creates a new LLM-based matcher
func NewLLMBasedMatcher(config *LLMMatcherConfig) CapabilityMatcher {
	if config.Timeout == 0 {
		config.Timeout = 30 * time.Second
	}
	if config.Model == "" {
		config.Model = "gpt-3.5-turbo"
	}

	return &LLMBasedMatcher{
		apiURL: config.APIURL,
		apiKey: config.APIKey,
		model:  config.Model,
		httpClient: &http.Client{
			Timeout: config.Timeout,
		},
	}
}

// Name returns the name of the matcher
func (m *LLMBasedMatcher) Name() string {
	return "llm-based"
}

// Match checks if worker capabilities satisfy task requirements using LLM
func (m *LLMBasedMatcher) Match(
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

	// Build prompt for LLM
	prompt := m.buildPrompt(taskRequirements, workerCapabilities)

	// Call LLM API
	response, err := m.callLLMAPI(ctx, prompt)
	if err != nil {
		return nil, fmt.Errorf("failed to call LLM API: %w", err)
	}

	// Parse LLM response
	result, err := m.parseResponse(response)
	if err != nil {
		return nil, fmt.Errorf("failed to parse LLM response: %w", err)
	}

	return result, nil
}

// buildPrompt constructs the prompt for the LLM
func (m *LLMBasedMatcher) buildPrompt(taskRequirements *TaskRequirements, workerCapabilities *WorkerCapabilities) string {
	prompt := fmt.Sprintf(`You are a capability matching system. Analyze if a worker's capabilities match the task requirements.

Task Requirements:
- Required Tags: %v
- Custom Criteria: %v

Worker Capabilities:
- Tags: %v
- Description: %s
- Custom Attributes: %v

Evaluate if the worker can perform the task. Consider:
1. Direct tag matches
2. Related or equivalent capabilities
3. Worker's description and custom attributes
4. Semantic similarity between requirements and capabilities

Respond in JSON format:
{
  "matched": true/false,
  "score": 0.0-1.0,
  "reason": "explanation of the match decision"
}

The score should be:
- 1.0: Perfect match, all requirements clearly satisfied
- 0.7-0.9: Good match, most requirements satisfied with minor gaps
- 0.4-0.6: Partial match, some requirements satisfied
- 0.1-0.3: Poor match, few requirements satisfied
- 0.0: No match, requirements not satisfied

Set "matched" to true only if score >= 0.7.`,
		taskRequirements.RequiredTags,
		taskRequirements.CustomCriteria,
		workerCapabilities.Tags,
		workerCapabilities.Description,
		workerCapabilities.CustomAttributes,
	)

	return prompt
}

// llmRequest represents the request to the LLM API
type llmRequest struct {
	Model    string      `json:"model"`
	Messages []llmMessage `json:"messages"`
	Temperature float64  `json:"temperature"`
}

// llmMessage represents a message in the LLM conversation
type llmMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// llmResponse represents the response from the LLM API
type llmResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
		Type    string `json:"type"`
	} `json:"error,omitempty"`
}

// callLLMAPI makes a request to the LLM API
func (m *LLMBasedMatcher) callLLMAPI(ctx context.Context, prompt string) (string, error) {
	// Prepare request
	reqBody := llmRequest{
		Model: m.model,
		Messages: []llmMessage{
			{
				Role:    "system",
				Content: "You are a capability matching expert. Always respond with valid JSON.",
			},
			{
				Role:    "user",
				Content: prompt,
			},
		},
		Temperature: 0.3, // Lower temperature for more consistent results
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request: %w", err)
	}

	// Create HTTP request
	req, err := http.NewRequestWithContext(ctx, "POST", m.apiURL, bytes.NewBuffer(jsonData))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", m.apiKey))

	// Send request
	resp, err := m.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	// Read response
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response: %w", err)
	}

	// Check status code
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("API returned status %d: %s", resp.StatusCode, string(body))
	}

	// Parse response
	var llmResp llmResponse
	if err := json.Unmarshal(body, &llmResp); err != nil {
		return "", fmt.Errorf("failed to unmarshal response: %w", err)
	}

	// Check for API errors
	if llmResp.Error != nil {
		return "", fmt.Errorf("API error: %s (%s)", llmResp.Error.Message, llmResp.Error.Type)
	}

	// Extract content
	if len(llmResp.Choices) == 0 {
		return "", fmt.Errorf("no choices in response")
	}

	return llmResp.Choices[0].Message.Content, nil
}

// llmMatchResult represents the parsed result from LLM
type llmMatchResult struct {
	Matched bool    `json:"matched"`
	Score   float64 `json:"score"`
	Reason  string  `json:"reason"`
}

// parseResponse parses the LLM response into a MatchResult
func (m *LLMBasedMatcher) parseResponse(response string) (*MatchResult, error) {
	var llmResult llmMatchResult

	// Try to extract JSON from response (in case LLM adds extra text)
	startIdx := -1
	endIdx := -1
	for i, ch := range response {
		if ch == '{' && startIdx == -1 {
			startIdx = i
		}
		if ch == '}' {
			endIdx = i + 1
		}
	}

	if startIdx == -1 || endIdx == -1 {
		return nil, fmt.Errorf("no JSON found in response: %s", response)
	}

	jsonStr := response[startIdx:endIdx]
	if err := json.Unmarshal([]byte(jsonStr), &llmResult); err != nil {
		return nil, fmt.Errorf("failed to parse JSON: %w, response: %s", err, jsonStr)
	}

	// Validate score range
	if llmResult.Score < 0.0 {
		llmResult.Score = 0.0
	}
	if llmResult.Score > 1.0 {
		llmResult.Score = 1.0
	}

	return &MatchResult{
		Matched: llmResult.Matched,
		Score:   llmResult.Score,
		Reason:  llmResult.Reason,
	}, nil
}
