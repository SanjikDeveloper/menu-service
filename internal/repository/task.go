package repository

import (
	"context"
	"time"

	"menu-service/internal/domain"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

// TaskRepository - интерфейс для работы с задачами парсинга
type TaskRepository interface {
	Create(ctx context.Context, task *domain.ParsingTask) error
	GetByID(ctx context.Context, id string) (*domain.ParsingTask, error)
	UpdateStatus(ctx context.Context, id string, status domain.TaskStatus, menuID string, errMsg string) error
	IncrementRetry(ctx context.Context, id string) error
}

type taskRepository struct {
	collection *mongo.Collection
}

func NewTaskRepository(db *mongo.Database) TaskRepository {
	collection := db.Collection("parsing_tasks")

	// Создаём индексы
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Индекс по _id (UUID)
	_, _ = collection.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: bson.D{{Key: "_id", Value: 1}},
	})

	// Индекс по status для поиска задач по статусу
	_, _ = collection.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: bson.D{{Key: "status", Value: 1}},
	})

	// Индекс по created_at для сортировки
	_, _ = collection.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: bson.D{{Key: "created_at", Value: -1}},
	})

	return &taskRepository{collection: collection}
}

func (r *taskRepository) Create(ctx context.Context, task *domain.ParsingTask) error {
	_, err := r.collection.InsertOne(ctx, task)
	return err
}

func (r *taskRepository) GetByID(ctx context.Context, id string) (*domain.ParsingTask, error) {
	var task domain.ParsingTask
	err := r.collection.FindOne(ctx, bson.M{"_id": id}).Decode(&task)
	if err == mongo.ErrNoDocuments {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &task, nil
}

func (r *taskRepository) UpdateStatus(ctx context.Context, id string, status domain.TaskStatus, menuID string, errMsg string) error {
	update := bson.M{
		"$set": bson.M{
			"status":     status,
			"updated_at": time.Now().UTC(),
		},
	}

	if menuID != "" {
		update["$set"].(bson.M)["menu_id"] = menuID
	}

	if errMsg != "" {
		update["$set"].(bson.M)["error_message"] = errMsg
	}

	_, err := r.collection.UpdateOne(ctx, bson.M{"_id": id}, update)
	return err
}

func (r *taskRepository) IncrementRetry(ctx context.Context, id string) error {
	_, err := r.collection.UpdateOne(
		ctx,
		bson.M{"_id": id},
		bson.M{
			"$inc": bson.M{"retry_count": 1},
			"$set": bson.M{"updated_at": time.Now().UTC()},
		},
	)
	return err
}
