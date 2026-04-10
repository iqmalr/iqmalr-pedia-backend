package event

import (
	"fmt"

	amqp "github.com/rabbitmq/amqp091-go"
)

// NewRabbitMQConnection dials RabbitMQ and opens a single channel.
// The caller is responsible for closing both the channel and the connection
// (call CloseRabbitMQ or defer ch.Close() / conn.Close() directly).
func NewRabbitMQConnection(url string) (*amqp.Connection, *amqp.Channel, error) {
	conn, err := amqp.Dial(url)
	if err != nil {
		return nil, nil, fmt.Errorf("amqp dial: %w", err)
	}

	ch, err := conn.Channel()
	if err != nil {
		_ = conn.Close()
		return nil, nil, fmt.Errorf("amqp channel: %w", err)
	}

	return conn, ch, nil
}

// CloseRabbitMQ closes the channel then the connection, ignoring individual
// errors so both are attempted even if the first fails.
func CloseRabbitMQ(conn *amqp.Connection, ch *amqp.Channel) {
	if ch != nil {
		_ = ch.Close()
	}
	if conn != nil {
		_ = conn.Close()
	}
}
