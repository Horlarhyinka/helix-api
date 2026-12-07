package outbox

import "errors"

var (
	ErrInvalidOrNilProvider  = errors.New("invalid or nil provider")
	ErrDuplicateProvider     = errors.New("provider is already registered")
	ErrProviderNotRegistered = errors.New("provider not registered")
)
