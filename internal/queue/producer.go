package queue

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

// Producer - продюсер сообщений в RabbitMQ
// Почему отдельный компонент? Разделение ответственности, можно переиспользовать
type Producer interface {
	PublishParseTask(ctx context.Context, msg *ParseMenuMessage) error
	PublishProductStatus(ctx context.Context, msg *ProductStatusMessage) error
	GetConnection() *amqp.Connection
	Close() error
}

type producer struct {
	conn    *amqp.Connection
	channel *amqp.Channel
}

// GetConnection - возвращает соединение (для health check)
func (p *producer) GetConnection() *amqp.Connection {
	return p.conn
}

// NewProducer - создаёт нового продюсера
// Почему инициализация отдельно? Можно тестировать, можно переиспользовать соединение
func NewProducer(rabbitURL string) (Producer, error) {
	conn, err := amqp.Dial(rabbitURL)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to RabbitMQ: %w", err)
	}

	ch, err := conn.Channel()
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("failed to open channel: %w", err)
	}

	// Объявляем очереди (idempotent - можно вызывать много раз)
	// Почему здесь? Гарантируем, что очереди существуют перед использованием
	if err := declareQueues(ch); err != nil {
		ch.Close()
		conn.Close()
		return nil, fmt.Errorf("failed to declare queues: %w", err)
	}

	return &producer{
		conn:    conn,
		channel: ch,
	}, nil
}

// declareQueues - объявляет все необходимые очереди
func declareQueues(ch *amqp.Channel) error {
	// Основная очередь для парсинга
	_, err := ch.QueueDeclare(
		"menu-parsing", // name
		true,           // durable - переживёт перезапуск RabbitMQ
		false,          // delete when unused
		false,          // exclusive
		false,          // no-wait
		amqp.Table{
			"x-dead-letter-exchange":    "menu-parsing-dlx", // DLQ exchange
			"x-dead-letter-routing-key": "menu-parsing-dlq", // DLQ routing key
		},
	)
	if err != nil {
		return err
	}

	// Dead Letter Queue для проблемных сообщений
	_, err = ch.QueueDeclare(
		"menu-parsing-dlq",
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return err
	}

	// Exchange для DLQ
	err = ch.ExchangeDeclare(
		"menu-parsing-dlx",
		"direct",
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return err
	}

	// Bind DLQ к exchange
	err = ch.QueueBind(
		"menu-parsing-dlq",
		"menu-parsing-dlq",
		"menu-parsing-dlx",
		false,
		nil,
	)
	if err != nil {
		return err
	}

	// Очередь для событий статусов продуктов
	_, err = ch.QueueDeclare(
		"product-status",
		true,
		false,
		false,
		false,
		amqp.Table{
			"x-dead-letter-exchange":    "product-status-dlx",
			"x-dead-letter-routing-key": "product-status-dlq",
		},
	)
	if err != nil {
		return err
	}

	// DLQ для product-status
	_, err = ch.QueueDeclare(
		"product-status-dlq",
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return err
	}

	// Exchange для product-status DLQ
	err = ch.ExchangeDeclare(
		"product-status-dlx",
		"direct",
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return err
	}

	err = ch.QueueBind(
		"product-status-dlq",
		"product-status-dlq",
		"product-status-dlx",
		false,
		nil,
	)

	return err
}

func (p *producer) PublishParseTask(ctx context.Context, msg *ParseMenuMessage) error {
	body, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("failed to marshal message: %w", err)
	}

	// Context с таймаутом для публикации
	pubCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	err = p.channel.PublishWithContext(
		pubCtx,
		"",             // exchange (default)
		"menu-parsing", // routing key
		false,          // mandatory
		false,          // immediate
		amqp.Publishing{
			ContentType:  "application/json",
			Body:         body,
			DeliveryMode: amqp.Persistent, // Сообщение сохранится на диск
			Timestamp:    time.Now(),
		},
	)
	if err != nil {
		return fmt.Errorf("failed to publish message: %w", err)
	}

	return nil
}

func (p *producer) PublishProductStatus(ctx context.Context, msg *ProductStatusMessage) error {
	body, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("failed to marshal message: %w", err)
	}

	pubCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	err = p.channel.PublishWithContext(
		pubCtx,
		"",
		"product-status",
		false,
		false,
		amqp.Publishing{
			ContentType:  "application/json",
			Body:         body,
			DeliveryMode: amqp.Persistent,
			Timestamp:    time.Now(),
		},
	)
	if err != nil {
		return fmt.Errorf("failed to publish message: %w", err)
	}

	return nil
}

func (p *producer) Close() error {
	if p.channel != nil {
		p.channel.Close()
	}
	if p.conn != nil {
		return p.conn.Close()
	}
	return nil
}
