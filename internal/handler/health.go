package handler

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	amqp "github.com/rabbitmq/amqp091-go"
	"go.mongodb.org/mongo-driver/mongo"
)

// HealthHandler - обработчик health checks
type HealthHandler struct {
	mongoClient *mongo.Client
	rabbitConn  *amqp.Connection
}

func NewHealthHandler(mongoClient *mongo.Client, rabbitConn *amqp.Connection) *HealthHandler {
	return &HealthHandler{
		mongoClient: mongoClient,
		rabbitConn:  rabbitConn,
	}
}

// Health - GET /api/v1/health
func (h *HealthHandler) Health(c *gin.Context) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	// Проверяем MongoDB
	dbStatus := "ok"
	if err := h.mongoClient.Ping(ctx, nil); err != nil {
		dbStatus = "error"
	}

	// Проверяем RabbitMQ
	queueStatus := "ok"
	if h.rabbitConn.IsClosed() {
		queueStatus = "error"
	}

	c.JSON(http.StatusOK, gin.H{
		"status":    "healthy",
		"timestamp": time.Now().UTC().Format(time.RFC3339),
		"services": gin.H{
			"database": dbStatus,
			"queue":    queueStatus,
		},
	})
}
