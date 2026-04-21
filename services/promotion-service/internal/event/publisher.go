package event

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
	"go.uber.org/zap"
)

const (
	ExchangeName = "promotion.events"
	ExchangeKind = "topic"

	// Routing keys
	PromotionCreated  = "promotion.created"
	PromotionUpdated  = "promotion.updated"
	PromotionRedeemed = "promotion.redeemed"
	PromotionReverted = "promotion.reverted"
	PromotionDepleted = "promotion.depleted"

	FlashSaleStarted = "flash_sale.started"
	FlashSaleEnded   = "flash_sale.ended"
	FlashSaleSoldOut = "flash_sale.sold_out"

	LoyaltyPointsEarned   = "loyalty.points_earned"
	LoyaltyPointsRedeemed = "loyalty.points_redeemed"
	LoyaltyTierUpgraded   = "loyalty.tier_upgraded"
)

// Publisher defines the interface for publishing promotion events.
type Publisher interface {
	Publish(ctx context.Context, routingKey string, payload any) error
	Close() error
}

// RabbitMQPublisher publishes events to RabbitMQ.
type RabbitMQPublisher struct {
	conn    *amqp.Connection
	channel *amqp.Channel
	logger  *zap.Logger
}

func NewRabbitMQPublisher(url string, logger *zap.Logger) (*RabbitMQPublisher, error) {
	conn, err := amqp.Dial(url)
	if err != nil {
		return nil, fmt.Errorf("amqp dial: %w", err)
	}

	ch, err := conn.Channel()
	if err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("amqp channel: %w", err)
	}

	if err := ch.ExchangeDeclare(ExchangeName, ExchangeKind, true, false, false, false, nil); err != nil {
		_ = ch.Close()
		_ = conn.Close()
		return nil, fmt.Errorf("exchange declare: %w", err)
	}

	return &RabbitMQPublisher{conn: conn, channel: ch, logger: logger}, nil
}

func (p *RabbitMQPublisher) Publish(ctx context.Context, routingKey string, payload any) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal event: %w", err)
	}

	if err := p.channel.PublishWithContext(ctx, ExchangeName, routingKey, false, false, amqp.Publishing{
		ContentType:  "application/json",
		Body:         body,
		DeliveryMode: amqp.Persistent,
		Timestamp:    time.Now().UTC(),
	}); err != nil {
		p.logger.Error("publish event failed", zap.String("key", routingKey), zap.Error(err))
		return fmt.Errorf("publish: %w", err)
	}

	p.logger.Debug("event published", zap.String("key", routingKey), zap.Int("size", len(body)))
	return nil
}

func (p *RabbitMQPublisher) Close() error {
	if p.channel != nil {
		_ = p.channel.Close()
	}
	if p.conn != nil {
		return p.conn.Close()
	}
	return nil
}

// NoopPublisher is a no-op publisher for development/testing.
type NoopPublisher struct {
	Logger *zap.Logger
}

func (n *NoopPublisher) Publish(_ context.Context, routingKey string, payload any) error {
	if n.Logger != nil {
		n.Logger.Debug("noop event", zap.String("key", routingKey), zap.Any("payload", payload))
	}
	return nil
}

func (n *NoopPublisher) Close() error { return nil }
