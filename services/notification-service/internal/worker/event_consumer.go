package worker

import (
	"context"
	"encoding/json"
	"fmt"

	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/iqmalr/iqmalr-pedia/notification-service/internal/dto"
	"github.com/iqmalr/iqmalr-pedia/notification-service/internal/service"
	"go.uber.org/zap"
)

// binding describes a single exchange → queue → routing-key subscription.
type binding struct {
	exchange   string
	queue      string
	routingKey string
}

// eventMapping maps a routing key to a template code and the channels to use.
type eventMapping struct {
	templateCode string
	channels     []string
}

var (
	// allBindings declares every queue / exchange / routing-key triple to subscribe to.
	allBindings = []binding{
		// Order events
		{exchange: "order.events", queue: "notification.order.events", routingKey: "order.created"},
		{exchange: "order.events", queue: "notification.order.events", routingKey: "order.paid"},
		{exchange: "order.events", queue: "notification.order.events", routingKey: "order.status_override"},
		{exchange: "order.events", queue: "notification.order.events", routingKey: "order.refund"},
		// Product events
		{exchange: "product.events", queue: "notification.product.events", routingKey: "product.approved"},
		{exchange: "product.events", queue: "notification.product.events", routingKey: "product.taken_down"},
		{exchange: "product.events", queue: "notification.product.events", routingKey: "product.rejected"},
		// Vendor events
		{exchange: "vendor.events", queue: "notification.vendor.events", routingKey: "vendor.approved"},
		{exchange: "vendor.events", queue: "notification.vendor.events", routingKey: "vendor.rejected"},
		{exchange: "vendor.events", queue: "notification.vendor.events", routingKey: "vendor.suspended"},
		// User events
		{exchange: "user.events", queue: "notification.user.events", routingKey: "user.registered"},
		// Promotion events
		{exchange: "promotion.events", queue: "notification.promotion.events", routingKey: "loyalty.points_earned"},
		{exchange: "promotion.events", queue: "notification.promotion.events", routingKey: "loyalty.tier_upgraded"},
		{exchange: "promotion.events", queue: "notification.promotion.events", routingKey: "promotion.redeemed"},
	}

	// routingKeyMappings maps each routing key to a template code + delivery channels.
	routingKeyMappings = map[string]eventMapping{
		"order.created":        {templateCode: "order_created", channels: []string{"in_app"}},
		"order.paid":           {templateCode: "order_paid", channels: []string{"in_app", "email"}},
		"order.status_override": {templateCode: "order_status_override", channels: []string{"in_app"}},
		"order.refund":         {templateCode: "order_refund", channels: []string{"in_app", "email"}},
		"product.approved":     {templateCode: "product_approved", channels: []string{"in_app"}},
		"product.taken_down":   {templateCode: "product_taken_down", channels: []string{"in_app"}},
		"product.rejected":     {templateCode: "product_rejected", channels: []string{"in_app"}},
		"vendor.approved":      {templateCode: "vendor_approved", channels: []string{"in_app", "email"}},
		"vendor.rejected":      {templateCode: "vendor_rejected", channels: []string{"in_app", "email"}},
		"vendor.suspended":     {templateCode: "vendor_suspended", channels: []string{"in_app", "email"}},
		"user.registered":      {templateCode: "welcome", channels: []string{"in_app", "email"}},
		"loyalty.points_earned": {templateCode: "loyalty_points_earned", channels: []string{"in_app"}},
		"loyalty.tier_upgraded": {templateCode: "loyalty_tier_upgraded", channels: []string{"in_app", "email"}},
		"promotion.redeemed":   {templateCode: "promotion_redeemed", channels: []string{"in_app"}},
	}
)

// EventConsumer subscribes to RabbitMQ topic exchanges and dispatches notifications.
type EventConsumer struct {
	conn      *amqp.Connection
	channel   *amqp.Channel
	notifSvc  service.NotificationService
	logger    *zap.Logger
}

