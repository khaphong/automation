package actions

import "context"

// Action defines the interface for all browser automation actions.
type Action interface {
	Execute(ctx context.Context) error
}
