package repository

import (
	"context"
	"kSynerX-Change-Data-Management-Service/model"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type WebhookEventRepository struct {
	Db *gorm.DB
}

func NewWebhookEventRepository(db *gorm.DB) WebhookEventRepositoryInterface {
	return &WebhookEventRepository{Db: db}
}

// CreateWebhookEvent inserts a new row using WebhookEvent and returns the created WebhookEvent.
func (m *WebhookEventRepository) CreateWebhookEvent(post model.WebhookEvent) (model.WebhookEvent, error) {

	err := m.Db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Returning{}).Create(&post).Error; err != nil {
			return err // triggers rollback
		}
		return nil
	})

	return post, err
}

// GetWebhookEventByID fetches a single record.
func (m *WebhookEventRepository) GetWebhookEventByID(id uint) (model.WebhookEvent, error) {
	var WebhookEvent model.WebhookEvent
	err := m.Db.First(&WebhookEvent, id).Error
	return WebhookEvent, err
}

// ListWebhookEvents fetches all records.
func (m *WebhookEventRepository) ListWebhookEvents(ctx context.Context) ([]model.WebhookEvent, error) {
	var WebhookEvents []model.WebhookEvent
	err := m.Db.Find(&WebhookEvents).Error
	return WebhookEvents, err
}

// UpdateWebhookEvent updates an existing row with WebhookEvent and returns the updated WebhookEvent.
func (m *WebhookEventRepository) UpdateWebhookEvent(id uint, post model.WebhookEvent) (model.WebhookEvent, error) {
	var WebhookEvent model.WebhookEvent

	err := m.Db.Transaction(func(tx *gorm.DB) error {
		res := tx.Model(&WebhookEvent).
			Clauses(clause.Returning{}).
			Where("id = ?", id).
			Select("*").
			Updates(post)

		if res.Error != nil {
			return res.Error // triggers rollback
		}
		if res.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}

		return nil
	})

	return WebhookEvent, err
}

// DeleteWebhookEvent deletes a row by ID inside a transaction.
func (m *WebhookEventRepository) DeleteWebhookEvent(id uint) error {
	return m.Db.Transaction(func(tx *gorm.DB) error {
		res := tx.Where("id = ?", id).Delete(&model.WebhookEvent{})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		return nil
	})
}

func (m *WebhookEventRepository) BulkCreateWebhookEventsIfNotExist(posts []model.WebhookEvent) ([]model.WebhookEvent, int64, error) {
	if len(posts) == 0 {
		return []model.WebhookEvent{}, 0, nil
	}

	WebhookEvents := make([]model.WebhookEvent, 0, len(posts))

	var insertedCount int64

	err := m.Db.Transaction(func(tx *gorm.DB) error {
		res := tx.Clauses(
			clause.OnConflict{
				Columns:   []clause.Column{{Name: "WebhookEventID"}},
				DoNothing: true,
			},
			clause.Returning{},
		).CreateInBatches(&WebhookEvents, 500)

		if res.Error != nil {
			return res.Error // triggers rollback
		}

		insertedCount = res.RowsAffected
		return nil
	})

	if err != nil {
		return nil, 0, err
	}

	return WebhookEvents, insertedCount, nil
}