// NewEventConsumer dials RabbitMQ, opens a channel, and declares all required
// exchanges and durable queues with dead-letter support.
func NewEventConsumer(amqpURL string, notifSvc service.NotificationService, logger *zap.Logger) (*EventConsumer, error) {
	conn, err := amqp.Dial(amqpURL)
	if err != nil {
		return nil, fmt.Errorf("amqp dial: %w", err)
	}

	ch, err := conn.Channel()
	if err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("amqp channel: %w", err)
	}

	// Use prefetch of 1 so we process one message at a time per consumer goroutine.
	if err := ch.Qos(1, 0, false); err != nil {
		_ = ch.Close()
		_ = conn.Close()
		return nil, fmt.Errorf("amqp qos: %w", err)
	}

	// Declare a shared dead-letter exchange.
	dlxName := "notification.dlx"
	if err := ch.ExchangeDeclare(dlxName, "fanout", true, false, false, false, nil); err != nil {
		_ = ch.Close()
		_ = conn.Close()
		return nil, fmt.Errorf("declare dlx: %w", err)
	}

	// Declare dead-letter queue.
	if _, err := ch.QueueDeclare("notification.dead_letter", true, false, false, false, nil); err != nil {
		_ = ch.Close()
		_ = conn.Close()
		return nil, fmt.Errorf("declare dlq: %w", err)
	}
	if err := ch.QueueBind("notification.dead_letter", "#", dlxName, false, nil); err != nil {
		_ = ch.Close()
		_ = conn.Close()
		return nil, fmt.Errorf("bind dlq: %w", err)
	}

	// Track which exchanges and queues have already been declared in this loop.
	declaredExchanges := map[string]bool{}
	declaredQueues := map[string]bool{}

	for _, b := range allBindings {
		// Declare exchange (topic, durable) once per exchange name.
		if !declaredExchanges[b.exchange] {
			if err := ch.ExchangeDeclare(b.exchange, "topic", true, false, false, false, nil); err != nil {
				_ = ch.Close()
				_ = conn.Close()
				return nil, fmt.Errorf("declare exchange %q: %w", b.exchange, err)
			}
			declaredExchanges[b.exchange] = true
		}

		// Declare queue (durable, with dead-letter routing) once per queue name.
		if !declaredQueues[b.queue] {
			args := amqp.Table{
				"x-dead-letter-exchange": dlxName,
			}
			if _, err := ch.QueueDeclare(b.queue, true, false, false, false, args); err != nil {
				_ = ch.Close()
				_ = conn.Close()
				return nil, fmt.Errorf("declare queue %q: %w", b.queue, err)
			}
			declaredQueues[b.queue] = true
		}

		// Bind queue to exchange with the specific routing key.
		if err := ch.QueueBind(b.queue, b.routingKey, b.exchange, false, nil); err != nil {
			_ = ch.Close()
			_ = conn.Close()
			return nil, fmt.Errorf("bind %q → %q (%s): %w", b.queue, b.exchange, b.routingKey, err)
		}
	}

	return &EventConsumer{
		conn:     conn,
		channel:  ch,
		notifSvc: notifSvc,
		logger:   logger,
	}, nil
}

// Start begins consuming from all declared queues in separate goroutines.
// It blocks until ctx is cancelled, then returns.
func (c *EventConsumer) Start(ctx context.Context) error {
	// Collect unique queue names.
	queues := map[string]bool{}
	for _, b := range allBindings {
		queues[b.queue] = true
	}

	for qName := range queues {
		deliveries, err := c.channel.Consume(
			qName,
			"",    // consumer tag — auto-generated
			false, // autoAck — we ack manually
			false, // exclusive
			false, // noLocal
			false, // noWait
			nil,
		)
		if err != nil {
			return fmt.Errorf("consume %q: %w", qName, err)
		}
		go c.consumeQueue(ctx, qName, deliveries)
	}

	c.logger.Info("event consumer started", zap.Int("queues", len(queues)))
	<-ctx.Done()
	return nil
}

// consumeQueue processes deliveries from a single queue until the context is done.
func (c *EventConsumer) consumeQueue(ctx context.Context, queueName string, deliveries <-chan amqp.Delivery) {
	for {
		select {
		case <-ctx.Done():
			return
		case d, ok := <-deliveries:
			if !ok {
				c.logger.Warn("delivery channel closed", zap.String("queue", queueName))
				return
			}
			c.handleDelivery(ctx, d)
		}
	}
}

// handleDelivery routes a single AMQP delivery to the correct notification send call.
func (c *EventConsumer) handleDelivery(ctx context.Context, d amqp.Delivery) {
	routingKey := d.RoutingKey
	logger := c.logger.With(zap.String("routing_key", routingKey))

	mapping, ok := routingKeyMappings[routingKey]
	if !ok {
		logger.Warn("no mapping for routing key, discarding")
		_ = d.Ack(false)
		return
	}

	// Decode the raw event payload into a generic map so we can extract user_id and pass data through.
	var payload map[string]interface{}
	if err := json.Unmarshal(d.Body, &payload); err != nil {
		logger.Error("unmarshal event body", zap.Error(err))
		_ = d.Nack(false, false) // dead-letter
		return
	}

	userID, _ := extractString(payload, "user_id", "userId")
	notifType := routingKey // use the routing key as the notification type

	req := &dto.SendNotificationRequest{
		UserID:   userID,
		Type:     notifType,
		Channels: mapping.channels,
		Template: mapping.templateCode,
		Data:     payload,
		Priority: "normal",
	}

	if _, err := c.notifSvc.Send(ctx, req); err != nil {
		logger.Error("send notification from event", zap.Error(err))
		_ = d.Nack(false, false) // dead-letter; do not requeue
		return
	}

	logger.Debug("notification dispatched", zap.String("template", mapping.templateCode))
	_ = d.Ack(false)
}

// extractString tries multiple keys and returns the first non-empty string value found.
func extractString(m map[string]interface{}, keys ...string) (string, bool) {
	for _, k := range keys {
		if v, ok := m[k]; ok {
			if s, ok := v.(string); ok && s != "" {
				return s, true
			}
		}
	}
	return "", false
}

// Close gracefully closes the AMQP channel and connection.
func (c *EventConsumer) Close() error {
	if c.channel != nil {
		_ = c.channel.Close()
	}
	if c.conn != nil {
		return c.conn.Close()
	}
	return nil
}
