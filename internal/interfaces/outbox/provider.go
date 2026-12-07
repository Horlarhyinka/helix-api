package outbox

import "helix-api/internal/models"

type OutboxProvider interface {
	GetName() string
	Process(data *models.Outbox) error
}
