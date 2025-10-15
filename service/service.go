package service

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

// NewRabbitMQService creates a new RabbitMQ service instance.
func NewRabbitMQService(url, queueName string, reconnectDelayMS int, provider LLMProvider) *RabbitMQService {
	return &RabbitMQService{
		url:            url,
		queueName:      queueName,
		reconnectDelay: time.Duration(reconnectDelayMS) * time.Millisecond,
		provider:       provider,
	}
}

// Connect establishes connection to RabbitMQ and declares the queue.
func (s *RabbitMQService) Connect() error {
	conn, err := amqp.Dial(s.url)
	if err != nil {
		return fmt.Errorf("failed to connect to RabbitMQ: %w", err)
	}

	ch, err := conn.Channel()
	if err != nil {
		_ = conn.Close()
		return fmt.Errorf("failed to open channel: %w", err)
	}

	_, err = ch.QueueDeclare(
		s.queueName,
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		_ = ch.Close()
		_ = conn.Close()
		return fmt.Errorf("failed to declare queue: %w", err)
	}

	s.conn = conn
	s.channel = ch
	s.notifyConnClose = make(chan *amqp.Error, 1)
	s.notifyChanClose = make(chan *amqp.Error, 1)
	s.conn.NotifyClose(s.notifyConnClose)
	s.channel.NotifyClose(s.notifyChanClose)

	log.Println("Connected to RabbitMQ")
	return nil
}

// Close closes the RabbitMQ connection and channel.
func (s *RabbitMQService) Close() error {
	if s.channel != nil {
		_ = s.channel.Close()
	}
	if s.conn != nil {
		return s.conn.Close()
	}
	return nil
}

// Start begins consuming messages and handles reconnection.
func (s *RabbitMQService) Start(ctx context.Context) error {
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		if err := s.Connect(); err != nil {
			log.Printf("Connection failed: %v. Retrying in %v...", err, s.reconnectDelay)
			time.Sleep(s.reconnectDelay)
			continue
		}

		if err := s.consume(ctx); err != nil {
			log.Printf("Consume error: %v. Reconnecting...", err)
			_ = s.Close()
			time.Sleep(s.reconnectDelay)
			continue
		}

		return nil
	}
}

// consume starts consuming messages from the queue.
func (s *RabbitMQService) consume(ctx context.Context) error {
	msgs, err := s.channel.Consume(
		s.queueName,
		"",
		false,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return fmt.Errorf("failed to register consumer: %w", err)
	}

	log.Printf("Waiting for messages on queue: %s", s.queueName)

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case err := <-s.notifyConnClose:
			return fmt.Errorf("connection closed: %v", err)
		case err := <-s.notifyChanClose:
			return fmt.Errorf("channel closed: %v", err)
		case msg, ok := <-msgs:
			if !ok {
				return fmt.Errorf("message channel closed")
			}
			s.handleMessage(ctx, msg)
		}
	}
}

// handleMessage processes a single message from the queue.
func (s *RabbitMQService) handleMessage(ctx context.Context, msg amqp.Delivery) {
	correlationID := msg.CorrelationId
	replyTo := msg.ReplyTo

	var messages []Message
	if err := json.Unmarshal(msg.Body, &messages); err != nil {
		log.Printf("Failed to parse message [%s]: %v", correlationID, err)
		if replyTo != "" {
			s.sendReply(correlationID, replyTo, fmt.Sprintf("ERROR: Invalid message format: %v", err))
		}
		_ = msg.Ack(false)
		return
	}

	log.Printf("Received message [%s] with %d messages", correlationID, len(messages))

	response, err := s.provider.Generate(ctx, messages)
	if err != nil {
		log.Printf("Provider error [%s]: %v", correlationID, err)
		response = fmt.Sprintf("ERROR: %v", err)
	}

	if replyTo != "" {
		s.sendReply(correlationID, replyTo, response)
	}

	_ = msg.Ack(false)
}

// sendReply sends the response back to the reply queue.
func (s *RabbitMQService) sendReply(correlationID, replyTo, response string) {
	err := s.channel.Publish(
		"",
		replyTo,
		false,
		false,
		amqp.Publishing{
			ContentType:   "text/plain",
			CorrelationId: correlationID,
			Body:          []byte(response),
		},
	)
	if err != nil {
		log.Printf("Failed to send reply [%s]: %v", correlationID, err)
	} else {
		log.Printf("Sent reply [%s] to %s", correlationID, replyTo)
	}
}
