package outbox

import "context"

type OutboxFactory interface {
	Register(provider OutboxProvider) error
	GetProvider(name string) OutboxProvider
	// start outbox worker in background
	Run(ctx context.Context, intrvlSec int64) <-chan error
	Enqueue(ctx context.Context, handler string, identifier string, data any) error
	PriorityQueue(ctx context.Context, handler string, identifier string, data any) error
}
