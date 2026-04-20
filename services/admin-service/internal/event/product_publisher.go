package event

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
	"go.uber.org/zap"

	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/service"
)

const (
	productExchange     = "product.events"
	productExchangeKind = "topic"
)

// RabbitMQProductPublisher implements service.ProductEventPublisher using a
// durable topic exchange "product.events". The EventType field on
// service.ProductEvent is used directly as the routing key
// (e.g. "product.approved", "product.taken_down").
//
// Primary consumers: search-service (reindex), notification-service.
type RabbitMQProductPublisher struct {
	conn    *amqp.Connection
	channel *amqp.Channel
	log     *zap.Logger
}

// NewRabbitMQProductPublisher dials RabbitMQ, opens a channel, and declares the
// durable "product.events" topic exchange. Returns an error if any step fails so
// the caller can fall back to NoopProductEventPublisher.
func NewRabbitMQProductPublisher(url string, log *zap.Logger) (*RabbitMQProductPublisher, error) {
	conn, ch, err := NewRabbitMQConnection(url)
	if err != nil {
		return nil, err
	}

	if err := ch.ExchangeDeclare(
		productExchange,     // name
		productExchangeKind, // kind
		true,                // durable
		false,               // auto-delete
		false,               // internal
		false,               // no-wait
		nil,                 // args
	); err != nil {
		CloseRabbitMQ(conn, ch)
		return nil, fmt.Errorf("declare product.events exchange: %w", err)
	}

	return &RabbitMQProductPublisher{conn: conn, channel: ch, log: log}, nil
}

// PublishProductEvent marshals the event and publishes it to the "product.events"
// exchange with the event's EventType as the routing key.
// Publish errors are returned to the caller; the service layer logs them as Warn
// and continues (non-fatal).
func (p *RabbitMQProductPublisher) PublishProductEvent(ctx context.Context, evt service.ProductEvent) error {
	body, err := json.Marshal(evt)
	if err != nil {
		return fmt.Errorf("marshal product event: %w", err)
	}

	if err := p.channel.PublishWithContext(ctx, productExchange, evt.EventType, false, false, amqp.Publishing{
		ContentType:  "application/json",
		Body:         body,
		DeliveryMode: amqp.Persistent,
		Timestamp:    time.Now().UTC(),
	}); err != nil {
		p.log.Error("publish product event failed",
			zap.String("routing_key", evt.EventType),
			zap.String("product_id", evt.ProductID),
			zap.Error(err),
		)
		return fmt.Errorf("publish product event: %w", err)
	}

	p.log.Debug("product event published",
		zap.String("routing_key", evt.EventType),
		zap.String("product_id", evt.ProductID),
	)
	return nil
}

// Close releases the channel and connection.
func (p *RabbitMQProductPublisher) Close() {
	CloseRabbitMQ(p.conn, p.channel)
}
