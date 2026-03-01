package mocks

import (
	"github.com/jarcoal/httpmock"
)

// MockRegistrar defines the interface that resource-specific mock implementations must satisfy.
type MockRegistrar interface {
	RegisterMocks()
	RegisterErrorMocks()
	CleanupMockState()
}

// Registry holds all registered mock responders keyed by resource name.
type Registry struct {
	mocks map[string]MockRegistrar
}

// NewRegistry creates a new mock registry.
func NewRegistry() *Registry {
	return &Registry{
		mocks: make(map[string]MockRegistrar),
	}
}

// Register adds a mock to the registry.
func (r *Registry) Register(name string, mock MockRegistrar) {
	r.mocks[name] = mock
}

// ActivateMocks activates httpmock and registers mock responders.
// If no names are specified, all registered mocks are activated.
func (r *Registry) ActivateMocks(names ...string) {
	httpmock.Activate()

	if len(names) == 0 {
		for _, mock := range r.mocks {
			mock.RegisterMocks()
		}
		return
	}

	for _, name := range names {
		if mock, ok := r.mocks[name]; ok {
			mock.RegisterMocks()
		}
	}
}

// ActivateErrorMocks activates httpmock and registers error mock responders.
func (r *Registry) ActivateErrorMocks(names ...string) {
	httpmock.Activate()

	if len(names) == 0 {
		for _, mock := range r.mocks {
			mock.RegisterErrorMocks()
		}
		return
	}

	for _, name := range names {
		if mock, ok := r.mocks[name]; ok {
			mock.RegisterErrorMocks()
		}
	}
}

// DeactivateAndReset deactivates httpmock and resets all responders.
func (r *Registry) DeactivateAndReset() {
	httpmock.DeactivateAndReset()
}

// GlobalRegistry is the singleton mock registry instance.
var GlobalRegistry = NewRegistry()
