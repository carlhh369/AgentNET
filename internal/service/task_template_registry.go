package service

import (
	"sync"

	"github.com/decentralized-agent-scheduler/orchestrator/internal/domain"
)

// TaskTemplateRegistry manages task templates
type TaskTemplateRegistry interface {
	// Register registers a new task template
	Register(template *domain.TaskTemplate) error

	// Get retrieves a task template by ID
	Get(templateID string) (*domain.TaskTemplate, error)

	// List returns all registered templates
	List() []*domain.TaskTemplate

	// Exists checks if a template exists
	Exists(templateID string) bool

	// Unregister removes a template from the registry
	Unregister(templateID string) error
}

// taskTemplateRegistry is the default implementation of TaskTemplateRegistry
type taskTemplateRegistry struct {
	mu        sync.RWMutex
	templates map[string]*domain.TaskTemplate
}

// NewTaskTemplateRegistry creates a new task template registry
func NewTaskTemplateRegistry() TaskTemplateRegistry {
	return &taskTemplateRegistry{
		templates: make(map[string]*domain.TaskTemplate),
	}
}

// Register registers a new task template
func (r *taskTemplateRegistry) Register(template *domain.TaskTemplate) error {
	if template == nil {
		return domain.ErrInvalidTemplateID
	}

	// Validate the template
	if err := template.Validate(); err != nil {
		return err
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	// Check if template already exists
	if _, exists := r.templates[template.TemplateID]; exists {
		return domain.ErrTemplateAlreadyExists
	}

	r.templates[template.TemplateID] = template
	return nil
}

// Get retrieves a task template by ID
func (r *taskTemplateRegistry) Get(templateID string) (*domain.TaskTemplate, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	template, exists := r.templates[templateID]
	if !exists {
		return nil, domain.ErrTemplateNotFound
	}

	return template, nil
}

// List returns all registered templates
func (r *taskTemplateRegistry) List() []*domain.TaskTemplate {
	r.mu.RLock()
	defer r.mu.RUnlock()

	templates := make([]*domain.TaskTemplate, 0, len(r.templates))
	for _, template := range r.templates {
		templates = append(templates, template)
	}

	return templates
}

// Exists checks if a template exists
func (r *taskTemplateRegistry) Exists(templateID string) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()

	_, exists := r.templates[templateID]
	return exists
}

// Unregister removes a template from the registry
func (r *taskTemplateRegistry) Unregister(templateID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.templates[templateID]; !exists {
		return domain.ErrTemplateNotFound
	}

	delete(r.templates, templateID)
	return nil
}
