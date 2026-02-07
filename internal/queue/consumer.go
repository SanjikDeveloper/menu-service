package queue

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

// MessageHandler - функция-обработчик сообщения
// Почему функция, а не интерфейс? Гибкость, можно использовать замыкания
type MessageHandler func(ctx context.Context, body []byte) error

// Consumer - консьюмер сообщений из RabbitMQ
type Consumer interface {
	StartConsuming(ctx context.Context, queueName string, handler MessageHandler) error
	Close() error
}

type consumer struct {
	conn    *amqp.Connection
	channel *amqp.Channel
}

// NewConsumer - создаёт нового консьюмера
func NewConsumer(rabbitURL string) (Consumer, error) {
	conn, err := amqp.Dial(rabbitURL)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to RabbitMQ: %w", err)
	}

	ch, err := conn.Channel()
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("failed to open channel: %w", err)
	}

	// QoS - Quality of Service
	// prefetch=1 означает: воркер забирает только 1 сообщение за раз
	// Почему? Гарантируем равномерное распределение нагрузки между воркерами
	if err := ch.Qos(1, 0, false); err != nil {
		ch.Close()
		conn.Close()
		return nil, fmt.Errorf("failed to set QoS: %w", err)
	}

	return &consumer{
		conn:    conn,
		channel: ch,
	}, nil
}

func (c *consumer) StartConsuming(ctx context.Context, queueName string, handler MessageHandler) error {
	msgs, err := c.channel.Consume(
		queueName, // queue
		"",        // consumer tag (пустой = автоматический)
		false,     // auto-ack = false (подтверждаем вручную)
		false,     // exclusive
		false,     // no-local
		false,     // no-wait
		nil,       // args
	)
	if err != nil {
		return fmt.Errorf("failed to register consumer: %w", err)
	}

	// Обрабатываем сообщения в горутине
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case d, ok := <-msgs:
				if !ok {
					return
				}

				// Обрабатываем сообщение с таймаутом
				msgCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
				err := handler(msgCtx, d.Body)
				cancel()

				if err != nil {
					// Логируем ошибку
					fmt.Printf("Error processing message: %v\n", err)

					// Nack с requeue=false - отправляем в DLQ
					// Почему false? Если ошибка постоянная, нет смысла повторять
					d.Nack(false, false)
				} else {
					// ACK - сообщение успешно обработано
					d.Ack(false)
				}
			}
		}
	}()

	return nil
}

func (c *consumer) Close() error {
	if c.channel != nil {
		c.channel.Close()
	}
	if c.conn != nil {
		return c.conn.Close()
	}
	return nil
}

// ParseMessage - парсит сообщение парсинга меню
func ParseParseMenuMessage(body []byte) (*ParseMenuMessage, error) {
	var msg ParseMenuMessage
	if err := json.Unmarshal(body, &msg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal message: %w", err)
	}
	return &msg, nil
}

// ParseProductStatusMessage - парсит сообщение изменения статуса
func ParseProductStatusMessage(body []byte) (*ProductStatusMessage, error) {
	var msg ProductStatusMessage
	if err := json.Unmarshal(body, &msg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal message: %w", err)
	}
	return &msg, nil
}
