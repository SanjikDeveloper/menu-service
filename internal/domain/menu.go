package domain

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Menu - restaurant menu domain model
type Menu struct {
	ID               primitive.ObjectID `bson:"_id,omitempty" json:"_id"`
	Name             string             `bson:"name" json:"name"`
	RestaurantID     string             `bson:"restaurant_id" json:"restaurant_id"`
	Products         []Product          `bson:"products" json:"products"`
	Attributes       []Attribute        `bson:"attributes" json:"attributes"`
	AttributesGroups []AttributesGroup  `bson:"attributes_groups" json:"attributes_groups"`
	CreatedAt        time.Time          `bson:"created_at" json:"created_at"`
	UpdatedAt        time.Time          `bson:"updated_at" json:"updated_at"`
}

// Product - menu product
type Product struct {
	ExtID    string                 `bson:"ext_id" json:"ext_id"` // ID из Google Sheets
	Name     string                 `bson:"name" json:"name"`
	Price    float64                `bson:"price" json:"price"`
	Status   string                 `bson:"status" json:"status"` // available, not_available, deleted
	Category string                 `bson:"category" json:"category"`
	Data     map[string]interface{} `bson:"data,omitempty" json:"data,omitempty"` // Дополнительные поля
}

// Attribute - product attribute (e.g. size, addons)
type Attribute struct {
	ID    string `bson:"id" json:"id"`
	Name  string `bson:"name" json:"name"`
	Value string `bson:"value" json:"value"`
}

// AttributesGroup - group of attributes
type AttributesGroup struct {
	ID         string      `bson:"id" json:"id"`
	Name       string      `bson:"name" json:"name"`
	Attributes []Attribute `bson:"attributes" json:"attributes"`
}
