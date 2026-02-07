package domain

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// ProductStatus - статус продукта
type ProductStatus string

const (
	ProductStatusAvailable    ProductStatus = "available"
	ProductStatusNotAvailable ProductStatus = "not_available"
	ProductStatusDeleted      ProductStatus = "deleted"
)

// ProductStatusEvent - product status change event
type ProductStatusEvent struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"_id"`
	ProductID string             `bson:"product_id" json:"product_id"`
	EventType EventType          `bson:"event_type" json:"event_type"`
	OldStatus string             `bson:"old_status,omitempty" json:"old_status,omitempty"`
	NewStatus string             `bson:"new_status" json:"new_status"`
	Reason    string             `bson:"reason,omitempty" json:"reason,omitempty"`
	UserID    string             `bson:"user_id,omitempty" json:"user_id,omitempty"`
	Timestamp time.Time          `bson:"timestamp" json:"timestamp"`
}

// EventType - тип события
type EventType string

const (
	EventTypeProductCreated       EventType = "product.created"
	EventTypeProductUpdated       EventType = "product.updated"
	EventTypeProductStatusChanged EventType = "product.status_changed"
	EventTypeProductDeleted       EventType = "product.deleted"
)

// StatusUpdateRequest - запрос на обновление статуса
type StatusUpdateRequest struct {
	Status ProductStatus `json:"status" binding:"required"`
	Reason string        `json:"reason,omitempty"`
}
