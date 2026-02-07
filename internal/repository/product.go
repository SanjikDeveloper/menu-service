package repository

import (
	"context"
	"time"

	"menu-service/internal/domain"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// ProductRepository - интерфейс для работы с продуктами и аудитом
type ProductRepository interface {
	UpdateProductStatus(ctx context.Context, menuID, productID string, status domain.ProductStatus) error
	GetProductByExtID(ctx context.Context, menuID, extID string) (*domain.Product, error)
	CreateAuditEvent(ctx context.Context, event *domain.ProductStatusEvent) error
}

type productRepository struct {
	menuCollection  *mongo.Collection
	auditCollection *mongo.Collection
}

func NewProductRepository(db *mongo.Database) ProductRepository {
	auditCollection := db.Collection("product_status_audit")

	// Создаём индексы для аудита
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Индекс по product_id
	_, _ = auditCollection.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: bson.D{{Key: "product_id", Value: 1}},
	})

	// Индекс по timestamp для быстрого поиска по времени
	_, _ = auditCollection.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: bson.D{{Key: "timestamp", Value: -1}},
	})

	return &productRepository{
		menuCollection:  db.Collection("menus"),
		auditCollection: auditCollection,
	}
}

func (r *productRepository) UpdateProductStatus(ctx context.Context, menuID, productID string, status domain.ProductStatus) error {
	menuObjectID, err := primitive.ObjectIDFromHex(menuID)
	if err != nil {
		return err
	}

	// Обновляем статус продукта в массиве products
	_, err = r.menuCollection.UpdateOne(
		ctx,
		bson.M{
			"_id":             menuObjectID,
			"products.ext_id": productID,
		},
		bson.M{
			"$set": bson.M{
				"products.$.status":     string(status),
				"products.$.updated_at": time.Now().UTC(),
				"updated_at":            time.Now().UTC(),
			},
		},
	)

	return err
}

func (r *productRepository) GetProductByExtID(ctx context.Context, menuID, extID string) (*domain.Product, error) {
	menuObjectID, err := primitive.ObjectIDFromHex(menuID)
	if err != nil {
		return nil, err
	}

	var menu domain.Menu
	err = r.menuCollection.FindOne(ctx, bson.M{"_id": menuObjectID}).Decode(&menu)
	if err != nil {
		return nil, err
	}

	// Ищем продукт по ext_id
	for _, product := range menu.Products {
		if product.ExtID == extID {
			return &product, nil
		}
	}

	return nil, nil
}

func (r *productRepository) CreateAuditEvent(ctx context.Context, event *domain.ProductStatusEvent) error {
	if event.ID.IsZero() {
		event.ID = primitive.NewObjectID()
	}
	if event.Timestamp.IsZero() {
		event.Timestamp = time.Now().UTC()
	}

	_, err := r.auditCollection.InsertOne(ctx, event)
	return err
}
