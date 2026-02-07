package repository

import (
	"context"
	"time"

	"menu-service/internal/domain"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// MenuRepository - интерфейс для работы с меню
// Почему интерфейс? Легко тестировать (можно создать мок), легко менять реализацию
type MenuRepository interface {
	Create(ctx context.Context, menu *domain.Menu) error
	GetByID(ctx context.Context, id string) (*domain.Menu, error)
	GetByRestaurantID(ctx context.Context, restaurantID string) (*domain.Menu, error)
	Update(ctx context.Context, menu *domain.Menu) error
}

type menuRepository struct {
	collection *mongo.Collection
}

// NewMenuRepository - создаёт новый репозиторий меню
// Почему функция-конструктор? Dependency Injection - зависимости передаются явно
func NewMenuRepository(db *mongo.Database) MenuRepository {
	collection := db.Collection("menus")

	// Создаём индексы при инициализации
	// Почему здесь? Гарантируем, что индексы есть при старте приложения
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Индекс по restaurant_id для быстрого поиска
	_, _ = collection.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: bson.D{{Key: "restaurant_id", Value: 1}},
	})

	// Индекс по products.ext_id для поиска продуктов
	_, _ = collection.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: bson.D{{Key: "products.ext_id", Value: 1}},
	})

	return &menuRepository{collection: collection}
}

func (r *menuRepository) Create(ctx context.Context, menu *domain.Menu) error {
	menu.CreatedAt = time.Now().UTC()
	menu.UpdatedAt = time.Now().UTC()

	_, err := r.collection.InsertOne(ctx, menu)
	return err
}

func (r *menuRepository) GetByID(ctx context.Context, id string) (*domain.Menu, error) {
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, err
	}

	var menu domain.Menu
	err = r.collection.FindOne(ctx, bson.M{"_id": objectID}).Decode(&menu)
	if err == mongo.ErrNoDocuments {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &menu, nil
}

func (r *menuRepository) GetByRestaurantID(ctx context.Context, restaurantID string) (*domain.Menu, error) {
	var menu domain.Menu
	err := r.collection.FindOne(ctx, bson.M{"restaurant_id": restaurantID}).Decode(&menu)
	if err == mongo.ErrNoDocuments {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &menu, nil
}

func (r *menuRepository) Update(ctx context.Context, menu *domain.Menu) error {
	menu.UpdatedAt = time.Now().UTC()

	_, err := r.collection.UpdateOne(
		ctx,
		bson.M{"_id": menu.ID},
		bson.M{"$set": menu},
	)
	return err
}
