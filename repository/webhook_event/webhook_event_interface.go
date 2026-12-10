package repository

import (
	"kSynerX-Change-Data-Management-Service/model"
)

type WebhookEventRepositoryInterface interface {
	CreateWebhookEvent(model.WebhookEvent) (model.WebhookEvent, error)
	GetWebhookEventByID(uint) (model.WebhookEvent, error)
	DeleteWebhookEvent(uint) error
	BulkCreateWebhookEventsIfNotExist([]model.WebhookEvent) ([]model.WebhookEvent, int64, error)
}
