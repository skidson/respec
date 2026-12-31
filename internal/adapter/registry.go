package adapter

import (
	"fmt"
	"sort"
	"strings"
)

// Registry holds registered HarnessAdapters by name.
type Registry struct {
	adapters map[string]HarnessAdapter
}

// NewRegistry creates a Registry initialized with the provided adapters.
func NewRegistry(adapters ...HarnessAdapter) *Registry {
	r := &Registry{
		adapters: make(map[string]HarnessAdapter, len(adapters)),
	}
	for _, a := range adapters {
		r.Register(a)
	}
	return r
}

// Register adds an adapter to the registry.
func (r *Registry) Register(a HarnessAdapter) {
	r.adapters[strings.ToLower(a.Name())] = a
}

// Get returns the adapter for the given target name (supporting common aliases).
func (r *Registry) Get(name string) (HarnessAdapter, error) {
	key := normalizeTarget(name)
	a, ok := r.adapters[key]
	if !ok {
		return nil, fmt.Errorf("unknown target harness %q (supported: %s)", name, strings.Join(r.Names(), ", "))
	}
	return a, nil
}

// All returns all registered adapters sorted by name.
func (r *Registry) All() []HarnessAdapter {
	names := r.Names()
	out := make([]HarnessAdapter, 0, len(names))
	for _, n := range names {
		out = append(out, r.adapters[n])
	}
	return out
}

// Names returns all registered adapter names in sorted order.
func (r *Registry) Names() []string {
	names := make([]string, 0, len(r.adapters))
	for k := range r.adapters {
		names = append(names, k)
	}
	sort.Strings(names)
	return names
}

func normalizeTarget(name string) string {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "claude-code", "claudecode":
		return "claude"
	case "openai-codex":
		return "codex"
	case "google-antigravity", "agy":
		return "antigravity"
	case "amazon-kiro":
		return "kiro"
	default:
		return strings.ToLower(strings.TrimSpace(name))
	}
}
