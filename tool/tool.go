// Package tool defines the Tool interface for agent capabilities.
package tool

import "context"

// Tool defines the contract for executable agent tools.
type Tool interface {
	Name() string
	Description() string
	Parameters() map[string]any
	Execute(ctx context.Context, args string) (string, error)
}
