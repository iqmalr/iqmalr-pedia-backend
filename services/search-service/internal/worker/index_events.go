package worker

import (
	"context"
	"encoding/json"
	"fmt"

	amqp "github.com/rabbitmq/amqp091-go"
	"go.uber.org/zap"

	"github.com/iqmalr/iqmalr-pedia/search-service/internal/repository/elasticsearch"
)

const (
	exchangeName = "product.events"
	exchangeType = "topic"
	queueName    = "search.product.events"

	routingKeyApproved  = "product.approved"
	routingKeyUpdated   = "product.updated"
	routingKeyTakenDown = "product.taken_down"
)

// productEvent is the minimal envelope expected from product.events messages.
// All additional product fields are kept in the raw map for indexing.
type productEvent struct {
	ProductID string `json:"product_id"`
}

// IndexEventConsumer subscribes to product.events on RabbitMQ and keeps
// the Elasticsearch products index in sync.
type IndexEventConsumer struct {
	conn     *amqp.Connection
	channel  *amqp.Channel
	esClient *elasticsearch.Client
	index    string
	logger   *zap.Logger
}

// NewIndexEventConsumer dials AMQP, declares the exchange and queue, and
// binds the routing keys.  The caller is responsible for calling Close.
func NewIndexEventConsumer(amqpURL string, esClient *elasticsearch.Client, index string, logger *zap.Logger) (*IndexEventConsumer, error) {
	conn, err := amqp.Dial(amqpURL)
	if err != nil {
		return nil, fmt.Errorf("amqp dial: %w", err)
	}

	ch, err := conn.Channel()
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("amqp channel: %w", err)
	}

	// Declare durable topic exchange — idempotent if already exists.
	if err := ch.ExchangeDeclare(
		exchangeName,
		exchangeType,
		true,  // durable
		false, // auto-delete
		false, // internal
		false, // no-wait
		nil,
	); err != nil {
		ch.Close()
		conn.Close()
		return nil, fmt.Errorf("exchange declare: %w", err)
	}

	// Declare durable queue with a dead-letter exchange for failed messages.
	dlxName := exchangeName + ".dlx"
	dlqName := queueName + ".dead"

	_ = ch.ExchangeDeclare(dlxName, "direct", true, false, false, false, nil)
	_, _ = ch.QueueDeclare(dlqName, true, false, false, false, nil)
	_ = ch.QueueBind(dlqName, queueName, dlxName, false, nil)

	q, err := ch.QueueDeclare(
		queueName,
		true,  // durable
		false, // auto-delete
		false, // exclusive
		false, // no-wait
		amqp.Table{
			"x-dead-letter-exchange": dlxName,
			"x-dead-letter-routing-key": queueName,
		},
	)
	if err != nil {
		ch.Close()
		conn.Close()
		return nil, fmt.Errorf("queue declare: %w", err)
	}

	// Bind all routing keys.
	for _, rk := range []string{routingKeyApproved, routingKeyUpdated, routingKeyTakenDown} {
		if err := ch.QueueBind(q.Name, rk, exchangeName, false, nil); err != nil {
			ch.Close()
			conn.Close()
			return nil, fmt.Errorf("queue bind %s: %w", rk, err)
		}
	}

	// Process one message at a time so a single slow/failing message does
	// not block the entire pipeline.
	if err := ch.Qos(1, 0, false); err != nil {
		ch.Close()
		conn.Close()
		return nil, fmt.Errorf("qos: %w", err)
	}

	return &IndexEventConsumer{
		conn:     conn,
		channel:  ch,
		esClient: esClient,
		index:    index,
		logger:   logger,
	}, nil
}

// Start begins consuming messages.  It blocks until ctx is cancelled or the
// AMQP channel is closed.
func (c *IndexEventConsumer) Start(ctx context.Context) error {
	msgs, err := c.channel.Consume(
		queueName,
		"search-indexer", // consumer tag
		false,            // auto-ack — we ack manually
		false,            // exclusive
		false,            // no-local
		false,            // no-wait
		nil,
	)
	if err != nil {
		return fmt.Errorf("consume: %w", err)
	}

	c.logger.Info("index event consumer started", zap.String("queue", queueName))

	for {
		select {
		case <-ctx.Done():
			c.logger.Info("index event consumer stopping (context cancelled)")
			return nil
		case msg, ok := <-msgs:
			if !ok {
				c.logger.Warn("amqp delivery channel closed")
				return nil
			}
			if err := c.handleMessage(ctx, msg); err != nil {
				c.logger.Error("handle message failed, nacking",
					zap.String("routing_key", msg.RoutingKey),
					zap.Error(err),
				)
				_ = msg.Nack(false, false) // requeue=false → goes to DLQ
			} else {
				_ = msg.Ack(false)
			}
		}
	}
}

// Close releases the AMQP channel and connection.
func (c *IndexEventConsumer) Close() error {
	if err := c.channel.Close(); err != nil {
		return err
	}
	return c.conn.Close()
}

// handleMessage dispatches a delivery to the appropriate ES operation.
func (c *IndexEventConsumer) handleMessage(ctx context.Context, msg amqp.Delivery) error {
	switch msg.RoutingKey {
	case routingKeyApproved, routingKeyUpdated:
		return c.handleUpsert(ctx, msg)
	case routingKeyTakenDown:
		return c.handleDelete(ctx, msg)
	default:
		// Unknown routing key — ack and discard to avoid DLQ churn.
		c.logger.Warn("unknown routing key, discarding", zap.String("routing_key", msg.RoutingKey))
		return nil
	}
}

// handleUpsert indexes or updates the product document in Elasticsearch.
// The full event payload is used as the document body so that no fields are lost.
func (c *IndexEventConsumer) handleUpsert(ctx context.Context, msg amqp.Delivery) error {
	// Decode the payload into a generic map first so we preserve all fields.
	var doc map[string]any
	if err := json.Unmarshal(msg.Body, &doc); err != nil {
		return fmt.Errorf("unmarshal upsert payload: %w", err)
	}

	// Extract product_id for the ES document ID.
	productID, _ := doc["product_id"].(string)
	if productID == "" {
		return fmt.Errorf("upsert event missing product_id")
	}

	if err := c.esClient.IndexDocument(ctx, c.index, productID, doc); err != nil {
		return fmt.Errorf("index document %s: %w", productID, err)
	}

	c.logger.Info("product indexed",
		zap.String("routing_key", msg.RoutingKey),
		zap.String("product_id", productID),
	)
	return nil
}

// handleDelete removes the product document from Elasticsearch.
func (c *IndexEventConsumer) handleDelete(ctx context.Context, msg amqp.Delivery) error {
	var evt productEvent
	if err := json.Unmarshal(msg.Body, &evt); err != nil {
		return fmt.Errorf("unmarshal delete payload: %w", err)
	}
	if evt.ProductID == "" {
		return fmt.Errorf("taken_down event missing product_id")
	}

	if err := c.esClient.DeleteDocument(ctx, c.index, evt.ProductID); err != nil {
		return fmt.Errorf("delete document %s: %w", evt.ProductID, err)
	}

	c.logger.Info("product removed from index",
		zap.String("routing_key", msg.RoutingKey),
		zap.String("product_id", evt.ProductID),
	)
	return nil
}
