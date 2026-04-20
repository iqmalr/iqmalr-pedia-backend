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
	vendorExchange     = "vendor.events"
	vendorExchangeKind = "topic"
)

// RabbitMQVendorPublisher implements service.VendorEventPublisher using a
// durable topic exchange "vendor.events". The EventType field on
// service.VendorEvent is used directly as the routing key
// (e.g. "vendor.approved", "vendor.rejected", "vendor.suspended", "vendor.activated").
//
// Primary consumer: notification-service.
type RabbitMQVendorPublisher struct {
	conn    *amqp.Connection
	channel *amqp.Channel
	log     *zap.Logger
}

// NewRabbitMQVendorPublisher dials RabbitMQ, opens a channel, and declares the
// durable "vendor.events" topic exchange. Returns an error if any step fails so
// the caller can fall back to NoopVendorEventPublisher.
func NewRabbitMQVendorPublisher(url string, log *zap.Logger) (*RabbitMQVendorPublisher, error) {
	conn, ch, err := NewRabbitMQConnection(url)
	if err != nil {
		return nil, err
	}

	if err := ch.ExchangeDeclare(
		vendorExchange,     // name
		vendorExchangeKind, // kind
		true,               // durable
		false,              // auto-delete
		false,              // internal
		false,              // no-wait
		nil,                // args
	); err != nil {
		CloseRabbitMQ(conn, ch)
		return nil, fmt.Errorf("declare vendor.events exchange: %w", err)
	}

	return &RabbitMQVendorPublisher{conn: conn, channel: ch, log: log}, nil
}

// PublishVendorEvent marshals the event and publishes it to the "vendor.events"
// exchange with the event's EventType as the routing key.
// Publish errors are returned to the caller; the service layer logs them as Warn
// and continues (non-fatal).
func (p *RabbitMQVendorPublisher) PublishVendorEvent(ctx context.Context, evt service.VendorEvent) error {
	body, err := json.Marshal(evt)
	if err != nil {
		return fmt.Errorf("marshal vendor event: %w", err)
	}

	if err := p.channel.PublishWithContext(ctx, vendorExchange, evt.EventType, false, false, amqp.Publishing{
		ContentType:  "application/json",
		Body:         body,
		DeliveryMode: amqp.Persistent,
		Timestamp:    time.Now().UTC(),
	}); err != nil {
		p.log.Error("publish vendor event failed",
			zap.String("routing_key", evt.EventType),
			zap.String("vendor_id", evt.VendorID),
			zap.Error(err),
		)
		return fmt.Errorf("publish vendor event: %w", err)
	}

	p.log.Debug("vendor event published",
		zap.String("routing_key", evt.EventType),
		zap.String("vendor_id", evt.VendorID),
	)
	return nil
}

// Close releases the channel and connection.
func (p *RabbitMQVendorPublisher) Close() {
	CloseRabbitMQ(p.conn, p.channel)
}
